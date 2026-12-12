//go:build !windows

package terminal_test

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

// Normal release runtime, actual OSC/PTY/Main/worker/legacy view, v2 identity and legacy input.
// Unix native process functions are stubs; this proves observation delivery,
// original identity and authoritative OSC, not Windows API latency or fidelity.
func TestNativeInternalObservationsFollowOriginalPane(t *testing.T) {
	binary := os.Getenv("ASD_RENDER_NATIVE_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated no-fault runtime required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	endpointShellMarker(t, f, `ASD_NATIVE_PID=$$; printf '\033]7;file:///public/ASD_NATIVE_PATH\007\033]133;C;cmdline_url=PUBLIC_AGENT\007\033[HNATIVE_BASE\n'`, "NATIVE_BASE")
	peer, first := viewportClient(t, f)
	scope := first.Header().Scope
	expected := strings.TrimSpace(string(f.command("display-message", "-p", "-t", f.options.Session, "#{pane_current_path}")))
	if expected == "" {
		t.Fatal("public path observation absent")
	}
	for _, name := range []string{"status-left", "window-status-current-format"} {
		f.command("set-option", "-g", "-t", f.options.Session, name, "#{pane_current_path}")
	}
	type state struct {
		Left    string `json:"status_left"`
		Windows []struct {
			Text string `json:"tab_text"`
		} `json:"windows"`
	}
	at := time.Now()
	until := at.Add(2 * time.Second)
	for {
		var frame state
		if err := json.Unmarshal(f.command("dump-state", "-t", f.options.Session), &frame); err != nil {
			t.Fatal("invalid complete view metadata")
		}
		if frame.Left == expected && len(frame.Windows) == 1 && frame.Windows[0].Text == expected {
			break
		}
		if time.Now().After(until) {
			tabMatch, tabBytes := false, 0
			if len(frame.Windows) == 1 {
				tabMatch = frame.Windows[0].Text == expected
				tabBytes = len(frame.Windows[0].Text)
			}
			t.Logf("native_delivery status_match=%t status_bytes=%d windows=%d tab_match=%t tab_bytes=%d", frame.Left == expected, len(frame.Left), len(frame.Windows), tabMatch, tabBytes)
			t.Fatal("internal native observation was not delivered to both render paths")
		}
		time.Sleep(time.Millisecond)
	}
	t.Logf("real_pty_internal_observation_roundtrip_us=%d", time.Since(at).Microseconds())
	f.command("set-option", "-g", "-t", f.options.Session, "status-left", "#{pane_current_command}")
	var frame state
	if err := json.Unmarshal(f.command("dump-state", "-t", f.options.Session), &frame); err != nil || frame.Left != "PUBLIC_AGENT" {
		t.Fatal("authoritative OSC command lost priority")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	next, err := peer.Checkpoint(ctx)
	cancel()
	if err != nil {
		t.Fatal("observation changed terminal usability", err)
	}
	if next.Header().Scope != scope {
		t.Fatal("observation changed original pane/Run")
	}
	ackInputClient(t, peer, next)
	next.Release()
	endpointShellMarker(t, f, `test "$$" = "$ASD_NATIVE_PID" && printf '\033[HNATIVE_ORIGINAL\n'`, "NATIVE_ORIGINAL")
}
