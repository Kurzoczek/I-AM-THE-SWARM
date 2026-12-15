package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

const scalePayload = 64 * 1024
const scaleHashRounds = 16

type scaleReady struct {
	ID       int
	PID      int
	Endpoint string
}

// The child publishes its readiness over an anonymous stdout/stderr pipe.
// This writer is called by os/exec's single output-copy goroutine. It preserves
// the diagnostic log and reconstructs complete lines even across short writes.
// The parent reads raceDetected only after cmd.Wait has finished copying.
type scaleReadyOutput struct {
	log          io.Writer
	pending      []byte
	ready        chan []byte
	raceDetected bool
	published    bool
}

func (o *scaleReadyOutput) Write(p []byte) (int, error) {
	n, err := o.log.Write(p)
	if err != nil {
		return n, err
	}
	if n != len(p) {
		return n, io.ErrShortWrite
	}
	o.pending = append(o.pending, p...)
	// Scan the full pending line (including partial writes), so a race
	// marker in a process killed mid-line is still visible to the parent.
	if bytes.Contains(o.pending, []byte("WARNING: DATA RACE")) {
		o.raceDetected = true
	}
	for {
		i := bytes.IndexByte(o.pending, '\n')
		if i < 0 {
			break
		}
		line := bytes.TrimSuffix(o.pending[:i], []byte("\r"))
		if bytes.HasPrefix(line, []byte("SCALE_READY ")) {
			if o.published {
				return n, fmt.Errorf("duplicate worker readiness marker")
			}
			o.published = true
			// Copy before reusing the backing buffer. A buffered channel means
			// startup or shutdown never blocks the output-copy goroutine.
			o.ready <- bytes.Clone(line[len("SCALE_READY "):])
		}
		o.pending = o.pending[i+1:]
	}
	if len(o.pending) > 1024*1024 {
		return n, fmt.Errorf("worker output line exceeds 1 MiB")
	}
	if len(o.pending) == 0 {
		o.pending = nil
	}
	return n, nil
}

// Exercise fragmented pipe output, CRLF, and split race diagnostics without
// relying on a subprocess or filesystem timing.
func TestSwarmScaleReadyOutput(t *testing.T) {
	var log bytes.Buffer
	o := &scaleReadyOutput{log: &log, ready: make(chan []byte, 1)}
	chunks := []string{"ordinary log\nSCALE_RE", "ADY {\"ID\":7,", "\"PID\":123,\"Endpoint\":\"127.0.0.1:50052\"}\r", "\nWARNING: DA", "TA RACE"}
	for _, chunk := range chunks {
		if n, err := o.Write([]byte(chunk)); err != nil || n != len(chunk) {
			t.Fatalf("output write: n=%d err=%v", n, err)
		}
	}
	select {
	case raw := <-o.ready:
		var r scaleReady
		if err := json.Unmarshal(raw, &r); err != nil || r.ID != 7 || r.PID != 123 || r.Endpoint != "127.0.0.1:50052" {
			t.Fatalf("bad readiness: %+v, %v", r, err)
		}
	default:
		t.Fatal("readiness not published")
	}
	if !o.raceDetected || log.String() != strings.Join(chunks, "") {
		t.Fatal("diagnostic output lost")
	}
	if _, err := o.Write([]byte("\nSCALE_READY {}\n")); err == nil {
		t.Fatal("duplicate readiness accepted")
	}
}

type scaleWorker struct {
	ready   scaleReady
	cmd     *exec.Cmd
	input   io.WriteCloser
	done    chan struct{}
	waitErr error
	logPath string
	output  *scaleReadyOutput
	conn    net.Conn
	stopped bool
}

// A fresh random challenge per transaction; each worker actually hashes the bytes.
// This is an RPC transport test backend, not llama.cpp or a model inference engine.
func scaleDigest(id, pid int, payload []byte) [32]byte {
	var header [16]byte
	binary.BigEndian.PutUint64(header[:8], uint64(id))
	binary.BigEndian.PutUint64(header[8:], uint64(pid))
	h := sha256.New()
	h.Write(header[:])
	h.Write(payload)
	var out [32]byte
	copy(out[:], h.Sum(nil))
	for i := 1; i < scaleHashRounds; i++ {
		h.Reset()
		h.Write(out[:])
		h.Write(payload)
		copy(out[:], h.Sum(nil))
	}
	return out
}

func scaleBackend(c net.Conn, id int) {
	defer c.Close()
	payload := make([]byte, scalePayload)
	for {
		// Bound each operation; the parent keeps the pipe open only during this test.
		if err := c.SetDeadline(time.Now().Add(60 * time.Second)); err != nil {
			return
		}
		if _, err := io.ReadFull(c, payload); err != nil {
			return
		}
		digest := scaleDigest(id, os.Getpid(), payload)
		if _, err := io.Copy(c, bytes.NewReader(digest[:])); err != nil {
			return
		}
	}
}

// A separate OS process for each helper, using the project's real TLS server.
// A private random test key is passed through the environment, never printed.
func TestSwarmScaleWorker(t *testing.T) {
	if os.Getenv("SWARM_SCALE_CHILD") != "1" {
		t.Skip("subprocess helper only")
	}
	id, err := strconv.Atoi(os.Getenv("SWARM_SCALE_ID"))
	if err != nil || id < 1 {
		t.Fatal("invalid worker ID")
	}
	key := os.Getenv("SWARM_SCALE_KEY")
	if len(key) != 64 {
		t.Fatal("invalid worker environment")
	}
	setClusterKeyForTLS(key)
	var backend net.Listener
	for i := 0; i < 128; i++ {
		ln, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		port := ln.Addr().(*net.TCPAddr).Port
		if port >= 65535 {
			ln.Close()
			continue
		}
		err = ensureRPCTunnelServer(true, port)
		if err == nil {
			backend = ln
			break
		}
		ln.Close()
		if !errors.Is(err, syscall.EADDRINUSE) && !errors.Is(err, syscall.Errno(10048)) {
			t.Fatal(err)
		}
	}
	if backend == nil {
		t.Fatal("cannot reserve backend/TLS port pair")
	}
	var handlers sync.WaitGroup
	acceptDone := make(chan struct{})
	go func() {
		defer close(acceptDone)
		for {
			c, err := backend.Accept()
			if err != nil {
				return
			}
			handlers.Add(1)
			go func() { defer handlers.Done(); scaleBackend(c, id) }()
		}
	}()
	t.Cleanup(func() {
		_ = ensureRPCTunnelServer(false, 0)
		_ = backend.Close()
		<-acceptDone
		handlers.Wait()
	})
	data, err := json.Marshal(scaleReady{id, os.Getpid(), backend.Addr().String()})
	if err != nil {
		t.Fatal(err)
	}
	// stdout is an anonymous pipe inherited from the parent, not a file
	// shared between processes. Do not use t.Log here (it can be buffered).
	if _, err := fmt.Printf("SCALE_READY %s\n", data); err != nil {
		t.Fatal(err)
	}
	// Parent owns the pipe. Closing it (even on parent exit) terminates the child.
	if _, err := io.Copy(io.Discard, os.Stdin); err != nil {
		t.Fatal(err)
	}
}

func scaleStart(t *testing.T, dir, key string, id, generation int) *scaleWorker {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// Optional lighter helper, built from the same project and test sources.
	// The coordinator is still race-instrumented; this child is not.
	if workerExe := os.Getenv("SWARM_SCALE_WORKER_EXE"); workerExe != "" {
		if !filepath.IsAbs(workerExe) {
			t.Fatal("worker executable must be an absolute path")
		}
		info, err := os.Stat(workerExe)
		if err != nil || !info.Mode().IsRegular() {
			t.Fatalf("invalid worker executable: %v", err)
		}
		exe = workerExe
	}
	base := filepath.Join(dir, fmt.Sprintf("worker-%03d-%d", id, generation))
	logFile, err := os.Create(base + ".log")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestSwarmScaleWorker$", "-test.timeout=15m", "-test.v")
	cmd.Env = append(os.Environ(), "SWARM_SCALE_CHILD=1", "SWARM_SCALE_ID="+strconv.Itoa(id), "SWARM_SCALE_KEY="+key, "GOMAXPROCS=1", "GORACE=atexit_sleep_ms=0")
	output := &scaleReadyOutput{log: logFile, ready: make(chan []byte, 1)}
	// Same comparable pointer on both streams: os/exec uses one copy
	// goroutine, and cmd.Wait waits for that goroutine to finish.
	cmd.Stdout, cmd.Stderr = output, output
	input, err := cmd.StdinPipe()
	if err != nil {
		logFile.Close()
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		input.Close()
		logFile.Close()
		t.Fatal(err)
	}
	w := &scaleWorker{cmd: cmd, input: input, done: make(chan struct{}), logPath: base + ".log", output: output}
	go func() { w.waitErr = errors.Join(cmd.Wait(), logFile.Close()); close(w.done) }()
	t.Cleanup(func() { scaleStop(t, w, false) })
	timer := time.NewTimer(30 * time.Second)
	defer timer.Stop()
	select {
	case <-w.done:
		t.Fatalf("worker %d exited during startup: %v; log=%s", id, w.waitErr, w.logPath)
	case <-timer.C:
		t.Fatalf("worker %d startup timeout; log=%s", id, w.logPath)
	case data := <-output.ready:
		if err := json.Unmarshal(data, &w.ready); err != nil {
			t.Fatalf("worker %d invalid readiness: %v; log=%s", id, err, w.logPath)
		}
		if w.ready.ID != id || w.ready.PID != cmd.Process.Pid {
			t.Fatalf("worker identity mismatch: %+v", w.ready)
		}
		host, portString, err := net.SplitHostPort(w.ready.Endpoint)
		port, portErr := strconv.Atoi(portString)
		if err != nil || host != "127.0.0.1" || portErr != nil || port < 1 || port >= 65535 {
			t.Fatalf("unexpected endpoint: %q", w.ready.Endpoint)
		}
		return w
	}
	return nil // t.Fatalf terminates the current test goroutine
}

func scaleStop(t *testing.T, w *scaleWorker, kill bool) {
	t.Helper()
	if w.stopped {
		return
	}
	w.stopped = true
	// For crash testing leave the established connection open until the caller probes it.
	if !kill && w.conn != nil {
		_ = w.conn.Close()
	}
	if kill {
		if err := w.cmd.Process.Kill(); err != nil {
			t.Errorf("kill worker %d: %v", w.ready.ID, err)
		}
	}
	_ = w.input.Close()
	select {
	case <-w.done:
	case <-time.After(12 * time.Second):
		_ = w.cmd.Process.Kill()
		<-w.done
		t.Errorf("worker %d needed forced cleanup; log=%s", w.ready.ID, w.logPath)
	}
	if !kill && w.waitErr != nil {
		t.Errorf("worker %d exit: %v; log=%s", w.ready.ID, w.waitErr, w.logPath)
	}
	// cmd.Wait and the close of done synchronize this read with the output
	// writer. No need to reopen a log that Windows may temporarily lock.
	if w.output.raceDetected {
		t.Errorf("WARNING: DATA RACE in worker: %s", w.logPath)
	}
	if !kill && w.ready.Endpoint != "" {
		tunnels.close(w.ready.Endpoint)
	}
}

func scaleConnect(t *testing.T, workers []*scaleWorker) {
	t.Helper()
	var remote []string
	seen := map[string]bool{}
	for _, w := range workers {
		if seen[w.ready.Endpoint] {
			t.Fatalf("duplicate worker endpoint: %s", w.ready.Endpoint)
		}
		seen[w.ready.Endpoint] = true
		remote = append(remote, w.ready.Endpoint)
	}
	local, err := mapRPC(remote)
	if err != nil || len(local) != len(workers) {
		t.Fatalf("mapRPC: %v, endpoints=%d", err, len(local))
	}
	seen = map[string]bool{}
	for i, w := range workers {
		if seen[local[i]] || local[i] == remote[i] {
			t.Fatalf("duplicate or plaintext endpoint: %s", local[i])
		}
		seen[local[i]] = true
		c, err := net.DialTimeout("tcp", local[i], 5*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		w.conn = c
		// Register immediately, including when a later connection fails.
		t.Cleanup(func() { c.Close(); tunnels.close(w.ready.Endpoint) })
	}
}

// Reference implementation deliberately uses one-shot hashing instead of the
// worker's streaming hash routine, so a shared implementation mistake cannot
// trivially make both sides agree.
func scaleReferenceDigest(id, pid int, payload []byte) [32]byte {
	data := make([]byte, 16+len(payload))
	binary.BigEndian.PutUint64(data[:8], uint64(id))
	binary.BigEndian.PutUint64(data[8:16], uint64(pid))
	copy(data[16:], payload)
	result := sha256.Sum256(data)
	input := make([]byte, 32+len(payload))
	copy(input[32:], payload)
	for i := 1; i < scaleHashRounds; i++ {
		copy(input[:32], result[:])
		result = sha256.Sum256(input)
	}
	return result
}

func scaleTransaction(w *scaleWorker) error {
	payload := make([]byte, scalePayload)
	if _, err := rand.Read(payload); err != nil {
		return err
	}
	expected := scaleReferenceDigest(w.ready.ID, w.ready.PID, payload)
	if err := w.conn.SetDeadline(time.Now().Add(30 * time.Second)); err != nil {
		return err
	}
	if _, err := io.Copy(w.conn, bytes.NewReader(payload)); err != nil {
		return err
	}
	var got [32]byte
	if _, err := io.ReadFull(w.conn, got[:]); err != nil {
		return err
	}
	if got != expected {
		return fmt.Errorf("digest mismatch")
	}
	return nil
}

func scaleRound(t *testing.T, phase string, workers []*scaleWorker) {
	t.Helper()
	type result struct {
		id, pid int
		elapsed time.Duration
		err     error
	}
	start := make(chan struct{})
	out := make(chan result, len(workers))
	for _, w := range workers {
		go func(w *scaleWorker) {
			<-start
			now := time.Now()
			err := scaleTransaction(w)
			out <- result{w.ready.ID, w.ready.PID, time.Since(now), err}
		}(w)
	}
	began := time.Now()
	close(start)
	ok := 0
	for range workers {
		r := <-out
		if r.err != nil {
			t.Errorf("SCALE_RESULT phase=%s worker=%d pid=%d status=FAIL latency_ms=%.3f error=%v", phase, r.id, r.pid, float64(r.elapsed.Microseconds())/1000, r.err)
			continue
		}
		ok++
		t.Logf("SCALE_RESULT phase=%s worker=%d pid=%d status=PASS payload_bytes=%d response_bytes=32 latency_ms=%.3f", phase, r.id, r.pid, scalePayload, float64(r.elapsed.Microseconds())/1000)
	}
	t.Logf("SCALE_ROUND phase=%s verified=%d expected=%d payload_bytes=%d elapsed_ms=%.3f", phase, ok, len(workers), ok*scalePayload, float64(time.Since(began).Microseconds())/1000)
	if ok != len(workers) {
		t.FailNow()
	}
}

// Avoid exhausting the Windows host while starting 99 instrumented processes.
// This is an observed free-memory guard, not a proof of sufficient capacity.
func scaleMemoryGuard(t *testing.T, next int, force bool) {
	t.Helper()
	if runtime.GOOS != "windows" || (!force && next != 1 && next%5 != 0) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", "[Console]::WriteLine((Get-CimInstance Win32_OperatingSystem -ErrorAction Stop).FreePhysicalMemory)").Output()
	if err != nil {
		t.Fatalf("cannot verify host free RAM: %v", err)
	}
	freeKiB, err := strconv.ParseUint(strings.TrimSpace(string(out)), 10, 64)
	if err != nil {
		t.Fatalf("invalid host memory reading: %q", out)
	}
	t.Logf("SCALE_HOST_MEMORY next_worker=%d free_mib=%d", next, freeKiB/1024)
	if freeKiB < 768*1024 {
		t.Fatalf("host memory guard: %d MiB free, need at least 768 MiB; stopping scale test", freeKiB/1024)
	}
}

func scaleRPC(t *testing.T, total int) {
	oldKey, oldRPC := clusterKeyForTLS(), encRPC.Load()
	t.Cleanup(func() { setClusterKeyForTLS(oldKey); encRPC.Store(oldRPC) })
	var key [32]byte
	if _, err := rand.Read(key[:]); err != nil {
		t.Fatal(err)
	}
	secret := hex.EncodeToString(key[:])
	setClusterKeyForTLS(secret)
	encRPC.Store(true)
	// Artifacts outside the repo. No production config, state, or actual models are loaded.
	dir := os.Getenv("SWARM_SCALE_REPORT")
	if dir == "" {
		dir = t.TempDir()
	} else {
		dir = filepath.Join(dir, fmt.Sprintf("rpc-%d", total))
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	started := time.Now()
	mode := "same-test-binary"
	if os.Getenv("SWARM_SCALE_WORKER_EXE") != "" {
		mode = "separate-worker-binary"
	}
	t.Logf("SCALE_WORKER_MODE mode=%s", mode)
	workers := make([]*scaleWorker, 0, total-1)
	for id := 1; id < total; id++ {
		scaleMemoryGuard(t, id, false)
		workers = append(workers, scaleStart(t, dir, secret, id, 1))
		if id%10 == 0 {
			t.Logf("started %d/%d helper processes", id, total-1)
		}
	}
	scaleMemoryGuard(t, total, true)
	t.Logf("SCALE_START total_nodes=%d helper_processes=%d startup_ms=%.3f", total, len(workers), float64(time.Since(started).Microseconds())/1000)
	scaleConnect(t, workers)
	scaleRound(t, "initial", workers)
	scaleRound(t, "steady", workers)
	// All authenticated TCP sessions remain open across rounds. Crash a real subprocess.
	victim := workers[len(workers)-1]
	scaleStop(t, victim, true)
	if err := victim.conn.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		t.Fatal(err)
	}
	payload := make([]byte, scalePayload)
	if _, err := rand.Read(payload); err != nil {
		t.Fatal(err)
	}
	_, err := io.Copy(victim.conn, bytes.NewReader(payload))
	if err == nil {
		var response [32]byte
		_, err = io.ReadFull(victim.conn, response[:])
	}
	if err == nil {
		t.Fatal("killed worker still returned a full response")
	}
	t.Logf("SCALE_FAILURE worker=%d pid=%d detected_error=%v", victim.ready.ID, victim.ready.PID, err)
	victim.conn.Close()
	tunnels.close(victim.ready.Endpoint)
	survivors := workers[:len(workers)-1]
	scaleRound(t, "after_crash", survivors)
	scaleMemoryGuard(t, victim.ready.ID, true)
	replacement := scaleStart(t, dir, secret, victim.ready.ID, 2)
	scaleConnect(t, []*scaleWorker{replacement})
	workers[len(workers)-1] = replacement
	scaleRound(t, "after_rejoin", workers)
	// Validate graceful process shutdown, and make sure no endpoint entries remain.
	for _, w := range workers {
		scaleStop(t, w, false)
	}
	tunnels.mu.Lock()
	for _, w := range workers {
		if tunnels.listeners[w.ready.Endpoint] != nil || tunnels.local[w.ready.Endpoint] != "" {
			t.Errorf("tunnel not released: %s", w.ready.Endpoint)
		}
	}
	tunnels.mu.Unlock()
	t.Logf("SCALE_COMPLETE total_nodes=%d helper_processes=%d elapsed_ms=%.3f", total, total-1, float64(time.Since(started).Microseconds())/1000)
}

func TestSwarmScaleRPC10(t *testing.T)  { scaleRPC(t, 10) }
func TestSwarmScaleRPC100(t *testing.T) { scaleRPC(t, 100) }
