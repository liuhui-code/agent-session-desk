//go:build !windows

package terminal_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// Actual isolated Main/PTY, finite public popup output and original v2 input.
// A controlled parser hold is separately tested in the Rust producer.
// The private shell disables its line editor for this rapid-command counter
// oracle. Written bytes are not shell acceptance; raw fidelity has its own test.
func TestNativePopupOutputPreservesModalInputBoundaryAndResumesOriginalPane(t *testing.T) {
	binary := os.Getenv("ASD_POPUP_CAPTURE_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated no-fault popup runtime required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	peer, first := viewportClient(t, f)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	initial, e := peer.SubmitText(ctx, `ASD_POPUP_PID=$$; ASD_POPUP_COUNT=0; set +o emacs; set +o vi; stty -echo; printf '\033[2J\033[HPOPUP_%s\n' READY`+"\r")
	cancel()
	if e != nil || initial.State != terminal.InputWritten {
		t.Fatal("original fixture initialization failed", e)
	}
	waitPublicMarker(t, f, "POPUP_READY")
	stop := filepath.Join(t.TempDir(), "public.done")
	defer os.WriteFile(stop, nil, 0600)
	quoted := "'" + strings.ReplaceAll(stop, "'", "'\\''") + "'"
	f.command("display-popup", "-t", f.options.Session, "-w", "60", "-h", "14", `i=0; while [ "$i" -lt 200 ] && [ ! -f `+quoted+` ]; do j=0; while [ "$j" -lt 50 ]; do printf 'PUBLIC_POPUP_%0140d\n' "$j"; j=$((j+1)); done; i=$((i+1)); sleep 0.05; done`)
	state := func() (bool, bool) {
		t.Helper()
		body, e := typedPreviewQuery(f, "dump-state")
		if e != nil {
			t.Fatal("popup state request failed", e)
		}
		var value struct {
			Active bool `json:"popup_active"`
			PTY    bool `json:"popup_has_pty"`
			Rows   []struct {
				Runs []struct {
					Text string `json:"text"`
				} `json:"runs"`
			} `json:"popup_rows"`
		}
		if json.Unmarshal(body, &value) != nil {
			t.Fatal("invalid popup frame; body omitted")
		}
		if !value.Active {
			return false, false
		}
		if !value.PTY {
			t.Fatal("native popup missing PTY; body omitted")
		}
		for _, row := range value.Rows {
			var text strings.Builder
			for _, run := range row.Runs {
				text.WriteString(run.Text)
			}
			if strings.Contains(text.String(), "PUBLIC_POPUP_") {
				return true, true
			}
		}
		return true, false
	}
	until := time.Now().Add(3 * time.Second)
	for {
		_, observed := state()
		if observed {
			break
		}
		if time.Now().After(until) {
			t.Fatal("actual popup stdout absent")
		}
		time.Sleep(time.Millisecond)
	}
	var maxDecision, maxInput, maxCapture, maxControl time.Duration
	const originalCommand = `test "$$" = "$ASD_POPUP_PID" && ASD_POPUP_COUNT=$((ASD_POPUP_COUNT+1)); printf '\033[HPOPUP_INPUT_%s\n' "$ASD_POPUP_COUNT"` + "\r"
	for range 20 {
		at := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		in, e := peer.SubmitText(ctx, originalCommand)
		cancel()
		maxDecision = max(maxDecision, time.Since(at))
		if e != nil || in.State != terminal.InputRejected || in.Reason != "mode-refused" || !in.CreditReturned {
			t.Fatal("native modal input boundary changed", e)
		}
		at = time.Now()
		if active, observed := state(); !active || !observed {
			t.Fatal("public popup ended before the bounded probe")
		}
		maxCapture = max(maxCapture, time.Since(at))
		at = time.Now()
		control := strings.TrimSpace(string(f.command("display-message", "-p", "-t", f.options.Session, "PUBLIC_POPUP_CONTROL")))
		maxControl = max(maxControl, time.Since(at))
		if control != "PUBLIC_POPUP_CONTROL" || maxCapture > 250*time.Millisecond || maxControl > 250*time.Millisecond {
			t.Fatal("popup exceeded local fairness bound")
		}
	}
	if e := os.WriteFile(stop, nil, 0600); e != nil {
		t.Fatal(e)
	}
	until = time.Now().Add(3 * time.Second)
	for {
		active, _ := state()
		if !active {
			break
		}
		if time.Now().After(until) {
			t.Fatal("native popup did not close after its owned command ended")
		}
		time.Sleep(time.Millisecond)
	}
	for range 20 {
		at := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		in, e := peer.SubmitText(ctx, originalCommand)
		cancel()
		maxInput = max(maxInput, time.Since(at))
		if e != nil || in.State != terminal.InputWritten {
			t.Fatal("original input did not resume after popup", e)
		}
	}
	ctx, cancel = context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	query, e := peer.SubmitText(ctx, `if [ "$$" = "$ASD_POPUP_PID" ]; then printf '\033[HPOPUP_FINAL_%s\n' "$ASD_POPUP_COUNT"; else printf '\033[HPOPUP_WRONG_PID\n'; fi`+"\r")
	if e != nil || query.State != terminal.InputWritten {
		t.Fatal("private final counter query failed", e)
	}
	inspectUntil := time.Now().Add(2 * time.Second)
	for {
		final, e := peer.Checkpoint(ctx)
		if e != nil {
			t.Fatal(e)
		}
		if final.Header().Scope != first.Header().Scope {
			final.Release()
			t.Fatal("popup replaced original pane/Run")
		}
		text := copyViewText(final)
		ackInputClient(t, peer, final)
		final.Release()
		if strings.Contains(text, "POPUP_FINAL_20") {
			break
		}
		if time.Now().After(inspectUntil) || ctx.Err() != nil {
			counter := regexp.MustCompile(`POPUP_FINAL_([0-9]+)`).FindStringSubmatch(text)
			if len(counter) == 2 {
				t.Logf("public_final_counter=%s", counter[1])
			}
			t.Fatalf("public counter absent: wrong_pid=%t ready=%t input_marker=%t final_marker=%t syntax=%t bytes=%d", strings.Contains(text, "POPUP_WRONG_PID"), strings.Contains(text, "POPUP_READY"), strings.Contains(text, "POPUP_INPUT_"), strings.Contains(text, "POPUP_FINAL_"), strings.Contains(text, "syntax error"), len(text))
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Logf("outer_window=120x32 popup=60x14 private_shell_line_editing=false max_output_lines=10000 bytes_per_line=154 popup_stdout_observed=true samples_per_phase=20 modal_rejected=20 max_decision_us=%d max_input_us=%d max_capture_us=%d max_control_us=%d original_count=20 same_scope=true", maxDecision.Microseconds(), maxInput.Microseconds(), maxCapture.Microseconds(), maxControl.Microseconds())
}
