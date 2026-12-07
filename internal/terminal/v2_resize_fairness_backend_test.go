//go:build !windows

package terminal_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// Real two-pane backend and foreground byte reader, with one explicitly armed
// slow native boundary in pane 2. No real Agent, Windows API or host paint claim.
func TestV2SlowBackgroundResizeKeepsSiblingCaptureAndInputResponsive(t *testing.T) {
	binary := os.Getenv("ASD_V2_RESIZE_FAIR_BACKEND")
	if binary == "" {
		t.Skip("explicit fingerprinted resize fault fixture required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	root := t.TempDir()
	arm, entered := filepath.Join(root, "arm"), filepath.Join(root, "entered")
	calls := filepath.Join(root, "calls")
	f := ownedWriterFixtureEnv(t, []string{"ASD_TEST_RESIZE_ARM=" + arm, "ASD_TEST_RESIZE_ENTERED=" + entered, "ASD_TEST_RESIZE_CALLS=" + calls})
	f.command("set-option", "-g", "-t", f.options.Session, "default-shell", "/bin/sh")
	f.command("split-window", "-h", "-d", "-t", f.options.Session)
	panes := strings.Fields(string(f.command("list-panes", "-t", f.options.Session, "-F", "#{pane_id}")))
	var pane string
	for _, candidate := range panes {
		id, err := strconv.Atoi(strings.TrimPrefix(candidate, "%"))
		if err != nil {
			t.Fatal("invalid discovered pane identity")
		}
		if id != f.options.Pane {
			if pane != "" {
				t.Fatal("more than one background pane")
			}
			pane = candidate
		}
	}
	if len(panes) != 2 || pane == "" {
		t.Fatal("two original native panes were not established", len(panes))
	}
	target := f.options.Session + ":." + pane
	reader := filepath.Join(root, "reader.py")
	script := `import os,sys,termios,tty
old=termios.tcgetattr(0)
try:
 tty.setraw(0)
 os.write(1,b"\x1b[2J\x1b[HFAIR_READER_READY\n")
 got=sys.stdin.buffer.read(100)
finally:
 termios.tcsetattr(0,termios.TCSANOW,old)
print("FAIR_READER_OK" if got==b"x"*100 else "FAIR_READER_BAD",flush=True)
`
	if e := os.WriteFile(reader, []byte(script), 0600); e != nil {
		t.Fatal(e)
	}
	eventShellCommand(t, f, "python3 '"+reader+"'")
	waitPublicMarker(t, f, "FAIR_READER_READY")
	producer := filepath.Join(root, "producer.py")
	progress, report := filepath.Join(root, "producer-progress"), filepath.Join(root, "producer-report")
	load := `import os,time,sys,json
started=time.monotonic();writes=[]
for n in range(100):
 at=time.perf_counter_ns();os.write(1,b"\x1b[31m"+b"z"*4096+b"\r\n")
 writes.append((time.perf_counter_ns()-at)//1000)
 with open(sys.argv[1]+".tmp","w") as f:f.write(str(n+1))
 os.replace(sys.argv[1]+".tmp",sys.argv[1])
 time.sleep(.01)
with open(sys.argv[2],"w") as f:json.dump(dict(produced_bytes=409600,seconds=time.monotonic()-started,max_write_us=max(writes)),f)
`
	if e := os.WriteFile(producer, []byte(load), 0600); e != nil {
		t.Fatal(e)
	}
	controller, first := viewportClient(t, f)
	peer, peerFirst := viewportClient(t, f)
	scope := peerFirst.Header().Scope
	f.command("send-keys", "-t", target, "-l", "python3 '"+producer+"' '"+progress+"' '"+report+"'")
	f.command("send-keys", "-t", target, "Enter")
	outputUntil := time.Now().Add(2 * time.Second)
	for {
		data, err := os.ReadFile(progress)
		n, parse := strconv.Atoi(string(data))
		if err == nil && parse == nil && n > 0 {
			break
		}
		if time.Now().After(outputUntil) {
			t.Fatal("finite background producer did not start")
		}
		time.Sleep(time.Millisecond)
	}
	if e := os.WriteFile(arm, []byte(strings.TrimPrefix(pane, "%")), 0600); e != nil {
		t.Fatal(e)
	}
	type result struct {
		value terminal.ViewportResult
		err   error
	}
	done := make(chan result, 1)
	go func() { v, e := controller.ResizeViewport(context.Background(), 160, 40); done <- result{v, e} }()
	until := time.Now().Add(2 * time.Second)
	for {
		if _, e := os.Stat(entered); e == nil {
			break
		}
		if time.Now().After(until) {
			t.Fatal("slow native boundary not established")
		}
		time.Sleep(time.Millisecond)
	}
	raw, e := os.ReadFile(progress)
	emitted, parseErr := strconv.Atoi(string(raw))
	if e != nil || parseErr != nil || emitted < 1 {
		t.Fatal("finite background output not established")
	}
	at := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	frame, e := peer.Checkpoint(ctx)
	cancel()
	if e != nil {
		t.Fatal("background native call blocked sibling Main capture", e)
	}
	if frame.Header().Scope != scope {
		t.Fatal("sibling scope changed")
	}
	ackInputClient(t, peer, frame)
	frame.Release()
	captureUS := time.Since(at).Microseconds()
	at = time.Now()
	control := strings.TrimSpace(string(f.command("display-message", "-p", "-t", f.options.Session, "#{session_name}")))
	controlUS := time.Since(at).Microseconds()
	if control != f.options.Session || controlUS >= 250000 {
		t.Fatal("background native call blocked sibling Main control reply", controlUS)
	}
	samples := make([]int64, 0, 100)
	ctx, cancel = context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	for n := 0; n < 100; n++ {
		at = time.Now()
		value, e := peer.SubmitText(ctx, "x")
		samples = append(samples, time.Since(at).Microseconds())
		if e != nil || value.State != terminal.InputWritten {
			t.Fatal("slow sibling blocked original foreground byte input", n, e)
		}
	}
	waitPublicMarker(t, f, "FAIR_READER_OK")
	var effective terminal.ViewportResult
	select {
	case r := <-done:
		if r.err != nil || r.value.State != terminal.ViewportApplied || r.value.NativeCalls != 2 {
			t.Fatal("original resize did not complete once for both panes", r.value, r.err)
		}
		effective = r.value
	case <-time.After(3 * time.Second):
		t.Fatal("original resize did not finish")
	}
	if first.Header().Scope.BackendEpoch != scope.BackendEpoch || first.Header().Scope.PaneEpoch != scope.PaneEpoch || first.Header().Scope.Binding == scope.Binding {
		t.Fatal("clients disagree on original pane scope")
	}
	sizes := strings.TrimSpace(string(f.command("display-message", "-p", "-t", f.options.Session, "#{pane_width}")))
	if _, e := strconv.Atoi(sizes); e != nil {
		t.Fatal("original pane unavailable")
	}
	count, err := os.ReadFile(calls)
	if err != nil || strings.TrimSpace(string(count)) != "1" {
		t.Fatal("original slow pane resize was not called exactly once")
	}
	until = time.Now().Add(2 * time.Second)
	var output struct {
		ProducedBytes int     `json:"produced_bytes"`
		Seconds       float64 `json:"seconds"`
		MaxWriteUS    int64   `json:"max_write_us"`
	}
	for {
		data, err := os.ReadFile(report)
		if err == nil && json.Unmarshal(data, &output) == nil {
			break
		}
		if time.Now().After(until) {
			t.Fatal("finite producer did not finish")
		}
		time.Sleep(time.Millisecond)
	}
	if output.ProducedBytes != 409600 {
		t.Fatal("producer byte total differs")
	}
	t.Logf("controlled_native_ms=900 panes=2 container=120x32->160x40 effective=%dx%d producer_total_bytes=%d producer_seconds=%.6f producer_max_write_us=%d produced_chunks_at_hold=%d sibling_capture_us=%d sibling_main_control_us=%d sibling_input_us=%+v inputs=100 slow_resize_calls=1 original_scope=true", effective.Cols, effective.Rows, output.ProducedBytes, output.Seconds, output.MaxWriteUS, emitted, captureUS, controlUS, v2Quantiles(samples))
}
