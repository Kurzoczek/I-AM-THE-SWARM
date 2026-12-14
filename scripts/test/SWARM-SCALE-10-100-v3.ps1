# SWARM-SCALE v3 (separate lightweight worker executable for 100 nodes): temporary tests of the local I-AM-THE-SWARM repository.
# Windows PowerShell 5.1 / PowerShell 7. No changes to production files or Git index.
[CmdletBinding()]
param(
    [ValidateSet(10,100)][int[]]$Nodes = @(10,100),
    [switch]$FullRace100,
    [string]$Core = (Get-Location).Path,
    [string]$MsysBin = 'C:\msys64\ucrt64\bin'
)
$ErrorActionPreference = 'Stop'
$utf8 = New-Object System.Text.UTF8Encoding($false)
$report = Join-Path $env:TEMP ('SWARM-SCALE-' + (Get-Date -Format 'yyyyMMdd-HHmmss') + '-' + [guid]::NewGuid().ToString('N').Substring(0,8))
$null = New-Item -ItemType Directory -Path $report
$srcDir = Join-Path $report 'complete-files'
$null = New-Item -ItemType Directory -Path $srcDir
$log = Join-Path $report 'diagnostics.log'
$created = @{}
$results = New-Object 'System.Collections.Generic.List[object]'
$measurements = New-Object 'System.Collections.Generic.List[object]'
$envNames = @('Path','CGO_ENABLED','CC','CXX','GOTOOLCHAIN','GOPROXY','GONOPROXY','SWARM_SCALE_REPORT','SWARM_SCALE_CHILD','SWARM_SCALE_KEY','SWARM_SCALE_ID','SWARM_SCALE_READY','SWARM_SCALE_WORKER_EXE','UPDATE_GOLDEN')
$oldEnv = @{}
foreach ($name in $envNames) { $oldEnv[$name] = [Environment]::GetEnvironmentVariable($name,'Process') }
$entered = $false
$accepted = $false
function Note([string]$message) {
    $line = '['+(Get-Date -Format HH:mm:ss)+'] '+$message
    Write-Host $line
    [IO.File]::AppendAllText($log,$line+[Environment]::NewLine,$utf8)
}
function Native([string]$command,[string[]]$arguments) {
    Note ($command+' '+($arguments -join ' '))
    $ErrorActionPreference = 'Continue'
    $PSNativeCommandUseErrorActionPreference = $false
    & $command @arguments 2>&1 | ForEach-Object {
        $line = [string]$_
        Write-Host $line
        [IO.File]::AppendAllText($log,$line+[Environment]::NewLine,$utf8)
    }
    $code = $LASTEXITCODE
    if ($code -ne 0) { throw "$command failed: exit $code" }
}
function ScaleTest([string]$name,[int]$count) {
    $isRPC = $name -like '*RPC*'
    $workerRace = if ($isRPC) { [string]::IsNullOrEmpty($env:SWARM_SCALE_WORKER_EXE) } else { $null }
    $workerMode = if (-not $isRPC) { 'not-applicable' } elseif ($workerRace) { 'race-instrumented' } else { 'non-race-worker' }
    Note "INSTRUMENTATION coordinator_race=true workers=$workerMode"
    $path = Join-Path $report ($name+'.jsonl')
    Note "START $name : $count total logical nodes"
    $ErrorActionPreference = 'Continue'
    $PSNativeCommandUseErrorActionPreference = $false
    $seen = @{}
    $failed = @{}
    $skipped = @{}
    $race = $false
    $hostMemoryBlocked = $false
    $parseError = $false
    $args = @('test','-race','-json','-count=1','-timeout=15m','-run',('^'+$name+'$'),'.')
    & go @args 2>&1 | ForEach-Object {
        $line = [string]$_
        [IO.File]::AppendAllText($path,$line+[Environment]::NewLine,$utf8)
        try { $event = ConvertFrom-Json -InputObject $line -ErrorAction Stop }
        catch { $event = $null }
        if ($null -eq $event) {
            # Native stderr can contain build errors. Never treat an unparseable line as PASS.
            Write-Host $line
            $parseError = $true
        } else {
            if ($event.Action -eq 'pass' -and $event.Test) { $seen[$event.Test] = $true }
            if ($event.Action -eq 'fail') { $failed[[string]$event.Test] = $true }
            if ($event.Action -eq 'skip' -and $event.Test) { $skipped[$event.Test] = $true }
            if ($event.Output) {
                $out = [string]$event.Output
                Write-Host ($out.TrimEnd("`r","`n"))
                if ($out -match 'WARNING: DATA RACE') { $race = $true }
                if ($out -match 'host memory guard:') { $hostMemoryBlocked = $true }
                if ($out -match 'SCALE_RESULT phase=(\S+) worker=(\d+) pid=(\d+) status=PASS payload_bytes=(\d+) response_bytes=(\d+) latency_ms=([0-9.]+)') {
                    $measurements.Add([pscustomobject]@{Nodes=$count;WorkerRaceInstrumented=$workerRace;Phase=$Matches[1];Worker=[int]$Matches[2];PID=[int]$Matches[3];PayloadBytes=[int]$Matches[4];ResponseBytes=[int]$Matches[5];LatencyMs=[double]::Parse($Matches[6],[Globalization.CultureInfo]::InvariantCulture)})
                }
            }
        }
    }
    $code = $LASTEXITCODE
    $passed = ($code -eq 0 -and $seen.ContainsKey($name) -and $failed.Count -eq 0 -and $skipped.Count -eq 0 -and -not $race -and -not $parseError)
    # Count actual verified challenge responses from all four phases, not just PASS text.
    $verified = 0
    if ($name -like '*RPC*') {
        $rows = @($measurements | Where-Object {$_.Nodes -eq $count})
        $verified = $rows.Count
        foreach ($phase in @('initial','steady','after_crash','after_rejoin')) {
            $wanted = $count-1
            if ($phase -eq 'after_crash') { $wanted-- }
            $phaseRows = @($rows | Where-Object {$_.Phase -eq $phase})
            $unique = @($phaseRows | Select-Object -ExpandProperty Worker -Unique)
            if ($phaseRows.Count -ne $wanted -or $unique.Count -ne $wanted) { $passed = $false }
        }
    } else {
        foreach ($suffix in @('RAMPlan','QueueRecovery')) { if (-not $seen.ContainsKey($name+'/'+$suffix)) { $passed = $false } }
    }
    $status = if ($passed) {'PASS'} elseif ($hostMemoryBlocked -and -not $race) {'BLOCKED_HOST_MEMORY'} else {'FAIL'}
    $results.Add([pscustomobject]@{Nodes=$count;Test=$name;Status=$status;ExitCode=$code;VerifiedResponses=$verified;RaceDetected=$race;CoordinatorRaceInstrumented=$true;WorkerRaceInstrumented=$workerRace;WorkerMode=$workerMode;HostMemoryGuardTriggered=$hostMemoryBlocked;RawLog=$path})
    Note "END $name : $status (exit=$code, verified_rpc_responses=$verified)"
    return $passed
}

# Full source files are embedded below. They can also be inspected separately.
$sources = @{}
$sources['swarm_scale_rpc_test.go'] = @'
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
'@
$sources['swarm_scale_scheduler_test.go'] = @'
package main

import (
	"fmt"
	"math"
	"testing"
	"time"
)

// Synthetic inventory only. All decisions are made by the real production
// scheduler and model planner. No 16 GiB model or synthetic benchmark is allocated.
func scaleInventory(n int) (*State, map[string]*Report, map[string]bool) {
	st := newState("Scale test")
	reports := make(map[string]*Report, n)
	alive := make(map[string]bool, n)
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("scale-%03d", i)
		st.Nodes[id] = &NodeInfo{ID: id, Name: id}
		r := &Report{ID: id, Name: id, Accepting: true, Slots: 1, RAMBudget: 4 << 30, RPCMemMB: 4096,
			RPC:   fmt.Sprintf("127.0.0.1:%d", 20000+i*2),
			Bench: &BenchResult{Score: 20 + float64(i%10), MemGBs: 6 + float64(i%5), GFLOPS: 10 + float64(i%10)},
			Tools: []ToolInfo{{Name: "scale-cpu", MinRAMMB: 128, Purpose: "other"}}, ReceivedAt: time.Now(), LeaseAware: true}
		r.Metrics.CPUPercent = -1
		r.Metrics.Battery = -1
		r.Metrics.RAMAvail = 4 << 30
		if i == 0 {
			r.Models = []ModelInfo{{Name: "scale-model", Size: 16 << 30, Source: "local"}}
		}
		reports[id] = r
		alive[id] = true
	}
	return st, reports, alive
}

func scaleAssertPlan(t *testing.T, p ClusterPlan, rr map[string]*Report, alive map[string]bool) {
	t.Helper()
	if !p.OK {
		t.Fatalf("plan rejected: %s", p.Reason)
	}
	if len(p.Devices) == 0 || len(p.Devices) != len(p.Split) || len(p.Devices) != len(p.Endpoints) {
		t.Fatalf("invalid plan lengths: %d %d %d", len(p.Devices), len(p.Split), len(p.Endpoints))
	}
	seen := map[string]bool{}
	seenEP := map[string]bool{}
	var share float64
	var sum uint64
	for i, d := range p.Devices {
		r := rr[d.Node]
		if r == nil || !alive[d.Node] || !r.Accepting || seen[d.Node] || seenEP[d.Endpoint] || d.Endpoint != r.RPC || d.Endpoint != p.Endpoints[i] {
			t.Fatalf("invalid or duplicate device/endpoint: %+v", d)
		}
		seen[d.Node] = true
		seenEP[d.Endpoint] = true
		cap := r.RAMBudget
		if r.Metrics.RAMAvail < cap {
			cap = r.Metrics.RAMAvail
		}
		if d.Node == p.Head {
			if cap < uint64(clusterHeadReserve) {
				cap = 0
			} else {
				cap -= uint64(clusterHeadReserve)
			}
		}
		if r.RPCMemMB > 0 && uint64(r.RPCMemMB)<<20 < cap {
			cap = uint64(r.RPCMemMB) << 20
		}
		if d.Mem > cap || d.Bytes == 0 || d.Bytes+uint64(clusterPerDevice) > cap || d.Bytes+uint64(clusterPerDevice) > d.Mem {
			t.Fatalf("RAM cap violated: node=%s bytes=%d mem=%d cap=%d", d.Node, d.Bytes, d.Mem, cap)
		}
		if len(p.Devices) > 1 && d.Bytes < uint64(clusterMinShare) {
			t.Fatalf("undersized shard: %+v", d)
		}
		if !(p.Split[i] > 0 && p.Split[i] <= 1) || math.Abs(p.Split[i]-d.Share) > 1e-9 {
			t.Fatalf("invalid share: %v", p.Split[i])
		}
		share += p.Split[i]
		sum += d.Bytes
	}
	want := uint64(float64(p.ModelSize) * clusterSizeFactor)
	if sum != want || math.Abs(share-1) > 1e-6 || p.Need != want+uint64(len(p.Devices))*uint64(clusterPerDevice) {
		t.Fatalf("bad totals: bytes=%d want=%d share=%f need=%d", sum, want, share, p.Need)
	}
	if p.Devices[0].Node != p.Head && seen[p.Head] {
		t.Fatal("head not first in ordered RPC layout")
	}
	t.Logf("SCALE_PLAN mode=%s eligible=%d participants=%d weights_bytes=%d reserved_bytes=%d share_sum=%.9f", p.Mode, len(rr), len(p.Devices), sum, p.Need, share)
}

func scalePlan(t *testing.T, n int) {
	st, rr, alive := scaleInventory(n)
	isAlive := func(id string) bool { return alive[id] }
	head := "scale-000"
	// Equal percentages explicitly exercise every device, not just a fast subset.
	pct := map[string]int{}
	for id := range rr {
		pct[id] = 100 / n
	}
	st.Settings.Compute = ComputePolicy{Mode: "manual", Percent: pct}
	started := time.Now()
	p := planCluster(st, rr, isAlive, "scale-model", head, nil)
	scaleAssertPlan(t, p, rr, alive)
	if len(p.Devices) != n {
		t.Fatalf("manual plan used %d of %d nodes", len(p.Devices), n)
	}
	t.Logf("SCALE_PLAN_TIME mode=manual nodes=%d elapsed_us=%d", n, time.Since(started).Microseconds())
	for _, mode := range []string{"auto", "balanced", "speed", "eco"} {
		st.Settings.Compute = ComputePolicy{Mode: mode}
		started = time.Now()
		p = planCluster(st, rr, isAlive, "scale-model", head, nil)
		scaleAssertPlan(t, p, rr, alive)
		t.Logf("SCALE_PLAN_TIME mode=%s nodes=%d elapsed_us=%d", mode, n, time.Since(started).Microseconds())
	}
	// Kill the node with the last identity. Manual must fail rather than silently
	// redistribute a user's fixed percentage. Automatic must exclude it.
	victim := fmt.Sprintf("scale-%03d", n-1)
	alive[victim] = false
	st.Settings.Compute = ComputePolicy{Mode: "manual", Percent: pct}
	if p := planCluster(st, rr, isAlive, "scale-model", head, nil); p.OK {
		t.Fatal("manual planner accepted missing required device")
	}
	st.Settings.Compute = ComputePolicy{Mode: "balanced"}
	p = planCluster(st, rr, isAlive, "scale-model", head, nil)
	scaleAssertPlan(t, p, rr, alive)
	// No false capacity when all reported free RAM falls below overhead.
	for _, r := range rr {
		r.Metrics.RAMAvail = 32 << 20
	}
	if p := planCluster(st, rr, isAlive, "scale-model", head, nil); p.OK {
		t.Fatal("planner accepted insufficient RAM")
	}
}

func scaleQueue(t *testing.T, n int) {
	st, rr, alive := scaleInventory(n)
	st.Settings.Compute = ComputePolicy{Mode: "balanced"}
	s := newScheduler(nil)
	isAlive := func(id string) bool { return alive[id] }
	for i := 0; i < 2*n; i++ {
		id := fmt.Sprintf("job-%03d", i)
		st.Jobs[id] = &Job{ID: id, Kind: "tool", Tool: "scale-cpu", Status: "queued", Strict: true, Created: time.Unix(int64(i+1), 0)}
	}
	tick := func() {
		for _, a := range s.jobs(st, rr, isAlive, false) {
			a(st)
		}
	}
	counts := func() (running, done, waiting int) {
		used := map[string]int{}
		for _, j := range st.Jobs {
			switch j.Status {
			case "running":
				running++
				used[j.Node]++
				if !alive[j.Node] || rr[j.Node] == nil || !rr[j.Node].Accepting || used[j.Node] > rr[j.Node].Slots {
					t.Fatalf("offline, invalid or double-booked node: %s", j.Node)
				}
			case "done":
				done++
			case "queued", "paused":
				waiting++
			default:
				t.Fatalf("unexpected job status %s: %s", j.ID, j.Status)
			}
		}
		return
	}
	started := time.Now()
	tick()
	running, done, waiting := counts()
	if running != n || done != 0 || waiting != n {
		t.Fatalf("first tick: running=%d done=%d waiting=%d", running, done, waiting)
	}
	t.Logf("SCALE_QUEUE phase=initial nodes=%d running=%d waiting=%d elapsed_us=%d", n, running, waiting, time.Since(started).Microseconds())
	var victim *Job
	for _, j := range st.Jobs {
		if j.Status == "running" && j.Node == "scale-000" {
			victim = j
			break
		}
	}
	if victim == nil {
		t.Fatal("no job assigned to node to disconnect")
	}
	alive[victim.Node] = false
	oldLease := victim.Lease
	oldAttempts := victim.Attempts
	tick()
	if victim.Status != "queued" || victim.Node != "" || victim.Attempts != oldAttempts+1 {
		t.Fatalf("lost job not requeued: %+v", victim)
	}
	running, done, waiting = counts()
	if running != n-1 || waiting != n+1 {
		t.Fatalf("after disconnect: running=%d waiting=%d", running, waiting)
	}
	t.Logf("SCALE_QUEUE phase=after_disconnect nodes=%d running=%d waiting=%d retries=%d", n, running, waiting, victim.Attempts)
	// Simulate only completion reports, not the execution of the tool itself.
	for _, j := range st.Jobs {
		if j.Status == "running" {
			j.Status = "done"
		}
	}
	alive["scale-000"] = true
	tick()
	running, done, waiting = counts()
	if running != n || done != n-1 || waiting != 1 || victim.Status != "running" || victim.Lease == "" || victim.Lease == oldLease {
		t.Fatalf("recovery: running=%d done=%d waiting=%d job=%+v", running, done, waiting, victim)
	}
	for _, j := range st.Jobs {
		if j.Status == "running" {
			j.Status = "done"
		}
	}
	tick()
	running, done, waiting = counts()
	if running != 1 || done != 2*n-1 || waiting != 0 {
		t.Fatalf("last tick: running=%d done=%d waiting=%d", running, done, waiting)
	}
	t.Logf("SCALE_QUEUE phase=after_rejoin nodes=%d running=%d simulated_done=%d waiting=%d", n, running, done, waiting)
}

func TestSwarmScaleScheduler10(t *testing.T) {
	t.Run("RAMPlan", func(t *testing.T) { scalePlan(t, 10) })
	t.Run("QueueRecovery", func(t *testing.T) { scaleQueue(t, 10) })
}
func TestSwarmScaleScheduler100(t *testing.T) {
	t.Run("RAMPlan", func(t *testing.T) { scalePlan(t, 100) })
	t.Run("QueueRecovery", func(t *testing.T) { scaleQueue(t, 100) })
}
'@
try {
    Push-Location -LiteralPath $Core
    $entered = $true
    if (-not (Test-Path -LiteralPath 'go.mod') -or -not (Test-Path -LiteralPath 'tls.go') -or -not (Test-Path -LiteralPath 'scheduler.go')) { throw 'Run this script from the core directory of I-AM-THE-SWARM.' }
    foreach ($cmd in @('go','git')) { if (-not (Get-Command $cmd -ErrorAction SilentlyContinue)) { throw "Missing command: $cmd" } }
    foreach ($file in $sources.Keys) {
        if (Test-Path -LiteralPath $file) { throw "Refusing to overwrite existing file: $file" }
        [IO.File]::WriteAllText((Join-Path $srcDir $file),$sources[$file],$utf8)
    }
    # Use the known local toolchain. Never install packages or modify firewall/settings permanently.
    $gcc = Join-Path $MsysBin 'gcc.exe'; $gpp = Join-Path $MsysBin 'g++.exe'
    if (-not (Test-Path -LiteralPath $gcc) -or -not (Test-Path -LiteralPath $gpp)) { throw "MSYS2 compiler not found: $MsysBin" }
    $env:Path = $MsysBin+';'+$env:Path
    $env:CGO_ENABLED = '1'; $env:CC = $gcc; $env:CXX = $gpp
    $env:GOTOOLCHAIN = 'local'; $env:GOPROXY = 'off'; $env:GONOPROXY = 'none'
    $env:SWARM_SCALE_REPORT = $report
    foreach ($name in @('SWARM_SCALE_CHILD','SWARM_SCALE_KEY','SWARM_SCALE_ID','SWARM_SCALE_READY','SWARM_SCALE_WORKER_EXE','UPDATE_GOLDEN')) { [Environment]::SetEnvironmentVariable($name,$null,'Process') }
    Note 'PRECHECK: read-only Git status and toolchain'
    Native 'go' @('version')
    Native 'go' @('env','GOOS','GOARCH','CGO_ENABLED','CC','CXX')
    Native 'git' @('status','--short')
    Native 'git' @('rev-parse','HEAD')
    foreach ($file in @('tls.go','backend.go','scheduler.go','compute.go')) {
        if (Test-Path -LiteralPath $file) { Note ($file+' SHA256 '+(Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash) }
    }
    Note 'Adding temporary test files only.'
    foreach ($file in $sources.Keys) {
        $dst = Join-Path (Get-Location).Path $file
        # CreateNew is atomic and never overwrites an existing file.
        $bytes = $utf8.GetBytes($sources[$file])
        $sha = [Security.Cryptography.SHA256]::Create()
        try { $expectedHash = [BitConverter]::ToString($sha.ComputeHash($bytes)).Replace('-','') } finally { $sha.Dispose() }
        $stream = [IO.File]::Open($dst,[IO.FileMode]::CreateNew,[IO.FileAccess]::Write,[IO.FileShare]::None)
        $created[$dst] = $expectedHash
        try { $stream.Write($bytes,0,$bytes.Length) } finally { $stream.Dispose() }
    }
    Note 'Checking anonymous-pipe readiness parser.'
    Native 'go' @('test','-race','-count=1','-v','-timeout=5m','-run','^TestSwarmScaleReadyOutput$','.')
    $workerExe = Join-Path $report 'scale-worker-no-race.test.exe'
    foreach ($n in @($Nodes | Sort-Object -Unique)) {
        [Environment]::SetEnvironmentVariable('SWARM_SCALE_WORKER_EXE',$null,'Process')
        $schedOK = ScaleTest "TestSwarmScaleScheduler$n" $n
        if (-not $schedOK) { throw "Scheduler scale $n failed; RPC stage not run." }
        if ($n -eq 100 -and -not $FullRace100) {
            Note 'Building separate worker executable WITHOUT race instrumentation (coordinator remains -race).'
            Native 'go' @('test','-c','-race=false','-o',$workerExe,'.')
            if (-not (Test-Path -LiteralPath $workerExe -PathType Leaf)) { throw 'Worker executable missing.' }
            Note ('Worker executable SHA256 '+(Get-FileHash -LiteralPath $workerExe -Algorithm SHA256).Hash)
            $env:SWARM_SCALE_WORKER_EXE = $workerExe
        }
        $rpcOK = ScaleTest "TestSwarmScaleRPC$n" $n
        if (-not $rpcOK) { throw "RPC scale $n failed or was blocked. Larger stages not run." }
    }
    $accepted = $true
    Note 'ALL REQUESTED SCALE TESTS PASSED'
} catch {
    Note ('FAILED: '+[string]$_)
} finally {
    foreach ($dst in $created.Keys) {
        if (Test-Path -LiteralPath $dst) {
            if ((Get-FileHash -LiteralPath $dst -Algorithm SHA256).Hash -eq $created[$dst]) { Remove-Item -LiteralPath $dst -Force }
            else { Note "Temporary test was modified externally; left in place: $dst" }
        }
    }
    if ($entered) { Pop-Location }
    foreach ($name in $envNames) { [Environment]::SetEnvironmentVariable($name,$oldEnv[$name],'Process') }
    ConvertTo-Json -InputObject @($results.ToArray()) -Depth 4 | Out-File -LiteralPath (Join-Path $report 'summary.json') -Encoding UTF8
    if ($measurements.Count -gt 0) { $measurements.ToArray() | Export-Csv -LiteralPath (Join-Path $report 'rpc-measurements.csv') -NoTypeInformation -Encoding UTF8 }
    Note "Accepted: $accepted"
    Note "Reports: $report"
    Write-Host "Detailed test logs: $report\TestSwarmScaleRPC*.jsonl"
    Write-Host 'No automatic commit, push, or merge.'
}
if (-not $accepted) { exit 1 }
