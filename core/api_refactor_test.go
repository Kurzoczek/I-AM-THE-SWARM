package main

import (
	"testing"
	"time"
)

func TestApplyConfigUpdateKeepsEmptyFields(t *testing.T) {
	c := Config{Name: "A", AutoJoin: "ask"}
	c.Dirs.Models = "/m"
	q := Config{AutoJoin: "bad", RAGEnabled: true, Lang: "EN"}
	applyConfigUpdate(&c, &q)
	if c.Name != "A" || c.Dirs.Models != "/m" || c.AutoJoin != "ask" {
		t.Fatalf("empty fields must keep values: %+v", c)
	}
	if !c.RAGEnabled || c.Lang != normLang("EN") {
		t.Fatalf("fields not copied: %+v", c)
	}
	q = Config{Name: "B", AutoJoin: "auto"}
	q.Dirs.Models = "/x"
	applyConfigUpdate(&c, &q)
	if c.Name != "B" || c.Dirs.Models != "/x" || c.AutoJoin != "auto" || c.RAGEnabled {
		t.Fatalf("update not applied: %+v", c)
	}
}

func TestRPCSettingsChanged(t *testing.T) {
	a := LlamaConfig{RPCPort: 50052}
	if rpcSettingsChanged(a, a) {
		t.Fatal("same settings reported as changed")
	}
	b := a
	b.ShareRAM = !a.ShareRAM
	if !rpcSettingsChanged(a, b) {
		t.Fatal("ShareRAM change not detected")
	}
}

func TestDeviceSummaryAndTooltip(t *testing.T) {
	if deviceSummary(nil) != "" {
		t.Fatal("nil report")
	}
	r := &Report{LoadedModel: "m", Reason: "bateria"}
	r.Metrics = Metrics{CPUPercent: 12.4, RAMTotal: 100, RAMAvail: 60, Battery: -1}
	if got, want := deviceSummary(r), "CPU 12% · RAM 40% · model: m · ⏸ bateria"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	if got, want := statusTooltip("L", "J", "", "v1", 2), "I am THE SWARM\nL\nJ\n⬆ Dostępna wersja v1\n📶 Prośby o dołączenie: 2"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestImportantEvent(t *testing.T) {
	if !importantEvent(Event{Level: "error", T: time.Now()}) {
		t.Fatal("errors are important")
	}
	if importantEvent(Event{Level: "info", Text: "zwykły wpis"}) {
		t.Fatal("ordinary event marked important")
	}
}

func TestPasswordTooShort(t *testing.T) {
	if !passwordTooShort("ąćęłńóś") || passwordTooShort("ąćęłńóśź") {
		t.Fatal("length must be counted in characters")
	}
}
