//go:build !windows

package terminal_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func fastViewText(raw json.RawMessage, pane int, prefix string) bool {
	var node struct {
		ID       int               `json:"id"`
		Children []json.RawMessage `json:"children"`
		Rows     []struct {
			Runs []struct{ Text string } `json:"runs"`
		} `json:"rows_v2"`
	}
	if json.Unmarshal(raw, &node) != nil {
		return false
	}
	if node.ID == pane {
		for _, row := range node.Rows {
			var text strings.Builder
			for _, run := range row.Runs {
				text.WriteString(run.Text)
			}
			if strings.Contains(text.String(), prefix) {
				return true
			}
		}
	}
	for _, child := range node.Children {
		if fastViewText(child, pane, prefix) {
			return true
		}
	}
	return false
}

func fastViewStats(t *testing.T, f writerFixture) map[string]uint64 {
	t.Helper()
	body, e := ownedRawFormatQuery(t, f, "ASD-REPLY-WORK ; display-message -p ASD-REPLY-UNSUPPORTED")
	if e != nil {
		t.Fatal("private structural counters unavailable", e)
	}
	out := map[string]uint64{}
	for _, field := range strings.Fields(string(body)) {
		key, value, found := strings.Cut(field, "=")
		if !found || !strings.HasPrefix(key, "legacy-") {
			continue
		}
		n, e := strconv.ParseUint(value, 10, 64)
		if e != nil {
			t.Fatal("invalid private structural counter")
		}
		out[key] = n
	}
	if out["legacy-capture-limit"] != 512 {
		t.Fatal("private bounded capture contract missing")
	}
	return out
}

// Native Unix PTY / actual Main, compact-v1 pushes and v2 input coexist.
// Synthetic stdout; controlled 400ms holds are separate Rust evidence.
func TestNativeFastViewAndLegacyPushKeepOriginalInputDuringBackgroundOutput(t *testing.T) {
	binary := os.Getenv("ASD_FAST_VIEW_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated no-fault fast view runtime required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	endpointShellMarker(t, f, `ASD_FAST_PID=$$; ASD_FAST_COUNT=0; stty -echo; printf '\033[2J\033[HFAST_READY\n'`, "FAST_READY")
	f.command("set-option", "-g", "-t", f.options.Session, "default-shell", "/bin/sh")
	f.command("split-window", "-h", "-d", "-t", f.options.Session)
	background := 0
	for _, id := range strings.Fields(string(f.command("list-panes", "-t", f.options.Session, "-F", "#{pane_id}"))) {
		n, e := strconv.Atoi(strings.TrimPrefix(id, "%"))
		if e != nil {
			t.Fatal("private background identity missing")
		}
		if n != f.options.Pane {
			background = n
		}
	}
	if background == 0 {
		t.Fatal("private background absent")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// The ordinary Go Screen contract intentionally accepts one leaf only.
	// This split-pane server fixture observes the real compact push protocol
	// directly, rather than weakening the product's Session/pane validation.
	legacy, e := f.dial(ctx)
	if e != nil {
		t.Fatal("private legacy stream unavailable", e)
	}
	defer legacy.Close()
	deadline, _ := ctx.Deadline()
	legacy.SetDeadline(deadline)
	scan := writerRecordScanner(legacy)
	fmt.Fprintf(legacy, "AUTH %s\n", f.options.Key)
	if !scan.Scan() || scan.Text() != "OK" {
		t.Fatal("private legacy auth failed")
	}
	fmt.Fprintln(legacy, "PERSISTENT ASD-VIEW-1")
	if !scan.Scan() || scan.Text() != "ASD-VIEW compact-v1 2097152" {
		t.Fatal("legacy negotiation failed")
	}
	nextLegacy := func() json.RawMessage {
		t.Helper()
		for scan.Scan() {
			if scan.Text() == "NC" || len(scan.Bytes()) == 0 {
				continue
			}
			var frame struct {
				Session string          `json:"session_name"`
				View    string          `json:"asd_view"`
				Layout  json.RawMessage `json:"layout"`
			}
			if json.Unmarshal(scan.Bytes(), &frame) != nil || frame.Session != f.options.Session || frame.View != "compact-v1" || !json.Valid(frame.Layout) {
				t.Fatal("legacy full split layout invalid; body omitted")
			}
			return frame.Layout
		}
		t.Fatal("legacy full split stream failed", scan.Err())
		return nil
	}
	fmt.Fprintln(legacy, "dump-state")
	if !fastViewText(nextLegacy(), f.options.Pane, "FAST_READY") {
		t.Fatal("legacy first original pane missing")
	}
	peer, first := viewportClient(t, f)
	before := fastViewStats(t, f)
	query := func() json.RawMessage {
		t.Helper()
		body, e := typedPreviewQuery(f, "dump-state")
		if e != nil {
			t.Fatal("legacy complete state request failed", e)
		}
		var state struct {
			Layout json.RawMessage `json:"layout"`
		}
		if json.Unmarshal(body, &state) != nil || len(state.Layout) == 0 {
			t.Fatalf("legacy state was not complete JSON (%d bytes; body omitted)", len(body))
		}
		return state.Layout
	}
	target := f.options.Session + ":.%" + strconv.Itoa(background)
	f.command("send-keys", "-t", target, "-l", `stty -echo; i=0; while [ "$i" -lt 300 ]; do j=0; while [ "$j" -lt 100 ]; do printf 'FAST_BG_%0190d\n' "$j"; j=$((j+1)); done; i=$((i+1)); sleep 0.01; done`)
	f.command("send-keys", "-t", target, "Enter")
	until := time.Now().Add(2 * time.Second)
	for !fastViewText(query(), background, "FAST_BG_") {
		if time.Now().After(until) {
			t.Fatal("actual public background stdout not observed")
		}
		time.Sleep(time.Millisecond)
	}
	var maxInput, maxState, maxControl time.Duration
	for range 20 {
		at := time.Now()
		bounded, stop := context.WithTimeout(context.Background(), 250*time.Millisecond)
		result, e := peer.SubmitText(bounded, "test \"$$\" = \"$ASD_FAST_PID\" && ASD_FAST_COUNT=$((ASD_FAST_COUNT+1)); printf '\\033[HFAST_INPUT_%s\\n' \"$ASD_FAST_COUNT\"\r")
		stop()
		maxInput = max(maxInput, time.Since(at))
		if e != nil || result.State != terminal.InputWritten {
			t.Fatal("fast layout blocked original input", e)
		}
		at = time.Now()
		query()
		maxState = max(maxState, time.Since(at))
		if maxState > 250*time.Millisecond {
			t.Fatal("fast state request exceeded local probe bound")
		}
		at = time.Now()
		control := strings.TrimSpace(string(f.command("display-message", "-p", "-t", f.options.Session, "PUBLIC_FAST_CONTROL")))
		maxControl = max(maxControl, time.Since(at))
		if control != "PUBLIC_FAST_CONTROL" || maxControl > 250*time.Millisecond {
			t.Fatal("fast state blocked independent control")
		}
	}
	for !fastViewText(nextLegacy(), f.options.Pane, "FAST_INPUT_20") {
	}
	view, e := peer.Checkpoint(ctx)
	if e != nil {
		t.Fatal("original checkpoint failed", e)
	}
	if view.Header().Scope != first.Header().Scope {
		view.Release()
		t.Fatal("fast frame retry changed original pane/Run")
	}
	ackInputClient(t, peer, view)
	view.Release()
	after := fastViewStats(t, f)
	if after["legacy-capture-high"] > 512 || after["legacy-capture-expired"] != before["legacy-capture-expired"] || after["legacy-capture-refused"] != before["legacy-capture-refused"] {
		t.Fatal("fast frame owner/budget failed under finite output")
	}
	t.Logf("panes=2 outer_window=120x32 background_max_lines=30000 output_bytes_per_line=199 background_stdout_observed=true inputs=20 states=20 controls=20 max_input_us=%d max_state_us=%d max_control_us=%d deferred_attempts=%d restored_attempts=%d push_busy=%d queue_high=%d same_scope=true legacy_push_final=true", maxInput.Microseconds(), maxState.Microseconds(), maxControl.Microseconds(), after["legacy-capture-deferred"]-before["legacy-capture-deferred"], after["legacy-capture-restored"]-before["legacy-capture-restored"], after["legacy-push-busy"]-before["legacy-push-busy"], after["legacy-capture-high"])
}
