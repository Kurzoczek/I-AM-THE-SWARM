package main

// Languages. The application source texts are Polish; translations live in web/i18n/<lang>.json
// as "Polish text or pattern" → "translation". A pattern has {0}, {1}… in place of variable parts
// (names, numbers, nested messages), e.g. "Zadanie „{0}” zakończone na {1}".
// The same catalogue serves the web panel (i18n.js translates the rendered page) and the core
// (logs, status line for the Android/Windows apps, desktop notifications).

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// supportedLangs – language code → native name (order = order in the language menu).
var supportedLangs = []struct{ Code, Name string }{
	{"pl", "Polski"}, {"en", "English"}, {"zh", "中文"}, {"hi", "हिन्दी"},
	{"es", "Español"}, {"fr", "Français"}, {"uk", "Українська"},
}

func langSupported(code string) bool {
	for _, l := range supportedLangs {
		if l.Code == code {
			return true
		}
	}
	return false
}

// normLang – "pl_PL.UTF-8", "zh-Hans-CN", "uk-UA" → "pl", "zh", "uk"; "" when not supported.
func normLang(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if i := strings.IndexAny(s, "_-.@:"); i >= 0 {
		s = s[:i]
	}
	if s == "ua" {
		s = "uk"
	}
	if langSupported(s) {
		return s
	}
	return ""
}

// systemLang – language of the operating system the application runs on.
// SWARM_LANG is set by the Android and Windows apps (they know the system language best).
func systemLang() string {
	for _, v := range []string{"SWARM_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
		if l := normLang(os.Getenv(v)); l != "" {
			return l
		}
	}
	if v := os.Getenv("LANGUAGE"); v != "" { // "uk:en" – the first supported one
		for _, p := range strings.Split(v, ":") {
			if l := normLang(p); l != "" {
				return l
			}
		}
	}
	if l := normLang(osLocale()); l != "" {
		return l
	}
	if runtime.GOOS == "darwin" {
		if out, err := exec.Command("defaults", "read", "-g", "AppleLocale").Output(); err == nil {
			if l := normLang(string(out)); l != "" {
				return l
			}
		}
	}
	return "en" // unsupported system language – English is the most widely understood
}

// deviceLang – language of this device: chosen in the device settings, otherwise the system one.
func (a *App) deviceLang() string {
	if l := normLang(a.cfg.Snapshot().Lang); l != "" {
		return l
	}
	return systemLang()
}

// ---------- catalogue and translation ----------

type trPattern struct {
	re    *regexp.Regexp
	lit   string // longest literal fragment – quick pre-check before the regexp
	out   string // translation with {n}
	order []int  // {n} in the order they appear in the source pattern
}

type trCatalog struct {
	exact    map[string]string
	patterns []trPattern
	cache    sync.Map
}

var (
	trMu   sync.Mutex
	trCats = map[string]*trCatalog{}
	reHole = regexp.MustCompile(`\{(\d+)\}`)
)

func loadCatalog(lang string) *trCatalog {
	trMu.Lock()
	defer trMu.Unlock()
	if c := trCats[lang]; c != nil {
		return c
	}
	c := &trCatalog{exact: map[string]string{}}
	trCats[lang] = c
	b, err := webFS.ReadFile("web/i18n/" + lang + ".json")
	if err != nil {
		return c
	}
	var m map[string]string
	if json.Unmarshal(b, &m) != nil {
		return c
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return len(keys[i]) > len(keys[j]) }) // longer (more specific) first
	for _, k := range keys {
		v := m[k]
		if v == "" {
			continue
		}
		if !reHole.MatchString(k) {
			c.exact[k] = v
			continue
		}
		p := trPattern{out: v}
		parts := reHole.Split(k, -1)
		holes := reHole.FindAllStringSubmatch(k, -1)
		expr := "^"
		for i, part := range parts {
			expr += regexp.QuoteMeta(part)
			if len(part) > len(p.lit) {
				p.lit = part
			}
			if i < len(holes) {
				n, _ := strconv.Atoi(holes[i][1])
				p.order = append(p.order, n)
				expr += "(.*?)"
			}
		}
		re, err := regexp.Compile(expr + "$")
		if err != nil {
			continue
		}
		p.re = re
		c.patterns = append(c.patterns, p)
	}
	return c
}

// trText – translation of a finished text (exact entry or pattern; variable parts are translated too).
func trText(lang, s string) string { return trDepth(lang, s, 0) }

func trDepth(lang, s string, depth int) string {
	if lang == "" || lang == "pl" || strings.TrimSpace(s) == "" || depth > 3 {
		return s
	}
	c := loadCatalog(lang)
	if v, ok := c.cache.Load(s); ok {
		return v.(string)
	}
	core := strings.TrimSpace(s)
	lead, trail := s[:strings.Index(s, core)], s[strings.Index(s, core)+len(core):]
	res := s
	if v, ok := c.exact[core]; ok {
		res = lead + v + trail
	} else {
		for _, p := range c.patterns {
			if p.lit != "" && !strings.Contains(core, p.lit) {
				continue
			}
			m := p.re.FindStringSubmatch(core)
			if m == nil {
				continue
			}
			vals := map[int]string{}
			for i, n := range p.order {
				vals[n] = trDepth(lang, m[i+1], depth+1)
			}
			out := reHole.ReplaceAllStringFunc(p.out, func(h string) string {
				n, _ := strconv.Atoi(h[1 : len(h)-1])
				return vals[n]
			})
			res = lead + out + trail
			break
		}
	}
	if len(s) < 2000 {
		c.cache.Store(s, res)
	}
	return res
}

var reVerb = regexp.MustCompile(`%[-+# 0]*[0-9]*(\.[0-9]+)?[vsdqfgxXtTc%]`)

// trFormat – Sprintf with a translated format: "Zadanie %s – start (%s)" is looked up as
// "Zadanie {0} – start ({1})", and the translation may reorder the parts (%[2]s…).
func trFormat(lang, format string, args ...any) string {
	if lang == "" || lang == "pl" {
		return fmt.Sprintf(format, args...)
	}
	var verbs []string
	n := 0
	key := reVerb.ReplaceAllStringFunc(format, func(v string) string {
		if v == "%%" {
			return "%"
		}
		verbs = append(verbs, v)
		n++
		return "{" + strconv.Itoa(n-1) + "}"
	})
	c := loadCatalog(lang)
	tr, ok := c.exact[strings.TrimSpace(key)]
	if !ok || len(verbs) == 0 {
		return trText(lang, fmt.Sprintf(format, args...))
	}
	lead := key[:strings.Index(key, strings.TrimSpace(key))]
	trail := key[strings.Index(key, strings.TrimSpace(key))+len(strings.TrimSpace(key)):]
	nf := strings.ReplaceAll(lead+tr+trail, "%", "%%")
	nf = reHole.ReplaceAllStringFunc(nf, func(h string) string {
		i, _ := strconv.Atoi(h[1 : len(h)-1])
		if i >= len(verbs) {
			return h
		}
		v := verbs[i]
		return "%[" + strconv.Itoa(i+1) + "]" + v[1:]
	})
	// variable parts that are themselves Polish messages (wrapped errors) are translated too
	targs := make([]any, len(args))
	for i, a := range args {
		switch x := a.(type) {
		case string:
			targs[i] = trText(lang, x)
		case error:
			targs[i] = trText(lang, x.Error())
		default:
			targs[i] = a
		}
	}
	return fmt.Sprintf(nf, targs...)
}

// logLang – language of the log file and of the texts the core shows by itself (set at start).
var logLang = "pl"

// L – a text shown by the core itself (dialogs, notifications) in the device language.
func L(s string) string { return trText(logLang, s) }
