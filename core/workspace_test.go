package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPanelWorkspace(t *testing.T) {
	a := &App{}
	for _, tab := range []string{"czat", "obrazy", "dokumenty", "muzyka", "zadania"} {
		w := httptest.NewRecorder()
		a.handleIndex(w, httptest.NewRequest("GET", "/"+tab, nil))
		html := w.Body.String()
		if w.Code != http.StatusOK || !strings.Contains(html, "/workspace.js") || !strings.Contains(html, "/workspace.css") {
			t.Errorf("workspace is not available at /%s", tab)
		}
	}
	for ext, media := range map[string]string{"js": "text/javascript", "css": "text/css"} {
		w := httptest.NewRecorder()
		a.handleWorkspace(w, httptest.NewRequest("GET", "/workspace."+ext, nil))
		if w.Code != http.StatusOK || w.Body.Len() == 0 || !strings.HasPrefix(w.Header().Get("Content-Type"), media) {
			t.Errorf("invalid workspace.%s response (%d)", ext, w.Code)
		}
	}
}

func TestChatDisconnectPolicy(t *testing.T) {
	for _, tc := range []struct {
		stream bool
		header string
		keep   bool
	}{
		{true, "", false}, {true, "0", false}, {false, "1", false}, {true, "1", true},
	} {
		r := httptest.NewRequest("POST", "/v1/chat/completions", nil)
		r.Header.Set("X-Swarm-Continue", tc.header)
		if keepChatOnDisconnect(r, tc.stream) != tc.keep {
			t.Errorf("unexpected disconnect behaviour for stream=%v, header=%q", tc.stream, tc.header)
		}
	}
}
