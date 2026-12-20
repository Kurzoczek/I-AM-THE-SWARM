package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTimingBounds(t *testing.T) {
	if len(timingSpecs) != 22 || len(timingDefaults) != 22 {
		t.Fatal("missing or duplicated settings")
	}
	if err := timingDefaults.validate(); err != nil {
		t.Fatal(err)
	}
	for _, s := range timingSpecs {
		for _, n := range []int{s.Min - 1, s.Max + 1, 0} {
			if (timings{s.Key: n}).validate() == nil {
				t.Errorf("%s accepts %d", s.Key, n)
			}
		}
	}
	for _, v := range []timings{{"bad": 1}, {"control": 250, "heartbeat": 300}, {"pingTimeout": 3000, "ping": 3000}, {"retry": 120000, "missing": 60000}} {
		if v.validate() == nil {
			t.Error("accepted", v)
		}
	}
}
func TestTimingPatchAndPropagation(t *testing.T) {
	defer publishTimings(nil)
	st := newState("time")
	a := &App{cl: &Cluster{st: st, role: roleLeader}}
	apply := func(values timings) int {
		data, _ := json.Marshal(map[string]any{"version": settingsVersion(st), "changes": map[string]any{"timings": values}})
		r := httptest.NewRequest("PATCH", "/api/settings", bytes.NewReader(data))
		r.RemoteAddr = "127.0.0.1:8000"
		w := httptest.NewRecorder()
		a.handleSettings(w, r)
		return w.Code
	}
	if apply(timings{"report": 900, "files": 3500}) != 200 || interval("report") != 900*time.Millisecond {
		t.Fatal("not applied")
	}
	if apply(timings{"panel": 800}) != 200 || interval("files") != 3500*time.Millisecond {
		t.Fatal("partial update lost")
	}
	if apply(timings{"report": 10000}) != 400 || interval("report") != 900*time.Millisecond {
		t.Fatal("invalid timing changed state")
	}
	follower := &Cluster{st: st.clone()}
	publishTimings(nil)
	follower.notifyLocked()
	if interval("report") != 900*time.Millisecond {
		t.Fatal("replication")
	}
	if apply(timingDefaults) != 200 || interval("report") != 1500*time.Millisecond {
		t.Fatal("reset failed")
	}
}
