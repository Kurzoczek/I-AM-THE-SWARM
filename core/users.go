package main

// Konta użytkowników, hasła, sesje i role.
//
// Role (od najmniejszych uprawnień):
//   viewer   – podgląd stanu roju,
//   user     – czat, zadania, pliki,
//   operator – + zarządzanie urządzeniami (ustawienia, restart, wstrzymanie, dołączanie),
//   admin    – + ustawienia roju, konta, klucze API, klucz roju.
// Klucz roju działa jak konto administratora (to „klucz główny” – trzymaj go w tajemnicy).
// Panel na samym urządzeniu (127.0.0.1) może działać bez logowania (ustawienie roju).

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"net"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	lvlNone = iota
	lvlViewer
	lvlUser
	lvlOperator
	lvlAdmin
)

var roleLevel = map[string]int{"viewer": lvlViewer, "user": lvlUser, "operator": lvlOperator, "admin": lvlAdmin}

type User struct {
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	Salt      string    `json:"salt,omitempty"`
	Hash      string    `json:"hash,omitempty"`
	Iter      int       `json:"iter,omitempty"`
	Disabled  bool      `json:"disabled,omitempty"`
	Created   time.Time `json:"created"`
	LastLogin time.Time `json:"lastLogin,omitempty"`
}

type Session struct {
	User    string    `json:"user"`
	Created time.Time `json:"created"`
	Expires time.Time `json:"expires"`
	Agent   string    `json:"agent,omitempty"`
	IP      string    `json:"ip,omitempty"`
	SignPub string    `json:"signPub,omitempty"` // ephemeral action-signing public key (ECDSA P-256 SPKI b64); private stays in the browser's RAM, dies with the session
}

// ---------- hasła: PBKDF2-HMAC-SHA256 ----------

const pbkdfIter = 210000

func pbkdf2(password, salt []byte, iter int) []byte {
	prf := hmac.New(sha256.New, password)
	prf.Write(salt)
	prf.Write([]byte{0, 0, 0, 1})
	u := prf.Sum(nil)
	out := append([]byte(nil), u...)
	for i := 1; i < iter; i++ {
		prf.Reset()
		prf.Write(u)
		u = prf.Sum(u[:0])
		for j := range out {
			out[j] ^= u[j]
		}
	}
	return out
}

func hashPassword(pw string) (salt, hash string, iter int) {
	s := make([]byte, 16)
	rand.Read(s)
	return hex.EncodeToString(s), hex.EncodeToString(pbkdf2([]byte(pw), s, pbkdfIter)), pbkdfIter
}

func (u *User) check(pw string) bool {
	s, err := hex.DecodeString(u.Salt)
	if err != nil || u.Iter <= 0 {
		return false
	}
	h := hex.EncodeToString(pbkdf2([]byte(pw), s, u.Iter))
	return subtle.ConstantTimeCompare([]byte(h), []byte(u.Hash)) == 1
}

func tokenHash(t string) string {
	h := sha256.Sum256([]byte(t))
	return hex.EncodeToString(h[:])
}

func newToken() string {
	b := make([]byte, 24)
	rand.Read(b)
	return "sess-" + hex.EncodeToString(b)
}

var reUserName = regexp.MustCompile(`^[\p{L}\p{N}._ -]{2,40}$`)

func userKey(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

// ---------- kto pyta? ----------

type Identity struct {
	Name  string `json:"name"`
	Role  string `json:"role"`
	Level int    `json:"level"`
	Via   string `json:"via"` // key | session | local | node
}

func levelRole(l int) string {
	for r, v := range roleLevel {
		if v == l {
			return r
		}
	}
	return ""
}

func (a *App) identity(r *http.Request) Identity {
	cfg := a.cfg.Snapshot()
	k := keyFromRequest(r)
	if cfg.ClusterKey != "" && subtle.ConstantTimeCompare([]byte(k), []byte(cfg.ClusterKey)) == 1 {
		// żądanie przekazane przez inne urządzenie roju w imieniu zalogowanego użytkownika
		if u := r.Header.Get("X-Swarm-User"); u != "" {
			l := roleLevel[r.Header.Get("X-Swarm-Role")]
			if l > lvlNone {
				return Identity{Name: u, Role: levelRole(l), Level: l, Via: "node"}
			}
		}
		return Identity{Name: "klucz roju", Role: "admin", Level: lvlAdmin, Via: "key"}
	}
	var id Identity
	localFree := false
	a.cl.View(func(s *State) {
		localFree = s.Settings.LocalAccess != "login"
		if !strings.HasPrefix(k, "sess-") {
			return
		}
		ses := s.Sessions[tokenHash(k)]
		if ses == nil || time.Now().After(ses.Expires) {
			return
		}
		u := s.Users[userKey(ses.User)]
		if u == nil || u.Disabled {
			return
		}
		id = Identity{Name: u.Name, Role: u.Role, Level: roleLevel[u.Role], Via: "session"}
	})
	if id.Level > lvlNone {
		return id
	}
	if localFree && trustedLocal(r) && r.Header.Get("X-Swarm-User") == "" {
		return Identity{Name: "to urządzenie", Role: "admin", Level: lvlAdmin, Via: "local"}
	}
	return Identity{}
}

// need – panel/API: wymagany poziom uprawnień.
func (a *App) need(level int, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !a.cfg.Snapshot().SetupDone {
			httpErr(w, 401, "Urządzenie nie jest jeszcze w roju")
			return
		}
		id := a.identity(r)
		if id.Level == lvlNone {
			httpErr(w, 401, "Zaloguj się")
			return
		}
		if id.Level < level {
			httpErr(w, 403, "Brak uprawnień (potrzebna rola: "+levelRole(level)+", masz: "+id.Role+")")
			return
		}
		if a.enforceActionSig(w, r, id) { // podpis działań (gdy włączone) – może odrzucić
			return
		}
		// dalej (np. do koordynatora) żądanie idzie już w imieniu tego użytkownika
		r.Header.Set("X-Swarm-User", id.Name)
		r.Header.Set("X-Swarm-Role", id.Role)
		h(w, r)
	}
}

// byMethod – odczyt dla jednej roli, zmiany dla innej.
func (a *App) byMethod(read, write int, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := write
		if r.Method == "GET" || r.Method == "HEAD" {
			l = read
		}
		a.need(l, h)(w, r)
	}
}

// ---------- logowanie ----------

type loginLimiter struct {
	mu    sync.Mutex
	fails map[string][]time.Time
}

var limiter = &loginLimiter{fails: map[string][]time.Time{}}

func (l *loginLimiter) blocked(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	var keep []time.Time
	for _, t := range l.fails[ip] {
		if time.Since(t) < 5*time.Minute {
			keep = append(keep, t)
		}
	}
	l.fails[ip] = keep
	return len(keep) >= 8
}

// dummyUser – a password check for names that do not exist.
var dummyUser = sync.OnceValue(func() *User {
	s, h, it := hashPassword("x")
	return &User{Salt: s, Hash: h, Iter: it}
})

func (l *loginLimiter) fail(ip string) {
	l.mu.Lock()
	if len(l.fails) > 10000 { // many addresses (e.g. IPv6) – forget the old ones
		for k, ts := range l.fails {
			if len(ts) == 0 || time.Since(ts[len(ts)-1]) > 5*time.Minute {
				delete(l.fails, k)
			}
		}
	}
	l.fails[ip] = append(l.fails[ip], time.Now())
	l.mu.Unlock()
}

func (a *App) clientIP(r *http.Request) string {
	if f := r.Header.Get("X-Swarm-Client"); f != "" && keyOK(r, a.cfg.Snapshot().ClusterKey) {
		return f
	}
	h, _, _ := net.SplitHostPort(r.RemoteAddr)
	return h
}

func (a *App) handleLogin(w http.ResponseWriter, r *http.Request) {
	var q struct{ Name, Password string }
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10) // no login needs more; the endpoint is open to anyone
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	ip := a.clientIP(r)
	if limiter.blocked(ip) {
		httpErr(w, 429, "Zbyt wiele nieudanych prób – spróbuj za kilka minut")
		return
	}
	var u *User
	a.cl.View(func(s *State) {
		if x := s.Users[userKey(q.Name)]; x != nil {
			cp := *x
			u = &cp
		}
	})
	if u == nil {
		dummyUser().check(q.Password) // the same time as a real check – no way to tell which names exist
	}
	if u == nil || u.Disabled || !u.check(q.Password) {
		limiter.fail(ip)
		time.Sleep(400 * time.Millisecond)
		httpErr(w, 401, "Zła nazwa użytkownika lub hasło")
		return
	}
	tok := newToken()
	ua := r.UserAgent()
	if len(ua) > 80 {
		ua = ua[:80]
	}
	_, err := a.cl.Apply(func(st *State) {
		st.Sessions[tokenHash(tok)] = &Session{User: u.Name, Created: time.Now(), Expires: time.Now().Add(30 * 24 * time.Hour), Agent: ua, IP: ip}
		if x := st.Users[userKey(u.Name)]; x != nil {
			x.LastLogin = time.Now()
		}
		st.pruneSessions()
	})
	if err != nil {
		httpErr(w, 503, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"token": tok, "user": u.Name, "role": u.Role})
}

func (a *App) handleLogout(w http.ResponseWriter, r *http.Request) {
	k := keyFromRequest(r)
	if strings.HasPrefix(k, "sess-") {
		a.cl.Apply(func(st *State) { delete(st.Sessions, tokenHash(k)) })
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (a *App) handleMe(w http.ResponseWriter, r *http.Request) {
	id := a.identity(r)
	if id.Level == lvlNone {
		httpErr(w, 401, "Zaloguj się")
		return
	}
	users := 0
	a.cl.View(func(s *State) { users = len(s.Users) })
	writeJSON(w, 200, map[string]any{"identity": id, "users": users})
}

func (s *State) pruneSessions() {
	for k, ses := range s.Sessions {
		if time.Now().After(ses.Expires) || s.Users[userKey(ses.User)] == nil {
			delete(s.Sessions, k)
		}
	}
}

// ---------- zarządzanie kontami (administrator) ----------

type userView struct {
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	Disabled  bool      `json:"disabled"`
	Created   time.Time `json:"created"`
	LastLogin time.Time `json:"lastLogin"`
	Sessions  int       `json:"sessions"`
}

// minPasswordLen – minimum password length (in characters).
const minPasswordLen = 8

const msgPasswordTooShort = "Hasło musi mieć co najmniej 8 znaków"

// handleUsers – account management (admins): list, create, change, delete.
func (a *App) handleUsers(w http.ResponseWriter, r *http.Request) {
	name := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/users"), "/")
	switch {
	case r.Method == "GET":
		writeJSON(w, 200, a.listUsers())
	case r.Method == "POST" && name == "":
		a.createUser(w, r)
	case (r.Method == "PUT" || r.Method == "POST") && name != "":
		a.updateUser(w, r, name)
	case r.Method == "DELETE" && name != "":
		a.deleteUser(w, r, name)
	default:
		httpErr(w, 405, "GET, POST, PUT, DELETE")
	}
}

// listUsers – accounts with the number of their active sessions (sessions are counted in one
// pass instead of once per account).
func (a *App) listUsers() []userView {
	var out []userView
	a.cl.View(func(s *State) {
		now := time.Now()
		active := map[string]int{}
		for _, ses := range s.Sessions {
			if now.Before(ses.Expires) {
				active[userKey(ses.User)]++
			}
		}
		for _, u := range s.Users {
			out = append(out, userView{u.Name, u.Role, u.Disabled, u.Created, u.LastLogin, active[userKey(u.Name)]})
		}
	})
	return out
}

func passwordTooShort(p string) bool { return len([]rune(p)) < minPasswordLen }

func (a *App) createUser(w http.ResponseWriter, r *http.Request) {
	me := a.identity(r)
	var q struct{ Name, Password, Role string }
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	q.Name = strings.TrimSpace(q.Name)
	if !reUserName.MatchString(q.Name) {
		httpErr(w, 400, "Nazwa: 2–40 znaków (litery, cyfry, spacja, . _ -)")
		return
	}
	if passwordTooShort(q.Password) {
		httpErr(w, 400, msgPasswordTooShort)
		return
	}
	if roleLevel[q.Role] == 0 {
		q.Role = "user"
	}
	salt, hash, iter := hashPassword(q.Password)
	exists := false
	_, err := a.cl.Apply(func(st *State) {
		if st.Users[userKey(q.Name)] != nil {
			exists = true
			return
		}
		st.Users[userKey(q.Name)] = &User{Name: q.Name, Role: q.Role, Salt: salt, Hash: hash, Iter: iter, Created: time.Now()}
		st.addEvent("info", "Utworzono konto „"+q.Name+"” ("+q.Role+") – "+me.Name)
	})
	if err != nil {
		httpErr(w, 503, err.Error())
		return
	}
	if exists {
		httpErr(w, 409, "Takie konto już istnieje")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

// updateUser – role, blocking, password, logout. The last administrator cannot lose the role
// or be blocked.
func (a *App) updateUser(w http.ResponseWriter, r *http.Request, name string) {
	me := a.identity(r)
	var q struct {
		Role, Password string
		Disabled       *bool
		Logout         bool
	}
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	if q.Password != "" && passwordTooShort(q.Password) {
		httpErr(w, 400, msgPasswordTooShort)
		return
	}
	var salt, hash string
	var iter int
	if q.Password != "" {
		salt, hash, iter = hashPassword(q.Password) // slow on purpose – outside the state lock
	}
	msg := ""
	a.cl.Apply(func(st *State) {
		u := st.Users[userKey(name)]
		if u == nil {
			msg = "nie ma takiego konta"
			return
		}
		lastAdmin := u.Role == "admin" && st.adminCount() <= 1
		if q.Role != "" && roleLevel[q.Role] > 0 {
			if lastAdmin && q.Role != "admin" {
				msg = "To ostatni administrator – najpierw nadaj rolę administratora innemu kontu"
				return
			}
			u.Role = q.Role
		}
		if q.Disabled != nil {
			if *q.Disabled && u.Role == "admin" && st.adminCount() <= 1 {
				msg = "Nie można zablokować ostatniego administratora"
				return
			}
			u.Disabled = *q.Disabled
		}
		if q.Password != "" {
			u.Salt, u.Hash, u.Iter = salt, hash, iter
		}
		if q.Password != "" || q.Logout || u.Disabled {
			st.logoutUser(u.Name)
		}
		st.addEvent("info", "Zmieniono konto „"+u.Name+"” – "+me.Name)
	})
	if msg != "" {
		httpErr(w, 400, msg)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

// deleteUser – removes an account (a missing account is not an error); not the last administrator.
func (a *App) deleteUser(w http.ResponseWriter, r *http.Request, name string) {
	me := a.identity(r)
	msg := ""
	a.cl.Apply(func(st *State) {
		u := st.Users[userKey(name)]
		if u == nil {
			return
		}
		if u.Role == "admin" && st.adminCount() <= 1 {
			msg = "Nie można usunąć ostatniego administratora"
			return
		}
		st.logoutUser(u.Name)
		delete(st.Users, userKey(name))
		st.addEvent("info", "Usunięto konto „"+u.Name+"” – "+me.Name)
	})
	if msg != "" {
		httpErr(w, 400, msg)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *State) adminCount() int {
	n := 0
	for _, u := range s.Users {
		if u.Role == "admin" && !u.Disabled {
			n++
		}
	}
	return n
}

func (s *State) logoutUser(name string) {
	for k, ses := range s.Sessions {
		if userKey(ses.User) == userKey(name) {
			delete(s.Sessions, k)
		}
	}
}

// handlePassword – zmiana własnego hasła.
func (a *App) handlePassword(w http.ResponseWriter, r *http.Request) {
	me := a.identity(r)
	var q struct{ Old, New string }
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	if passwordTooShort(q.New) {
		httpErr(w, 400, msgPasswordTooShort)
		return
	}
	var u *User
	a.cl.View(func(s *State) {
		if x := s.Users[userKey(me.Name)]; x != nil {
			cp := *x
			u = &cp
		}
	})
	if u == nil {
		httpErr(w, 400, "Hasło zmienia się na koncie użytkownika (zalogowano kluczem roju lub lokalnie)")
		return
	}
	if !u.check(q.Old) {
		httpErr(w, 401, "Złe obecne hasło")
		return
	}
	salt, hash, iter := hashPassword(q.New)
	cur := keyFromRequest(r)
	a.cl.Apply(func(st *State) {
		if x := st.Users[userKey(me.Name)]; x != nil {
			x.Salt, x.Hash, x.Iter = salt, hash, iter
			st.logoutUser(x.Name)
			if strings.HasPrefix(cur, "sess-") { // bieżąca sesja zostaje
				st.Sessions[tokenHash(cur)] = &Session{User: x.Name, Created: time.Now(), Expires: time.Now().Add(30 * 24 * time.Hour)}
			}
		}
	})
	writeJSON(w, 200, map[string]any{"ok": true})
}

// ---------- stan dla panelu: bez tajemnic ----------

func sanitizeState(st *State, level int) {
	for _, u := range st.Users {
		u.Salt, u.Hash, u.Iter = "", "", 0
	}
	st.Sessions = nil
	if level < lvlAdmin {
		st.Settings.HFToken = ""
		for i := range st.Settings.APIKeys {
			k := st.Settings.APIKeys[i].Key
			if len(k) > 8 {
				st.Settings.APIKeys[i].Key = k[:6] + "…"
			}
		}
		if level < lvlOperator {
			st.Users = nil
		}
	}
}

// bufferedResponse – a response kept in memory until it may be sent.
type bufferedResponse struct {
	header http.Header
	code   int
	body   []byte
}

func (b *bufferedResponse) Header() http.Header  { return b.header }
func (b *bufferedResponse) WriteHeader(code int) { b.code = code }
func (b *bufferedResponse) Write(p []byte) (int, error) {
	b.body = append(b.body, p...)
	return len(p), nil
}

// handleLoginRoute – /api/login. Accounts live on the coordinator; when another device passes the
// login on, the answer waits until the new session reaches this device – otherwise the panel's
// next request here was refused with "log in" (found in the failure simulation: 7 of 10 logins).
func (a *App) handleLoginRoute(w http.ResponseWriter, r *http.Request) {
	if a.cl.IsLeader() {
		a.handleLogin(w, r)
		return
	}
	// the coordinator counts failed logins per real client address, not per device in between
	if h, _, err := net.SplitHostPort(r.RemoteAddr); err == nil && !keyOK(r, a.cfg.Snapshot().ClusterKey) {
		r.Header.Set("X-Swarm-Client", h)
		r.Header.Set("Authorization", "Bearer "+a.cfg.Snapshot().ClusterKey)
	}
	rec := &bufferedResponse{header: http.Header{}, code: 200}
	a.cl.proxyToLeader(rec, r)
	if rec.code == 200 {
		var resp struct{ Token string }
		if json.Unmarshal(rec.body, &resp) == nil && resp.Token != "" {
			h := tokenHash(resp.Token)
			for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
				seen := false
				a.cl.View(func(s *State) { seen = s.Sessions[h] != nil })
				if seen {
					break
				}
			}
		}
	}
	for k, v := range rec.header {
		w.Header()[k] = v
	}
	w.WriteHeader(rec.code)
	w.Write(rec.body)
}
