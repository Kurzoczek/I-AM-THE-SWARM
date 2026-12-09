package main

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
)

type WebSearchResult struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Snippet string `json:"snippet,omitempty"`
	Source  string `json:"source"`
}

func stripHTML(s string) string {
	s = regexp.MustCompile(`<[^>]+>`).ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	return strings.Join(strings.Fields(s), " ")
}

func (a *App) handleWebSearch(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" && r.Method != "POST" {
		httpErr(w, 405, r.Method)
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if r.Method == "POST" {
		var q struct {
			Query string `json:"q"`
		}
		if err := readJSON(r, &q); err != nil {
			httpErr(w, 400, err.Error())
			return
		}
		query = strings.TrimSpace(q.Query)
	}
	if query == "" {
		httpErr(w, 422, "Podaj frazę wyszukiwania")
		return
	}
	filtered, found := filterSensitiveData(query)
	if len(found) > 0 {
		query = filtered
	}
	cfg := a.cfg.Snapshot()
	if !cfg.WebSearchEnabled {
		httpErr(w, 409, "Wyszukiwanie w internecie jest wyłączone")
		return
	}
	provider := strings.ToLower(strings.TrimSpace(cfg.WebSearchProvider))
	if provider == "" {
		provider = "duckduckgo"
	}
	results, err := runWebSearch(r, provider, cfg.SearXURL, query)
	if err != nil {
		httpErr(w, 502, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{
		"provider": provider,
		"query":    query,
		"redacted": found,
		"results":  results,
	})
}

// Web search limits.
const (
	maxSearchResults = 12
	maxSearchBody    = 8 << 20
)

// DuckDuckGo HTML results page: result links and their snippets (compiled once).
var (
	reDDGLink    = regexp.MustCompile(`(?is)<a[^>]+class="result__a"[^>]+href="([^"]+)"[^>]*>(.*?)</a>`)
	reDDGSnippet = regexp.MustCompile(`(?is)<a[^>]+class="result__snippet[^"]*"[^>]*>(.*?)</a>|<[^>]+class="result__snippet[^"]*"[^>]*>(.*?)</(?:div|p)>`)
)

// runWebSearch – searches with the chosen provider: SearXNG (own server), Brave (API key in
// BRAVE_SEARCH_API_KEY) or DuckDuckGo (default, no key).
func runWebSearch(r *http.Request, provider, searxURL, query string) ([]WebSearchResult, error) {
	switch provider {
	case "searx", "searxng":
		return searchSearX(r, searxURL, query)
	case "brave":
		return searchBrave(r, query)
	default:
		return searchDuckDuckGo(r, query)
	}
}

// searchGet – GET with the request's context; the body is returned only for a successful status.
func searchGet(r *http.Request, u, name string, headers map[string]string) (io.ReadCloser, error) {
	req, _ := http.NewRequestWithContext(r.Context(), "GET", u, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 300 {
		resp.Body.Close()
		return nil, fmt.Errorf("%s zwróciło HTTP %d", name, resp.StatusCode)
	}
	return resp.Body, nil
}

func searchSearX(r *http.Request, searxURL, query string) ([]WebSearchResult, error) {
	if searxURL == "" {
		return nil, fmt.Errorf("Nie skonfigurowano adresu SearXNG")
	}
	u, err := url.Parse(searxURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("Nieprawidłowy adres SearXNG")
	}
	q := u.Query()
	q.Set("q", query)
	q.Set("format", "json")
	u.RawQuery = q.Encode()
	body, err := searchGet(r, u.String(), "SearXNG", nil)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	var data struct {
		Results []struct {
			Title   string `json:"title"`
			URL     string `json:"url"`
			Content string `json:"content"`
		} `json:"results"`
	}
	if err := json.NewDecoder(io.LimitReader(body, maxSearchBody)).Decode(&data); err != nil {
		return nil, err
	}
	out := []WebSearchResult{}
	for _, item := range data.Results {
		if len(out) >= maxSearchResults {
			break
		}
		out = append(out, WebSearchResult{Title: item.Title, URL: item.URL, Snippet: item.Content, Source: "searxng"})
	}
	return out, nil
}

func searchBrave(r *http.Request, query string) ([]WebSearchResult, error) {
	key := strings.TrimSpace(os.Getenv("BRAVE_SEARCH_API_KEY"))
	if key == "" {
		return nil, fmt.Errorf("Brave Search API wymaga zmiennej BRAVE_SEARCH_API_KEY")
	}
	u := "https://api.search.brave.com/res/v1/web/search?q=" + url.QueryEscape(query) + "&count=12"
	body, err := searchGet(r, u, "Brave Search", map[string]string{"Accept": "application/json", "X-Subscription-Token": key})
	if err != nil {
		return nil, err
	}
	defer body.Close()
	var data struct {
		Web struct {
			Results []struct {
				Title       string `json:"title"`
				URL         string `json:"url"`
				Description string `json:"description"`
			} `json:"results"`
		} `json:"web"`
	}
	if err := json.NewDecoder(io.LimitReader(body, maxSearchBody)).Decode(&data); err != nil {
		return nil, err
	}
	out := []WebSearchResult{}
	for _, item := range data.Web.Results {
		if len(out) >= maxSearchResults {
			break
		}
		out = append(out, WebSearchResult{Title: item.Title, URL: item.URL, Snippet: item.Description, Source: "brave"})
	}
	return out, nil
}

func searchDuckDuckGo(r *http.Request, query string) ([]WebSearchResult, error) {
	u := "https://html.duckduckgo.com/html/?q=" + url.QueryEscape(query)
	body, err := searchGet(r, u, "DuckDuckGo", map[string]string{"User-Agent": "I-am-THE-SWARM/1.0"})
	if err != nil {
		return nil, err
	}
	defer body.Close()
	page, err := io.ReadAll(io.LimitReader(body, maxSearchBody))
	if err != nil {
		return nil, err
	}
	return parseDuckDuckGo(string(page)), nil
}

// parseDuckDuckGo – results from the DuckDuckGo HTML page; redirect links (uddg=…) are unwrapped.
func parseDuckDuckGo(page string) []WebSearchResult {
	links := reDDGLink.FindAllStringSubmatch(page, -1)
	snippets := reDDGSnippet.FindAllStringSubmatch(page, -1)
	out := []WebSearchResult{}
	for i, link := range links {
		if len(out) >= maxSearchResults {
			break
		}
		rawURL := html.UnescapeString(link[1])
		if parsed, err := url.Parse(rawURL); err == nil {
			if uddg := parsed.Query().Get("uddg"); uddg != "" {
				rawURL = uddg
			}
		}
		snippet := ""
		if i < len(snippets) {
			if snippets[i][1] != "" {
				snippet = stripHTML(snippets[i][1])
			} else {
				snippet = stripHTML(snippets[i][2])
			}
		}
		out = append(out, WebSearchResult{Title: stripHTML(link[2]), URL: rawURL, Snippet: snippet, Source: "duckduckgo"})
	}
	return out
}
