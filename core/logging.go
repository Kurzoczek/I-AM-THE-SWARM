package main

// Precise application logging. Three levels, set in the panel (Config.LogLevel):
//   - "normal"  (default): changes, errors, important lifecycle events;
//   - "verbose": + each HTTP request that changes something, scheduler/consensus decisions;
//   - "debug"   ("log everything"): + every HTTP request (internal and state polls too), with
//     status, size, who and how long, + a stack trace on any panic in a handler.
// Secrets are ALWAYS masked (cluster key, session and API keys, Authorization, passwords, tokens):
// a log that leaks the key would be worse than no log. Chat and file CONTENTS are never written –
// only metadata (who, when, which model, how many tokens).

import (
	"regexp"
	"runtime/debug"
	"strings"
	"sync/atomic"
)

const (
	logNormal  = 0
	logVerbose = 1
	logDebug   = 2
)

var logLevel atomic.Int32 // logNormal..logDebug

func logLevelFromName(s string) int32 {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "verbose", "szczegółowy", "szczegolowy":
		return logVerbose
	case "debug", "wszystko", "pełny", "pelny":
		return logDebug
	default:
		return logNormal
	}
}

func logLevelName(v int32) string {
	switch v {
	case logVerbose:
		return "verbose"
	case logDebug:
		return "debug"
	default:
		return "normal"
	}
}

// setLogLevel – applies the level from the config; a bigger in-memory buffer when logging everything.
func setLogLevel(name string) {
	v := logLevelFromName(name)
	if logLevel.Swap(v) == v {
		return
	}
	ring.resize(map[int32]int{logNormal: 800, logVerbose: 2000, logDebug: 6000}[v])
	logf("Poziom dziennika: %s", logLevelName(v))
}

func logLevelAtLeast(v int32) bool { return logLevel.Load() >= v }

// logAt – writes the line only when the current level is high enough. Secrets are masked here, so
// callers may pass a device/user name or a path, but a leaked token in the text is still removed.
func logAt(level int32, format string, a ...any) {
	if logLevel.Load() < level {
		return
	}
	logf("%s", redactSecrets(trFormat(logLang, format, a...)))
}

func logDbg(format string, a ...any) { logAt(logDebug, format, a...) }
func logVrb(format string, a ...any) { logAt(logVerbose, format, a...) }

// --- secret masking ---

var (
	reClusterKey = regexp.MustCompile(`swarm-[A-Za-z0-9_-]{6,}`)
	reSessKey    = regexp.MustCompile(`sess-[A-Za-z0-9_-]{6,}`)
	reBearer     = regexp.MustCompile(`(?i)(bearer\s+)[A-Za-z0-9._\-]{8,}`)
	reKeyQuery   = regexp.MustCompile(`(?i)([?&](?:key|token|password|pass|secret|code)=)[^&\s"]+`)
	reJSONSecret = regexp.MustCompile(`(?i)("(?:password|pass|token|key|secret|clusterKey)"\s*:\s*")[^"]+(")`)
)

// redactSecrets – masks anything that looks like a credential. Deliberately broad: a false mask in
// a log costs nothing, a leaked key costs everything.
func redactSecrets(s string) string {
	s = reClusterKey.ReplaceAllString(s, "swarm-***")
	s = reSessKey.ReplaceAllString(s, "sess-***")
	s = reBearer.ReplaceAllString(s, "${1}***")
	s = reKeyQuery.ReplaceAllString(s, "${1}***")
	s = reJSONSecret.ReplaceAllString(s, "${1}***${2}")
	return s
}

// redactPath – a URL path with its query string masked, for request logs.
func redactPath(p, rawQuery string) string {
	if rawQuery == "" {
		return p
	}
	return redactSecrets(p + "?" + rawQuery)
}

// recoverPanic – logs a handler panic with its stack (always, regardless of level) so a crash in
// the field leaves a trace. Returns true if it recovered one.
func recoverPanic(where string) {
	if e := recover(); e != nil {
		logf("PANIKA w %s: %v\n%s", where, e, redactSecrets(string(debug.Stack())))
	}
}

// ring buffer resize support
func (l *logRing) resize(max int) {
	l.mu.Lock()
	l.max = max
	if l.max > 0 && len(l.lines) > l.max {
		l.lines = l.lines[len(l.lines)-l.max:]
	}
	l.mu.Unlock()
}
