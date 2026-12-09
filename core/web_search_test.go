package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRunSearXSearch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") != "llama test" {
			t.Fatalf("unexpected query: %q", r.URL.Query().Get("q"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"results":[{"title":"Llama test","url":"https://example.com/llama","content":"Test result"}]}`))
	}))
	defer server.Close()

	req := httptest.NewRequest("GET", "http://127.0.0.1/api/local/web-search", nil)
	results, err := runWebSearch(req, "searxng", server.URL, "llama test")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Source != "searxng" {
		t.Fatalf("unexpected SearXNG results: %+v", results)
	}
}

func TestSensitiveSearchQueryRedaction(t *testing.T) {
	filtered, found := filterSensitiveData("Find account for a@example.com")
	if len(found) == 0 || filtered == "Find account for a@example.com" {
		t.Fatalf("search query was not redacted: %q, %v", filtered, found)
	}
}

func TestParseDuckDuckGo(t *testing.T) {
	page := `<a rel="nofollow" class="result__a" href="//duckduckgo.com/l/?uddg=https%3A%2F%2Fexample.com%2Fa&amp;rut=x">Ex <b>A</b></a>
<a class="result__snippet" href="x">Snippet <b>one</b></a>
<a rel="nofollow" class="result__a" href="https://b.org/">B</a>
<div class="result__snippet">Second &amp; more</div>`
	got := parseDuckDuckGo(page)
	if len(got) != 2 {
		t.Fatalf("got %d results", len(got))
	}
	if got[0].URL != "https://example.com/a" || got[0].Title != "Ex A" || got[0].Snippet != "Snippet one" || got[0].Source != "duckduckgo" {
		t.Fatalf("first: %+v", got[0])
	}
	if got[1].URL != "https://b.org/" || got[1].Snippet != stripHTML("Second &amp; more") {
		t.Fatalf("second: %+v", got[1])
	}
}
