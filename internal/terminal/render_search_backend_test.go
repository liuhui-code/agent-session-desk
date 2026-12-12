//go:build !windows

package terminal_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"
)

// Real no-fault runtime: PTY output -> internal search worker -> both render
// caches, then single v2 input to the same original shell. Not Windows evidence.
func TestNativeInternalSearchFollowsActualScreenAndOriginalPane(t *testing.T) {
	binary := os.Getenv("ASD_RENDER_SEARCH_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated no-fault runtime required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	endpointShellMarker(t, f, `ASD_SEARCH_PID=$$; printf '\033[2J\033[HSEARCH_BASE\n'`, "SEARCH_BASE")
	peer, first := viewportClient(t, f)
	scope := first.Header().Scope
	for _, name := range []string{"status-left", "window-status-current-format"} {
		f.command("set-option", "-g", "-t", f.options.Session, name, "#{C/r:^SEARCH_BASE *$}")
	}
	wait := func(expected string) {
		t.Helper()
		until := time.Now().Add(2 * time.Second)
		for {
			var frame struct {
				Left    string `json:"status_left"`
				Windows []struct {
					Text string `json:"tab_text"`
				} `json:"windows"`
			}
			if err := json.Unmarshal(f.command("dump-state", "-t", f.options.Session), &frame); err != nil {
				t.Fatal("invalid complete search metadata")
			}
			if frame.Left == expected && len(frame.Windows) == 1 && frame.Windows[0].Text == expected {
				return
			}
			if time.Now().After(until) {
				tabMatch, tabBytes := false, 0
				if len(frame.Windows) == 1 {
					tabMatch = frame.Windows[0].Text == expected
					tabBytes = len(frame.Windows[0].Text)
				}
				t.Logf("search_delivery status_match=%t status_bytes=%d windows=%d tab_match=%t tab_bytes=%d", frame.Left == expected, len(frame.Left), len(frame.Windows), tabMatch, tabBytes)
				t.Fatal("search did not reach both original render caches")
			}
			time.Sleep(time.Millisecond)
		}
	}
	at := time.Now()
	wait("0")
	t.Logf("actual_pty_search_roundtrip_us=%d", time.Since(at).Microseconds())
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	_, err := peer.SubmitText(ctx, "test \"$$\" = \"$ASD_SEARCH_PID\" && printf '\\033[2J\\033[H\\nSEARCH_BASE\\n'\r")
	cancel()
	if err != nil {
		t.Fatal("internal search blocked original input", err)
	}
	wait("1")
	ctx, cancel = context.WithTimeout(context.Background(), 250*time.Millisecond)
	_, err = peer.SubmitText(ctx, "printf '\\033[2J\\033[HSEARCH_ABSENT\\n'\r")
	cancel()
	if err != nil {
		t.Fatal("search clearing blocked original input", err)
	}
	wait("")
	ctx, cancel = context.WithTimeout(context.Background(), 250*time.Millisecond)
	next, err := peer.Checkpoint(ctx)
	cancel()
	if err != nil {
		t.Fatal("internal search blocked original checkpoint", err)
	}
	if next.Header().Scope != scope {
		t.Fatal("search replaced original pane/Run")
	}
	ackInputClient(t, peer, next)
	next.Release()
}
