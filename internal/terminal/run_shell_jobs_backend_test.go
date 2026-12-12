//go:build !windows

package terminal_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// Actual native Main and private child. A file barrier proves the capture is
// still running; written input and observed shell execution remain distinct.
func TestNativeRunShellBoundedCaptureKeepsOriginalPaneResponsive(t *testing.T) {
	binary := os.Getenv("ASD_RUN_SHELL_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated no-fault run-shell runtime required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	peer, first := viewportClient(t, f)
	endpointShellMarker(t, f, `ASD_RUN_SHELL_PID=$$; set +o emacs; set +o vi; stty -echo; printf '\033[2J\033[HRUN_SHELL_READY\n'`, "RUN_SHELL_READY")
	root := t.TempDir()
	started := filepath.Join(root, "started")
	release := filepath.Join(root, "release")
	refused := filepath.Join(root, "refused")
	// Release before fixture cleanup even if an assertion fails; no child kill.
	type result struct {
		body []byte
		err  error
	}
	done := make(chan result, 1)
	consumed := false
	defer func() {
		os.WriteFile(release, nil, 0600)
		if !consumed {
			select {
			case <-done:
			case <-time.After(2 * time.Second):
			}
		}
	}()
	go func() {
		b, e := ownedRawFormatQuery(t, f, fmt.Sprintf("run-shell 'printf X >> %s; while [ ! -f %s ]; do sleep 0.01; done; printf out; printf err >&2'", started, release))
		done <- result{b, e}
	}()
	until := time.Now().Add(2 * time.Second)
	for {
		if _, e := os.Stat(started); e == nil {
			break
		}
		if time.Now().After(until) {
			t.Fatal("private run-shell child did not start")
		}
		time.Sleep(time.Millisecond)
	}
	b, e := ownedRawFormatQuery(t, f, fmt.Sprintf("run-shell 'printf BAD > %s'", refused))
	if e != nil || string(b) != "ERROR: terminal run-shell resource limit\n" {
		t.Fatalf("excess capture not wholly refused: error=%v bytes=%d", e, len(b))
	}
	if _, e = os.Stat(refused); !os.IsNotExist(e) {
		t.Fatal("refused capture started a side effect", e)
	}
	var maxInput, maxCapture, maxControl time.Duration
	for range 20 {
		at := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		in, e := peer.SubmitText(ctx, "\x15")
		cancel()
		maxInput = max(maxInput, time.Since(at))
		if e != nil || in.State != terminal.InputWritten {
			t.Fatal("running capture blocked original input", e)
		}
		at = time.Now()
		ctx, cancel = context.WithTimeout(context.Background(), 250*time.Millisecond)
		view, e := peer.Checkpoint(ctx)
		cancel()
		maxCapture = max(maxCapture, time.Since(at))
		if e != nil {
			t.Fatal("running capture blocked original view", e)
		}
		same := view.Header().Scope == first.Header().Scope
		ackInputClient(t, peer, view)
		view.Release()
		if !same {
			t.Fatal("run-shell replaced original scope")
		}
		at = time.Now()
		control, e := ownedRawFormatQuery(t, f, "display-message -p PUBLIC_RUN_SHELL_CONTROL")
		maxControl = max(maxControl, time.Since(at))
		if e != nil || strings.TrimSpace(string(control)) != "PUBLIC_RUN_SHELL_CONTROL" || maxControl > 250*time.Millisecond {
			t.Fatal("running capture blocked control", e)
		}
	}
	if e = os.WriteFile(release, nil, 0600); e != nil {
		t.Fatal(e)
	}
	select {
	case r := <-done:
		consumed = true
		if r.err != nil || string(r.body) != "out\nerr" {
			t.Fatalf("capture result changed: error=%v bytes=%d", r.err, len(r.body))
		}
	case <-time.After(3 * time.Second):
		t.Fatal("released capture did not retire")
	}
	count, e := os.ReadFile(started)
	if e != nil || string(count) != "X" {
		t.Fatal("run-shell repeated", e)
	}
	body, e := ownedRawFormatQuery(t, f, "run-shell 'head -c 262145 /dev/zero'")
	if e != nil || string(body) != "ERROR: terminal run-shell output limit after start\n" {
		t.Fatalf("oversize output returned partial success: error=%v bytes=%d", e, len(body))
	}
	endpointShellMarker(t, f, `test "$$" = "$ASD_RUN_SHELL_PID" && printf '\033[HRUN_SHELL_ORIGINAL_%s\n' ALIVE`, "RUN_SHELL_ORIGINAL_ALIVE")
	t.Logf("samples=20 excess_child_started=false started_once=true whole_output_limit=true same_scope=true max_input_us=%d max_capture_us=%d max_control_us=%d", maxInput.Microseconds(), maxCapture.Microseconds(), maxControl.Microseconds())
}
