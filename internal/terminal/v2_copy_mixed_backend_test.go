//go:build !windows

package terminal_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func waitLegacyCopyState(t *testing.T, c *terminal.PSMux, copy bool, offset int) terminal.Screen {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for {
		frame, e := c.Next(ctx)
		if e != nil {
			t.Fatal("shared native copy state did not reach legacy view", e)
		}
		if frame.CopyMode == copy && (offset < 0 || frame.ScrollbackOffset == uint64(offset)) {
			return frame
		}
	}
}

func TestV2CopyStateSharesNativeModeWithLegacyWithoutTouchingPasteBuffer(t *testing.T) {
	f := endpointFixture(t)
	copyHistory(t, f)
	if out, e := f.attempt("set-buffer", "-t", f.options.Session, "ASD_COPY_BUFFER_KEPT"); e != nil {
		t.Fatalf("owned set-buffer setup failed: %s", out)
	}
	c, initial := copyStateClient(t, f)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	legacy, e := terminal.DialPSMux(ctx, f.dial, f.options)
	if e != nil {
		t.Fatal(e)
	}
	defer legacy.Close()
	waitLegacyCopyState(t, legacy, false, 0)
	entered := copyCommandView(t, c, initial.Header(), wirev2.CopyCommand{Action: wirev2.CopyEnter})
	waitLegacyCopyState(t, legacy, true, 0) // no legacy Refresh: new operation must dirty the original broadcast
	scrolled := copyCommandView(t, c, entered.Header(), wirev2.CopyCommand{Action: wirev2.CopyScroll, Lines: 6, Up: true})
	waitLegacyCopyState(t, legacy, true, 6)
	entered.Release()
	scrolled.Release()
	if e = legacy.SendKey(ctx, "Escape"); e != nil {
		t.Fatal(e)
	}
	if e = legacy.Refresh(ctx); e != nil {
		t.Fatal(e)
	}
	waitLegacyCopyState(t, legacy, false, 0)
	refused, e := c.CopyStateCommand(ctx, wirev2.CopyCommand{Action: wirev2.CopyMove, DX: 1})
	if e != nil || refused.State != terminal.CommandRejected || refused.Reason != "mode-refused" || !refused.CreditReturned {
		t.Fatal("legacy exit did not refuse stale copy operation", refused, e)
	}
	fresh, e := c.Checkpoint(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if fresh.Header().CopyMode || fresh.Header().Scope != initial.Header().Scope {
		t.Fatal("legacy mode change rebound original pane")
	}
	ackInputClient(t, c, fresh)
	fresh.Release()
	if got := strings.TrimSpace(string(f.command("show-buffer", "-t", f.options.Session))); got != "ASD_COPY_BUFFER_KEPT" {
		t.Fatal("copy-state command performed a yank")
	}
	in, e := c.SubmitText(ctx, `test "$$" = "$ASD_COPY_PID" && printf '\033[HCOPY_MIXED_ORIGINAL\n'`+"\r")
	if e != nil || in.State != terminal.InputWritten {
		t.Fatal("legacy exit lost original input", e)
	}
	waitPublicMarker(t, f, "COPY_MIXED_ORIGINAL")
}
