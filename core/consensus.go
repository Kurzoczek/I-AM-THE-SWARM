package main

// Uproszczony konsensus w stylu Raft z replikacją całego stanu.
// Każde urządzenie może zostać koordynatorem. Głosuje do 5 najstabilniejszych
// urządzeń (wybieranych automatycznie); stan trafia do WSZYSTKICH urządzeń,
// więc każde może przejąć rolę natychmiast. Gdy nie da się zebrać większości
// (np. wyłączone wszystkie PC), działa „przejęcie awaryjne” z udziałem
// urządzeń, które realnie odpowiadają.

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"math/rand"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	roleFollower = iota
	roleCandidate
	roleLeader
)

var errNotLeader = errors.New("to urządzenie nie jest teraz koordynatorem")

type Cluster struct {
	cfg     *Config
	dataDir string
	self    NodeInfo

	mu                sync.Mutex
	st                *State
	term              uint64
	votedFor          string
	role              int
	leaderID          string
	leaderHTTP        string
	lastLeaderContact time.Time
	electionAt        time.Time
	becameLeaderAt    time.Time
	lastHB            time.Time
	replVer           [2]uint64
	hbCount           int

	ackTerm  map[string]uint64
	ackVer   map[string]uint64
	ackTime  map[string]time.Time
	inflight map[string]bool

	reports   map[string]*Report
	gzCache   []byte
	gzVersion [2]uint64

	subs    map[chan struct{}]bool
	dirty   bool
	kickCh  chan struct{}
	penalty func() time.Duration
	started time.Time

	emergency       bool       // jestem koordynatorem z przejęcia awaryjnego
	leaderGroup     GroupScore // siła grupy mojego koordynatora (dla rozstrzygania po awarii sieci)
	leaderEmergency bool
	resolve         func(id string) string // świeży adres urządzenia z wykrywania UDP
}

type metaFile struct {
	Term     uint64 `json:"term"`
	VotedFor string `json:"votedFor"`
}

func newCluster(cfg *Config, dataDir string, self NodeInfo) *Cluster {
	c := &Cluster{
		cfg: cfg, dataDir: dataDir, self: self,
		st:       newState(cfg.ClusterName),
		ackTerm:  map[string]uint64{},
		ackVer:   map[string]uint64{},
		ackTime:  map[string]time.Time{},
		inflight: map[string]bool{},
		reports:  map[string]*Report{},
		subs:     map[chan struct{}]bool{},
		kickCh:   make(chan struct{}, 1),
		penalty:  func() time.Duration { return 0 },
		started:  time.Now(),
	}
	c.lastLeaderContact = time.Now()
	if b, err := os.ReadFile(filepath.Join(dataDir, "state.json")); err == nil {
		if dec, derr := decryptState(b, cfg.Snapshot().ClusterKey); derr == nil {
			var s State
			if json.Unmarshal(dec, &s) == nil {
				s.fix()
				c.st = &s
			}
		} else {
			logf("Nie odczytano stanu z dysku (%v) – startuję pusto i synchronizuję z rojem", derr)
		}
	}
	if b, err := os.ReadFile(filepath.Join(dataDir, "meta.json")); err == nil {
		var m metaFile
		if json.Unmarshal(b, &m) == nil {
			c.term, c.votedFor = m.Term, m.VotedFor
		}
	}
	c.resetElectionLocked()
	return c
}

// ---------- utrwalanie ----------

func (c *Cluster) saveMetaLocked() {
	b, _ := json.Marshal(metaFile{Term: c.term, VotedFor: c.votedFor})
	p := filepath.Join(c.dataDir, "meta.json")
	os.WriteFile(p+".tmp", b, 0o600)
	os.Rename(p+".tmp", p)
}

func (c *Cluster) saverLoop() {
	for range time.Tick(time.Second) {
		c.mu.Lock()
		if !c.dirty {
			c.mu.Unlock()
			continue
		}
		b, _ := json.Marshal(c.st)
		c.dirty = false
		c.mu.Unlock()
		if enc, err := encryptState(b, c.cfg.Snapshot().ClusterKey); err == nil {
			b = enc
		} else {
			logf("Szyfrowanie stanu nie powiodło się (%v) – zapis pominięty", err)
			continue
		}
		p := filepath.Join(c.dataDir, "state.json")
		os.WriteFile(p+".tmp", b, 0o600)
		os.Rename(p+".tmp", p)
	}
}

// ---------- powiadomienia ----------

func (c *Cluster) Subscribe() chan struct{} {
	ch := make(chan struct{}, 1)
	c.mu.Lock()
	c.subs[ch] = true
	c.mu.Unlock()
	return ch
}

func (c *Cluster) Unsubscribe(ch chan struct{}) {
	c.mu.Lock()
	delete(c.subs, ch)
	c.mu.Unlock()
}

func (c *Cluster) notifyLocked() {
	if c.st != nil {
		publishTimings(c.st.Settings.Timings)
	}
	for ch := range c.subs {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

func (c *Cluster) kick() {
	select {
	case c.kickCh <- struct{}{}:
	default:
	}
}

// ---------- odczyt ----------

func (c *Cluster) View(fn func(s *State)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	fn(c.st)
}

func (c *Cluster) IsLeader() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.role == roleLeader
}

type ClusterInfo struct {
	Term        uint64 `json:"term"`
	Role        string `json:"role"`
	LeaderID    string `json:"leaderId"`
	LeaderHTTP  string `json:"leaderHttp"`
	LeaderAlive bool   `json:"leaderAlive"`
	Self        string `json:"self"`
	Version     uint64 `json:"version"`
}

func (c *Cluster) Info() ClusterInfo {
	c.mu.Lock()
	defer c.mu.Unlock()
	r := []string{"follower", "candidate", "leader"}[c.role]
	return ClusterInfo{Term: c.term, Role: r, LeaderID: c.leaderID, LeaderHTTP: c.leaderHTTP,
		LeaderAlive: c.leaderAliveLocked(), Self: c.self.ID, Version: c.st.Version}
}

func (c *Cluster) leaderAliveLocked() bool {
	return c.role == roleLeader || (c.leaderID != "" && time.Since(c.lastLeaderContact) < 4*time.Second)
}

// LeaderHTTP – adres koordynatora (czeka do `wait`, jeśli trwa wybór).
func (c *Cluster) LeaderHTTP(wait time.Duration) (string, bool) {
	deadline := time.Now().Add(wait)
	for {
		c.mu.Lock()
		alive := c.leaderAliveLocked()
		addr, self := c.leaderHTTP, c.role == roleLeader
		c.mu.Unlock()
		if alive && addr != "" {
			return addr, self
		}
		if time.Now().After(deadline) {
			return "", false
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// ---------- zapis (tylko koordynator) ----------

var errRevision = errors.New("Nieaktualna wersja")

func (c *Cluster) Apply(fn func(s *State)) (uint64, error) { return c.applyChecked(nil, fn) }
func (c *Cluster) applyChecked(check func(*State) bool, fn func(s *State)) (uint64, error) {
	c.mu.Lock()
	if c.role != roleLeader {
		c.mu.Unlock()
		return 0, errNotLeader
	}
	if check != nil && !check(c.st) {
		c.mu.Unlock()
		return 0, errRevision
	}
	fn(c.st)
	c.st.Version++
	c.st.Term = c.term
	c.st.Leader = c.self.ID
	c.dirty = true
	v := c.st.Version
	c.notifyLocked()
	c.mu.Unlock()
	c.kick()
	return v, nil
}

// WaitCommit – czeka, aż większość głosujących potwierdzi wersję v.
func (c *Cluster) WaitCommit(v uint64, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		c.mu.Lock()
		if c.role != roleLeader {
			c.mu.Unlock()
			return false
		}
		n := 0
		for _, id := range c.st.Voters {
			if id == c.self.ID || (c.ackTerm[id] == c.st.Term && c.ackVer[id] >= v) {
				n++
			}
		}
		ok := n*2 > len(c.st.Voters)
		c.mu.Unlock()
		if ok {
			return true
		}
		time.Sleep(40 * time.Millisecond)
	}
	return false
}

// ---------- pętla główna ----------

func (c *Cluster) resetElectionLocked() {
	base := 2500*time.Millisecond + time.Duration(rand.Intn(1500))*time.Millisecond
	c.electionAt = time.Now().Add(base + c.penalty())
}

func (c *Cluster) Run(ctx context.Context) {
	go c.saverLoop()
	c.View(func(s *State) { publishTimings(s.Settings.Timings) })
	t := time.NewTicker(interval("control"))
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			t.Reset(interval("control"))
		case <-c.kickCh:
		}
		c.mu.Lock()
		role := c.role
		if role == roleLeader {
			if time.Since(c.lastHB) >= interval("heartbeat") || [2]uint64{c.st.Term, c.st.Version} != c.replVer {
				c.lastHB = time.Now()
				c.hbCount++
				c.replicateLocked()
			}
			c.checkQuorumLocked()
			c.mu.Unlock()
			continue
		}
		if role == roleFollower && time.Now().After(c.electionAt) {
			can := c.canCampaignLocked()
			c.resetElectionLocked()
			c.mu.Unlock()
			if can {
				go c.campaign()
			}
			continue
		}
		c.mu.Unlock()
	}
}

func (c *Cluster) canCampaignLocked() bool {
	cfg := c.cfg.Snapshot()
	if !cfg.SetupDone || !cfg.Limits.AllowCoordinator {
		return false
	}
	if c.st.isVoter(c.self.ID) {
		return true
	}
	return c.st.Settings.EmergencyTakeover && time.Since(c.lastLeaderContact) > 15*time.Second && len(c.st.Nodes) > 0 && c.st.Nodes[c.self.ID] != nil
}

type voteReq struct {
	Term      uint64 `json:"term"`
	Candidate string `json:"candidate"`
	StTerm    uint64 `json:"stTerm"`
	Version   uint64 `json:"version"`
	Emergency bool   `json:"emergency"`
	Transfer  bool   `json:"transfer"` // przekazanie roli przez koordynatora
}
type voteResp struct {
	Term    uint64 `json:"term"`
	Granted bool   `json:"granted"`
}
type pingResp struct {
	ID          string `json:"id"`
	Term        uint64 `json:"term"`
	LeaderID    string `json:"leaderId"`
	LeaderHTTP  string `json:"leaderHttp"`
	LeaderAlive bool   `json:"leaderAlive"`
	Version     uint64 `json:"version"`
	StTerm      uint64 `json:"stTerm"`
}

func (c *Cluster) campaign() { c.campaignEx(false) }

func (c *Cluster) campaignEx(transfer bool) {
	c.mu.Lock()
	if c.role != roleFollower {
		c.mu.Unlock()
		return
	}
	normalVoter := c.st.isVoter(c.self.ID)
	quorumLost := time.Since(c.lastLeaderContact) > 15*time.Second
	peers := map[string]string{}
	for id, n := range c.st.Nodes {
		if addr := c.addrLocked(id, n.HTTP); id != c.self.ID && addr != "" {
			peers[id] = addr
		}
	}
	voters := append([]string(nil), c.st.Voters...)
	key := c.cfg.Snapshot().ClusterKey
	c.mu.Unlock()

	electorate := voters
	emergency := false
	if !transfer && (!normalVoter || (quorumLost && !c.votersReachable(voters, peers, key))) {
		// Przejęcie awaryjne: sprawdzamy, kto realnie odpowiada i czy ktoś nadal widzi koordynatora.
		alive := []string{c.self.ID}
		var mu sync.Mutex
		var wg sync.WaitGroup
		leaderSeen := false
		for id, addr := range peers {
			wg.Add(1)
			go func(id, addr string) {
				defer wg.Done()
				var p pingResp
				if callJSON(context.Background(), "GET", "http://"+addr+"/internal/ping", key, nil, &p, 1500*time.Millisecond) == nil {
					mu.Lock()
					alive = append(alive, id)
					if p.LeaderAlive {
						leaderSeen = true
					}
					mu.Unlock()
				}
			}(id, addr)
		}
		wg.Wait()
		if leaderSeen || !c.cfg.Snapshot().Limits.AllowCoordinator {
			return
		}
		if normalVoter && !quorumLost {
			return
		}
		electorate = alive
		emergency = true
	}

	c.mu.Lock()
	if c.role != roleFollower {
		c.mu.Unlock()
		return
	}
	c.term++
	c.votedFor = c.self.ID
	c.role = roleCandidate
	c.saveMetaLocked()
	term := c.term
	req := voteReq{Term: term, Candidate: c.self.ID, StTerm: c.st.Term, Version: c.st.Version, Emergency: emergency, Transfer: transfer}
	c.mu.Unlock()

	granted := 1
	var mu sync.Mutex
	var wg sync.WaitGroup
	higher := uint64(0)
	for _, id := range electorate {
		if id == c.self.ID {
			continue
		}
		addr := peers[id]
		if addr == "" {
			continue
		}
		wg.Add(1)
		go func(addr string) {
			defer wg.Done()
			var r voteResp
			if callJSON(context.Background(), "POST", "http://"+addr+"/internal/vote", key, req, &r, 1500*time.Millisecond) == nil {
				mu.Lock()
				if r.Granted {
					granted++
				}
				if r.Term > higher {
					higher = r.Term
				}
				mu.Unlock()
			}
		}(addr)
	}
	wg.Wait()

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.role != roleCandidate || c.term != term {
		return
	}
	if higher > c.term {
		c.term = higher
		c.votedFor = ""
		c.role = roleFollower
		c.saveMetaLocked()
		c.resetElectionLocked()
		return
	}
	if granted*2 > len(electorate) {
		c.becomeLeaderLocked(emergency, electorate)
	} else {
		c.role = roleFollower
		c.resetElectionLocked()
	}
}

func (c *Cluster) votersReachable(voters []string, peers map[string]string, key string) bool {
	n := 0
	for _, v := range voters {
		if v == c.self.ID {
			n++
			continue
		}
		if addr := peers[v]; addr != "" {
			if callJSON(context.Background(), "GET", "http://"+addr+"/internal/ping", key, nil, nil, 1200*time.Millisecond) == nil {
				n++
			}
		}
	}
	return n*2 > len(voters)
}

func (c *Cluster) becomeLeaderLocked(emergency bool, electorate []string) {
	c.role = roleLeader
	c.leaderID = c.self.ID
	c.leaderHTTP = selfHTTP()
	c.becameLeaderAt = time.Now()
	c.emergency = emergency
	c.lastLeaderContact = time.Now()
	c.ackTerm, c.ackVer, c.ackTime, c.inflight = map[string]uint64{}, map[string]uint64{}, map[string]time.Time{}, map[string]bool{}
	for k, r := range c.reports { // raporty od poprzedniego koordynatora: liczymy świeżość od teraz
		cp := *r
		cp.ReceivedAt = time.Now().Add(-3 * time.Second)
		c.reports[k] = &cp
	}
	c.st.fix()
	if c.st.Nodes[c.self.ID] == nil {
		n := c.self
		n.HTTP = selfHTTP()
		n.Joined = time.Now()
		c.st.Nodes[c.self.ID] = &n
	} else {
		c.st.Nodes[c.self.ID].HTTP = selfHTTP()
		c.st.Nodes[c.self.ID].Name = c.self.Name
	}
	if emergency {
		c.st.Voters = append([]string(nil), electorate...)
		c.st.addEvent("warn", "Przejęcie awaryjne: koordynatorem jest "+c.self.Name+" (zwykli głosujący niedostępni)")
	} else {
		c.st.addEvent("ok", "Koordynatorem jest teraz "+c.self.Name)
	}
	if len(c.st.Voters) == 0 {
		c.st.Voters = []string{c.self.ID}
	}
	c.st.Version++
	c.st.Term = c.term
	c.st.Leader = c.self.ID
	c.dirty = true
	c.notifyLocked()
	logf("Zostałem koordynatorem (kadencja %d)", c.term)
}

func (c *Cluster) checkQuorumLocked() {
	if len(c.st.Voters) <= 1 || time.Since(c.becameLeaderAt) < 6*time.Second {
		return
	}
	n := 0
	for _, v := range c.st.Voters {
		if v == c.self.ID || time.Since(c.ackTime[v]) < 6*time.Second {
			n++
		}
	}
	if n*2 <= len(c.st.Voters) {
		logf("Utracono większość głosujących – oddaję rolę koordynatora")
		c.role = roleFollower
		c.leaderID = ""
		c.lastLeaderContact = time.Now().Add(-10 * time.Second)
		c.resetElectionLocked()
		c.notifyLocked()
	}
}

// ---------- replikacja ----------

type appendReq struct {
	Term       uint64             `json:"term"`
	Leader     string             `json:"leader"`
	LeaderHTTP string             `json:"leaderHttp"`
	StateGz    []byte             `json:"stateGz,omitempty"`
	Reports    map[string]*Report `json:"reports,omitempty"`
	Group      GroupScore         `json:"group"`
	Emergency  bool               `json:"emergency,omitempty"`
}
type appendResp struct {
	Term    uint64 `json:"term"`
	Ok      bool   `json:"ok"`
	StTerm  uint64 `json:"stTerm"`
	Version uint64 `json:"version"`
	// koordynator, którego słucha odpowiadający (rozstrzyganie po awarii sieci)
	LeaderID        string     `json:"leaderId,omitempty"`
	LeaderGroup     GroupScore `json:"leaderGroup"`
	LeaderEmergency bool       `json:"leaderEmergency,omitempty"`
}

func (c *Cluster) stateGzLocked() []byte {
	if c.gzVersion == [2]uint64{c.st.Term, c.st.Version} && c.gzCache != nil {
		return c.gzCache
	}
	var buf bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	json.NewEncoder(zw).Encode(c.st)
	zw.Close()
	c.gzCache = buf.Bytes()
	c.gzVersion = [2]uint64{c.st.Term, c.st.Version}
	return c.gzCache
}

func (c *Cluster) replicateLocked() {
	key := c.cfg.Snapshot().ClusterKey
	c.replVer = [2]uint64{c.st.Term, c.st.Version}
	withReports := c.hbCount%3 == 0
	var reports map[string]*Report
	if withReports {
		reports = map[string]*Report{}
		for k, v := range c.reports {
			reports[k] = v
		}
	}
	group := c.groupScoreLocked()
	for id, n := range c.st.Nodes {
		addr := c.addrLocked(id, n.HTTP)
		if id == c.self.ID || addr == "" || c.inflight[id] {
			continue
		}
		req := appendReq{Term: c.term, Leader: c.self.ID, LeaderHTTP: selfHTTP(), Reports: reports, Group: group, Emergency: c.emergency}
		if c.ackTerm[id] != c.st.Term || c.ackVer[id] != c.st.Version {
			req.StateGz = c.stateGzLocked()
		}
		c.inflight[id] = true
		go func(id, addr string, req appendReq) {
			var r appendResp
			err := callJSON(context.Background(), "POST", "http://"+addr+"/internal/append", key, req, &r, 3*time.Second)
			c.mu.Lock()
			defer c.mu.Unlock()
			c.inflight[id] = false
			if err != nil {
				return
			}
			if r.Term > c.term && c.role == roleLeader && r.LeaderID != "" && r.LeaderID != c.self.ID &&
				(c.emergency || r.LeaderEmergency) && c.groupScoreLocked().better(r.LeaderGroup) {
				// Po awarii sieci: druga grupa jest słabsza – to ona dołączy do nas (jej stan zostanie scalony).
				c.term = r.Term + 1
				c.saveMetaLocked()
				c.st.addEvent("warn", "Wykryto drugą grupę urządzeń po awarii sieci – łączę roje")
				c.st.Version++
				c.st.Term = c.term
				c.dirty = true
				c.notifyLocked()
				return
			}
			if r.Term > c.term {
				c.term = r.Term
				c.votedFor = ""
				c.role = roleFollower
				c.leaderID = ""
				c.saveMetaLocked()
				c.resetElectionLocked()
				c.notifyLocked()
				return
			}
			if r.Ok {
				c.ackTerm[id], c.ackVer[id], c.ackTime[id] = r.StTerm, r.Version, time.Now()
			}
		}(id, n.HTTP, req)
	}
}

// ---------- obsługa zapytań od innych węzłów ----------

func (c *Cluster) handleAppend(req appendReq) appendResp {
	var newSt *State
	if len(req.StateGz) > 0 {
		zr, err := gzip.NewReader(bytes.NewReader(req.StateGz))
		if err == nil {
			var s State
			if json.NewDecoder(zr).Decode(&s) == nil {
				s.fix()
				newSt = &s
			}
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	myResp := func() appendResp {
		r := appendResp{Term: c.term, Ok: false, StTerm: c.st.Term, Version: c.st.Version}
		if c.role == roleLeader {
			r.LeaderID, r.LeaderGroup, r.LeaderEmergency = c.self.ID, c.groupScoreLocked(), c.emergency
		} else {
			r.LeaderID, r.LeaderGroup, r.LeaderEmergency = c.leaderID, c.leaderGroup, c.leaderEmergency
		}
		return r
	}
	if req.Term < c.term {
		return myResp()
	}
	if c.role == roleFollower && c.leaderID != "" && req.Leader != c.leaderID && time.Since(c.lastLeaderContact) < 3*time.Second &&
		(c.leaderEmergency || req.Emergency) && c.leaderGroup.better(req.Group) {
		// po awarii sieci zgłasza się koordynator słabszej grupy – zostajemy przy swoim
		return myResp()
	}
	if c.role == roleLeader && req.Leader != c.self.ID && (c.emergency || req.Emergency) && c.groupScoreLocked().better(req.Group) {
		// drugi koordynator po awarii sieci, ale moja grupa jest silniejsza
		c.term = req.Term + 1
		c.saveMetaLocked()
		c.st.Version++
		c.st.Term = c.term
		c.dirty = true
		c.notifyLocked()
		return myResp()
	}
	if req.Term > c.term {
		c.term = req.Term
		c.votedFor = ""
		c.saveMetaLocked()
	}
	if c.role != roleFollower {
		c.role = roleFollower
	}
	changedLeader := c.leaderID != req.Leader
	c.leaderID, c.leaderHTTP = req.Leader, req.LeaderHTTP
	c.leaderGroup, c.leaderEmergency = req.Group, req.Emergency
	c.emergency = false
	c.lastLeaderContact = time.Now()
	c.resetElectionLocked()
	if newSt != nil {
		if old := c.st; old.Leader != "" && newSt.Leader != old.Leader && newSt.Leader == req.Leader {
			// zmiana koordynatora: wysyłamy nasz poprzedni stan do scalenia (nic nie ginie)
			go c.sendMerge(old, req.LeaderHTTP)
		}
		c.st = newSt
		c.dirty = true
		c.notifyLocked()
	} else if changedLeader {
		c.notifyLocked()
	}
	if req.Reports != nil {
		c.reports = req.Reports
	}
	return appendResp{Term: c.term, Ok: true, StTerm: c.st.Term, Version: c.st.Version}
}

func (c *Cluster) handleVote(req voteReq) voteResp {
	c.mu.Lock()
	defer c.mu.Unlock()
	// lojalność: jeśli niedawno słyszeliśmy koordynatora, nie dajemy się rozbić
	if !req.Transfer && (c.role == roleLeader || (c.leaderID != "" && time.Since(c.lastLeaderContact) < 2*time.Second)) {
		if c.leaderID != req.Candidate {
			return voteResp{Term: c.term, Granted: false}
		}
	}
	if req.Term < c.term {
		return voteResp{Term: c.term}
	}
	if req.Term > c.term {
		c.term = req.Term
		c.votedFor = ""
		c.role = roleFollower
		c.saveMetaLocked()
	}
	upToDate := req.StTerm > c.st.Term || (req.StTerm == c.st.Term && req.Version >= c.st.Version)
	if (c.votedFor == "" || c.votedFor == req.Candidate) && upToDate {
		c.votedFor = req.Candidate
		c.saveMetaLocked()
		c.resetElectionLocked()
		return voteResp{Term: c.term, Granted: true}
	}
	return voteResp{Term: c.term}
}

func (c *Cluster) handlePing() pingResp {
	c.mu.Lock()
	defer c.mu.Unlock()
	return pingResp{ID: c.self.ID, Term: c.term, LeaderID: c.leaderID, LeaderHTTP: c.leaderHTTP,
		LeaderAlive: c.leaderAliveLocked(), Version: c.st.Version, StTerm: c.st.Term}
}

// ---------- tworzenie / dołączanie ----------

func (c *Cluster) Bootstrap(name string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.st = newState(name)
	n := c.self
	n.Joined = time.Now()
	c.st.Nodes[c.self.ID] = &n
	c.st.Voters = []string{c.self.ID}
	c.term++
	c.saveMetaLocked()
	c.becomeLeaderLocked(false, nil)
	c.st.addEvent("ok", "Utworzono klaster „"+name+"”")
}

// learnLeader – zapamiętuje koordynatora (np. z odpowiedzi seeda), zanim przyjdzie replikacja.
func (c *Cluster) learnLeader(id, addr string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.role == roleLeader || addr == "" {
		return
	}
	if c.leaderID == "" || time.Since(c.lastLeaderContact) > 4*time.Second {
		c.leaderID, c.leaderHTTP = id, addr
	}
}

// ---------- raporty (stan na żywo) ----------

func (c *Cluster) SubmitReport(r *Report) {
	c.mu.Lock()
	defer c.mu.Unlock()
	r.ReceivedAt = time.Now()
	c.reports[r.ID] = r
}

func (c *Cluster) Reports() map[string]*Report {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]*Report, len(c.reports))
	for k, v := range c.reports {
		out[k] = v
	}
	return out
}

func (c *Cluster) LeaderSince() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.becameLeaderAt
}

// ---------- przekazywanie zapytań do koordynatora ----------

func (c *Cluster) proxyToLeader(w http.ResponseWriter, r *http.Request) {
	addr, self := c.LeaderHTTP(10 * time.Second)
	if addr == "" {
		httpErr(w, 503, "Brak koordynatora – trwa wybór, spróbuj za chwilę")
		return
	}
	if self {
		httpErr(w, 500, "wewnętrzny błąd przekazywania")
		return
	}
	target, _ := url.Parse("http://" + addr)
	p := httputil.NewSingleHostReverseProxy(target)
	p.FlushInterval = 100 * time.Millisecond
	p.Transport = httpClient.Transport // do innego urządzenia – przez TLS, gdy szyfrowanie włączone
	if r.Header.Get("X-Swarm-User") != "" {
		// użytkownik już sprawdzony na tym urządzeniu (need) – koordynator ufa urządzeniu roju
		r.Header.Set("Authorization", "Bearer "+c.cfg.Snapshot().ClusterKey)
	}
	r.Header.Set("X-Swarm-Node", "1")
	if h, _, err := net.SplitHostPort(r.RemoteAddr); err == nil && r.Header.Get("X-Swarm-Client") == "" {
		r.Header.Set("X-Swarm-Client", h)
	}
	stripBrowserCSRFHeaders(r) // proxied to the leader, key-authenticated – not a browser CSRF
	p.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		httpErr(w, 502, "Koordynator nie odpowiada: "+err.Error())
	}
	p.ServeHTTP(w, r)
}

// forwardJSON – wywołanie operacji u koordynatora (lokalnie, jeśli to my).
func (c *Cluster) forwardJSON(path string, in, out any) error {
	key := c.cfg.Snapshot().ClusterKey
	var lastErr error
	for attempt := 0; attempt < 6; attempt++ {
		addr, self := c.LeaderHTTP(8 * time.Second)
		if addr == "" {
			lastErr = errors.New("brak koordynatora")
			continue
		}
		if self {
			addr = "127.0.0.1:" + itoa(c.cfg.Snapshot().HTTPPort)
		}
		err := callJSON(context.Background(), "POST", "http://"+addr+path, key, in, out, 20*time.Second)
		if err == nil {
			return nil
		}
		var he *httpStatusError
		if errors.As(err, &he) && he.Code < 500 {
			return err
		}
		lastErr = err
		time.Sleep(700 * time.Millisecond)
	}
	return lastErr
}

func itoa(i int) string { return jsonNum(i) }

func jsonNum(i int) string {
	b, _ := json.Marshal(i)
	return string(b)
}

// ---------- przekazanie roli koordynatora ----------

// TransferTo – koordynator oddaje rolę lepiej nadającemu się urządzeniu.
func (c *Cluster) TransferTo(id string) bool {
	c.mu.Lock()
	if c.role != roleLeader {
		c.mu.Unlock()
		return false
	}
	n := c.st.Nodes[id]
	term := c.term
	c.mu.Unlock()
	if n == nil || n.HTTP == "" {
		return false
	}
	key := c.cfg.Snapshot().ClusterKey
	// najpierw upewniamy się, że następca ma aktualny stan
	c.kick()
	time.Sleep(600 * time.Millisecond)
	if err := callJSON(context.Background(), "POST", "http://"+n.HTTP+"/internal/timeout-now", key, map[string]any{"term": term, "from": c.self.ID}, nil, 3*time.Second); err != nil {
		return false
	}
	c.mu.Lock()
	if c.role == roleLeader && c.term == term {
		c.role = roleFollower
		c.leaderID = ""
		c.lastLeaderContact = time.Now().Add(-10 * time.Second)
		c.electionAt = time.Now().Add(10 * time.Second) // nie konkurujemy z następcą
		c.notifyLocked()
	}
	c.mu.Unlock()
	logf("Przekazuję rolę koordynatora urządzeniu %s", n.Name)
	return true
}

// handleTimeoutNow – następca zaczyna wybory natychmiast.
func (c *Cluster) handleTimeoutNow(term uint64) bool {
	c.mu.Lock()
	ok := c.role == roleFollower && term >= c.term && c.cfg.Snapshot().Limits.AllowCoordinator
	c.mu.Unlock()
	if ok {
		go c.campaignEx(true)
	}
	return ok
}

// addrLocked – adres urządzenia: świeży z wykrywania UDP (np. po zmianie IP przez router), inaczej zapisany.
func (c *Cluster) addrLocked(id, stored string) string {
	if c.resolve != nil {
		if a := c.resolve(id); a != "" {
			return a
		}
	}
	return stored
}
