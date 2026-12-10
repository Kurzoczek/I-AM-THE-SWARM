package main

// Wykrywanie urządzeń w sieci Wi‑Fi (rozgłoszenia UDP) oraz nazwa
// iamtheswarm.local wskazująca bieżącego koordynatora (mDNS).

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Beacon struct {
	Tag         string `json:"tag"` // skrót klucza klastra (bez ujawniania klucza)
	ClusterName string `json:"cluster"`
	ID          string `json:"id"`
	Name        string `json:"name"`
	HTTP        string `json:"http"`
	Leader      bool   `json:"leader"`
	Setup       bool   `json:"setup"` // czy urządzenie jest już skonfigurowane
	Platform    string `json:"platform"`
}

type FoundNode struct {
	Beacon
	Seen time.Time `json:"seen"`
}

type Discovery struct {
	app   *App
	mu    sync.Mutex
	found map[string]*FoundNode
}

func newDiscovery(app *App) *Discovery { return &Discovery{app: app, found: map[string]*FoundNode{}} }

func (d *Discovery) Found() []*FoundNode {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out []*FoundNode
	for _, f := range d.found {
		if time.Since(f.Seen) < 15*time.Second && f.ID != d.app.self.ID {
			c := *f
			out = append(out, &c)
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Name < out[b].Name })
	return out
}

func (d *Discovery) Run(ctx context.Context) {
	port := d.app.cfg.Snapshot().DiscPort
	go d.listen(ctx, port)
	go d.mdns(ctx)
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	for {
		d.send(port)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func broadcastAddrs() []string {
	out := []string{"255.255.255.255"}
	ifs, _ := net.Interfaces()
	for _, ifc := range ifs {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			ipn, ok := a.(*net.IPNet)
			if !ok || ipn.IP.To4() == nil {
				continue
			}
			ip := ipn.IP.To4()
			mask := ipn.Mask
			if len(mask) == 16 {
				mask = mask[12:]
			}
			b := make(net.IP, 4)
			for i := 0; i < 4; i++ {
				b[i] = ip[i] | ^mask[i]
			}
			out = append(out, b.String())
		}
	}
	return out
}

func (d *Discovery) send(port int) {
	cfg := d.app.cfg.Snapshot()
	b := Beacon{ID: d.app.self.ID, Name: cfg.Name, HTTP: selfHTTP(), Setup: cfg.SetupDone, Platform: platformName()}
	if cfg.SetupDone {
		b.Tag = clusterTag(cfg.ClusterKey)
		b.ClusterName = cfg.ClusterName
		b.Leader = d.app.cl.IsLeader()
	}
	data, _ := json.Marshal(b)
	conn, err := net.ListenPacket("udp4", ":0")
	if err != nil {
		return
	}
	defer conn.Close()
	for _, a := range broadcastAddrs() {
		if ua, err := net.ResolveUDPAddr("udp4", net.JoinHostPort(a, strconv.Itoa(port))); err == nil {
			conn.WriteTo(data, ua)
		}
	}
}

func (d *Discovery) listen(ctx context.Context, port int) {
	pc, err := listenUDPShared(fmt.Sprintf(":%d", port))
	if err != nil {
		logf("Wykrywanie UDP niedostępne (%v) – użyj ręcznego adresu", err)
		return
	}
	go func() { <-ctx.Done(); pc.Close() }()
	buf := make([]byte, 4096)
	for {
		n, _, err := pc.ReadFrom(buf)
		if err != nil {
			return
		}
		var b Beacon
		if json.Unmarshal(buf[:n], &b) != nil || b.ID == "" {
			continue
		}
		d.mu.Lock()
		d.found[b.ID] = &FoundNode{Beacon: b, Seen: time.Now()}
		d.mu.Unlock()
		cfg := d.app.cfg.Snapshot()
		if cfg.SetupDone && b.Tag == clusterTag(cfg.ClusterKey) && b.Leader {
			d.app.cl.learnLeader(b.ID, b.HTTP)
		}
	}
}

// Candidates – adresy węzłów naszego klastra (do ponownego dołączenia).
func (d *Discovery) Candidates() []string {
	cfg := d.app.cfg.Snapshot()
	tag := clusterTag(cfg.ClusterKey)
	var out []string
	for _, f := range d.Found() {
		if f.Tag == tag {
			if f.Leader {
				out = append([]string{f.HTTP}, out...)
			} else {
				out = append(out, f.HTTP)
			}
		}
	}
	return append(out, cfg.Seeds...)
}

// ---------- mDNS: iamtheswarm.local → koordynator ----------

const mdnsName = "iamtheswarm.local"

func (d *Discovery) mdns(ctx context.Context) {
	group := &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: 5353}
	conn, err := net.ListenMulticastUDP("udp4", nil, group)
	if err != nil {
		logf("mDNS niedostępne (%v) – panel otworzysz przez adres IP", err)
		return
	}
	go func() { <-ctx.Done(); conn.Close() }()
	buf := make([]byte, 1500)
	for {
		n, src, err := conn.ReadFromUDP(buf)
		if err != nil {
			return
		}
		if !d.app.cl.IsLeader() {
			continue
		}
		name, qtype, ok := parseMDNSQuestion(buf[:n])
		if !ok || !strings.EqualFold(name, mdnsName) || (qtype != 1 && qtype != 255) {
			continue
		}
		ip := net.ParseIP(strings.Split(selfHTTP(), ":")[0]).To4()
		if ip == nil {
			continue
		}
		resp := buildMDNSAnswer(mdnsName, ip)
		out, err := net.DialUDP("udp4", nil, group)
		if err == nil {
			out.Write(resp)
			out.Close()
		}
		if src != nil && src.Port != 5353 { // zapytanie „jednorazowe” – odpowiedź bezpośrednio
			if u, err := net.DialUDP("udp4", nil, src); err == nil {
				u.Write(resp)
				u.Close()
			}
		}
	}
}

func parseMDNSQuestion(b []byte) (string, uint16, bool) {
	if len(b) < 12 || binary.BigEndian.Uint16(b[2:])&0x8000 != 0 || binary.BigEndian.Uint16(b[4:]) == 0 {
		return "", 0, false
	}
	i := 12
	var labels []string
	for i < len(b) {
		l := int(b[i])
		if l == 0 {
			i++
			break
		}
		if l&0xC0 != 0 || i+1+l > len(b) {
			return "", 0, false
		}
		labels = append(labels, string(b[i+1:i+1+l]))
		i += 1 + l
	}
	if i+4 > len(b) {
		return "", 0, false
	}
	return strings.Join(labels, "."), binary.BigEndian.Uint16(b[i:]), true
}

func buildMDNSAnswer(name string, ip net.IP) []byte {
	b := []byte{0, 0, 0x84, 0, 0, 0, 0, 1, 0, 0, 0, 0}
	for _, l := range strings.Split(name, ".") {
		b = append(b, byte(len(l)))
		b = append(b, l...)
	}
	b = append(b, 0)
	b = append(b, 0, 1, 0x80, 1) // typ A, klasa IN + cache-flush
	b = append(b, 0, 0, 0, 30)   // TTL 30 s (koordynator może się zmienić)
	b = append(b, 0, 4)
	b = append(b, ip...)
	return b
}

// AddrOf – aktualny adres urządzenia z rozgłoszeń UDP tego samego roju (świeższe niż 15 s).
func (d *Discovery) AddrOf(id string) string {
	tag := clusterTag(d.app.cfg.Snapshot().ClusterKey)
	d.mu.Lock()
	defer d.mu.Unlock()
	if f := d.found[id]; f != nil && f.Tag == tag && time.Since(f.Seen) < 15*time.Second {
		return f.HTTP
	}
	return ""
}
