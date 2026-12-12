//go:build !windows

package terminal_test

import (
	"context"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// A real no-fault PTY and Main loop. Controlled parser contention and failed
// encoding are covered separately in Rust; this is not Windows evidence.
func TestNativeLegacyLayoutDuringBackgroundOutputKeepsOriginalInputResponsive(t *testing.T) {
	binary := os.Getenv("ASD_LEGACY_LAYOUT_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated no-fault legacy layout runtime required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	endpointShellMarker(t, f, `ASD_LAYOUT_PID=$$; ASD_LAYOUT_COUNT=0; stty -echo; printf '\033[2J\033[HLAYOUT_READY\n'`, "LAYOUT_READY")
	f.command("set-option", "-g", "-t", f.options.Session, "default-shell", "/bin/sh")
	f.command("split-window", "-h", "-d", "-t", f.options.Session)
	background := 0
	for _, text := range strings.Fields(string(f.command("list-panes", "-t", f.options.Session, "-F", "#{pane_id}"))) {
		id, e := strconv.Atoi(strings.TrimPrefix(text, "%"))
		if e != nil {
			t.Fatal("private pane identity absent")
		}
		if id != f.options.Pane {
			background = id
		}
	}
	if background == 0 {
		t.Fatal("private background pane absent")
	}
	peer, first := viewportClient(t, f)
	query := func() []byte {
		t.Helper()
		body, e := typedPreviewQuery(f, "dump-layout")
		if e != nil {
			t.Fatal("private legacy layout query failed", e)
		}
		return body
	}
	if !json.Valid(query()) {
		t.Fatal("initial complete layout missing")
	}
	// Finite bounded output, no Agent or background daemon. No host/global
	// configuration; only the owned sibling receives this public fixture.
	f.command("send-keys", "-t", f.options.Session+":.%"+strconv.Itoa(background), "-l", `stty -echo; i=0; while [ "$i" -lt 120 ]; do j=0; while [ "$j" -lt 100 ]; do printf 'LAYOUT_BG_%0190d\n' "$j"; j=$((j+1)); done; i=$((i+1)); sleep 0.01; done; printf '\033[HLAYOUT_BACKGROUND_DONE\n'`)
	f.command("send-keys", "-t", f.options.Session+":.%"+strconv.Itoa(background), "Enter")
	// Confirm actual stdout from the sibling, rather than assuming Enter
	// receipt means its finite producer has begun executing.
	var backgroundOutput func(json.RawMessage) bool
	backgroundOutput = func(raw json.RawMessage) bool {
		var node struct {
			ID       int               `json:"id"`
			Children []json.RawMessage `json:"children"`
			Rows     []struct {
				Runs []struct {
					Text string `json:"text"`
				} `json:"runs"`
			} `json:"rows_v2"`
		}
		if json.Unmarshal(raw, &node) != nil {
			return false
		}
		if node.ID == background {
			for _, row := range node.Rows {
				var text strings.Builder
				for _, run := range row.Runs {
					text.WriteString(run.Text)
				}
				if strings.Contains(text.String(), "LAYOUT_BG_") {
					return true
				}
			}
		}
		for _, child := range node.Children {
			if backgroundOutput(child) {
				return true
			}
		}
		return false
	}
	until := time.Now().Add(2 * time.Second)
	for !backgroundOutput(query()) {
		if time.Now().After(until) {
			t.Fatal("private background stdout not observed")
		}
		time.Sleep(2 * time.Millisecond)
	}
	var maxInput, maxQuery, maxControl time.Duration
	complete, busy := 0, 0
	for range 20 {
		at := time.Now()
		ctx, stop := context.WithTimeout(context.Background(), 250*time.Millisecond)
		result, e := peer.SubmitText(ctx, "test \"$$\" = \"$ASD_LAYOUT_PID\" && ASD_LAYOUT_COUNT=$((ASD_LAYOUT_COUNT+1)); printf '\\033[HLAYOUT_INPUT_%s\\n' \"$ASD_LAYOUT_COUNT\"\r")
		stop()
		maxInput = max(maxInput, time.Since(at))
		if e != nil || result.State != terminal.InputWritten {
			t.Fatal("legacy layout blocked original input", e)
		}
		at = time.Now()
		body := query()
		maxQuery = max(maxQuery, time.Since(at))
		switch {
		case json.Valid(body) && strings.HasPrefix(strings.TrimSpace(string(body)), `{"type":"split",`):
			complete++
		case strings.TrimSpace(string(body)) == "ERROR: terminal layout parser busy":
			busy++
		default:
			t.Fatalf("legacy layout returned an invalid/refused body (%d bytes); original data omitted", len(body))
		}
		if maxQuery > 250*time.Millisecond {
			t.Fatal("legacy layout delayed independent Main work")
		}
		at = time.Now()
		control := strings.TrimSpace(string(f.command("display-message", "-p", "-t", f.options.Session, "PUBLIC_LAYOUT_CONTROL")))
		maxControl = max(maxControl, time.Since(at))
		if control != "PUBLIC_LAYOUT_CONTROL" || maxControl > 250*time.Millisecond {
			t.Fatal("legacy layout lost independent control response")
		}
	}
	ctx, stop := context.WithTimeout(context.Background(), 2*time.Second)
	defer stop()
	for {
		view, e := peer.Checkpoint(ctx)
		if e != nil {
			t.Fatal("legacy layout broke original checkpoint", e)
		}
		if view.Header().Scope != first.Header().Scope {
			view.Release()
			t.Fatal("legacy layout changed original pane/Run")
		}
		found := false
		for _, row := range view.Rows() {
			var text strings.Builder
			for _, run := range row.Runs {
				text.WriteString(run.Text)
			}
			found = found || strings.HasPrefix(text.String(), "LAYOUT_INPUT_20")
		}
		ackInputClient(t, peer, view)
		view.Release()
		if found {
			break
		}
		if ctx.Err() != nil {
			t.Fatal("original shell did not execute exactly 20 inputs")
		}
	}
	t.Logf("panes=2 background_max_lines=12000 output_bytes_per_line=201 background_output_observed=true input_requests=20 layout_requests=20 complete=%d parser_busy=%d max_input_us=%d max_query_us=%d max_control_us=%d same_scope=true", complete, busy, maxInput.Microseconds(), maxQuery.Microseconds(), maxControl.Microseconds())
}
