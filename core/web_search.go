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

func runWebSearch(r *http.Request, provider, searxURL, query string) ([]WebSearchResult, error) {
	switch provider {
	case "searx", "searxng":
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
		req, _ := http.NewRequestWithContext(r.Context(), "GET", u.String(), nil)
		resp, err := httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 300 {
			return nil, fmt.Errorf("SearXNG zwróciło HTTP %d", resp.StatusCode)
		}
		var data struct {
			Results []struct {
				Title   string `json:"title"`
				URL     string `json:"url"`
				Content string `json:"content"`
			} `json:"results"`
		}
		if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&data); err != nil {
			return nil, err
		}
		out := []WebSearchResult{}
		for _, item := range data.Results {
			if len(out) >= 12 {
				break
			}
			out = append(out, WebSearchResult{Title: item.Title, URL: item.URL, Snippet: item.Content, Source: "searxng"})
		}
		return out, nil
	case "brave":
		key := strings.TrimSpace(os.Getenv("BRAVE_SEARCH_API_KEY"))
		if key == "" {
			return nil, fmt.Errorf("Brave Search API wymaga zmiennej BRAVE_SEARCH_API_KEY")
		}
		u := "https://api.search.brave.com/res/v1/web/search?q=" + url.QueryEscape(query) + "&count=12"
		req, _ := http.NewRequestWithContext(r.Context(), "GET", u, nil)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("X-Subscription-Token", key)
		resp, err := httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 300 {
			return nil, fmt.Errorf("Brave Search zwróciło HTTP %d", resp.StatusCode)
		}
		var data struct {
			Web struct {
				Results []struct {
					Title       string `json:"title"`
					URL         string `json:"url"`
					Description string `json:"description"`
				} `json:"results"`
			} `json:"web"`
		}
		if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&data); err != nil {
			return nil, err
		}
		out := []WebSearchResult{}
		for _, item := range data.Web.Results {
			if len(out) >= 12 {
				break
			}
			out = append(out, WebSearchResult{Title: item.Title, URL: item.URL, Snippet: item.Description, Source: "brave"})
		}
		return out, nil
	default:
		u := "https://html.duckduckgo.com/html/?q=" + url.QueryEscape(query)
		req, _ := http.NewRequestWithContext(r.Context(), "GET", u, nil)
		req.Header.Set("User-Agent", "I-am-THE-SWARM/1.0")
		resp, err := httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 300 {
			return nil, fmt.Errorf("DuckDuckGo zwróciło HTTP %d", resp.StatusCode)
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		if err != nil {
			return nil, err
		}
		page := string(body)
		links := regexp.MustCompile(`(?is)<a[^>]+class="result__a"[^>]+href="([^"]+)"[^>]*>(.*?)</a>`).FindAllStringSubmatch(page, -1)
		snippets := regexp.MustCompile(`(?is)<a[^>]+class="result__snippet[^"]*"[^>]*>(.*?)</a>|<[^>]+class="result__snippet[^"]*"[^>]*>(.*?)</(?:div|p)>`).FindAllStringSubmatch(page, -1)
		out := []WebSearchResult{}
		for i, link := range links {
			if len(out) >= 12 {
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
		return out, nil
	}
}
