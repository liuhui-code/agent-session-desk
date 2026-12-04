//go:build !windows

package terminal_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func viewportClient(t *testing.T, f writerFixture) (*terminal.PSMuxV2View, *wirev2.DecodedView) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	conn, e := f.dial(ctx)
	if e != nil {
		t.Fatal(e)
	}
	c, v, e := terminal.OpenPSMuxV2Viewport(ctx, conn, f.options, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.Viewport)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { c.Close(); v.Release() })
	ackInputClient(t, c, v)
	return c, v
}

func TestV2ViewportNativeResizeKeepsOriginalShellAndRebuildsBaseline(t *testing.T) {
	f := endpointFixture(t)
	endpointShellMarker(t, f, `ASD_VIEWPORT_PID=$$; ASD_VIEWPORT_TOKEN=kept; printf '\033[2J\033[HVIEWPORT_READY\n'`, "VIEWPORT_READY")
	c, first := viewportClient(t, f)
	result, e := c.ResizeViewport(context.Background(), 191, 69)
	if e != nil || result.State != terminal.ViewportApplied || !result.CreditReturned {
		t.Fatal("native viewport result incomplete", result, e)
	}
	next, e := c.Checkpoint(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer next.Release()
	h := next.Header()
	if h.Scope != first.Header().Scope || h.Epoch <= first.Header().Epoch || h.Cols != result.Cols || h.Rows != result.Rows {
		t.Fatal("new baseline lost native identity or effective size")
	}
	ackInputClient(t, c, next)
	in, e := c.SubmitText(context.Background(), `test "$$" = "$ASD_VIEWPORT_PID" && test "$ASD_VIEWPORT_TOKEN" = kept && printf '\033[HVIEWPORT_NATIVE_%s\n' "$(stty size)"`+"\r")
	if e != nil || in.State != terminal.InputWritten {
		t.Fatal("input after resize failed", e)
	}
	want := fmt.Sprintf("VIEWPORT_NATIVE_%d %d", result.Rows, result.Cols)
	waitPublicMarker(t, f, want)
	t.Logf("original shell retained; effective=%dx%d native_calls=%d old_epoch=%d new_epoch=%d", result.Cols, result.Rows, result.NativeCalls, first.Header().Epoch, h.Epoch)
}

func TestV2ViewportReturnsManualPolicySizeRatherThanRequestedEcho(t *testing.T) {
	f := endpointFixture(t)
	f.command("resize-window", "-t", f.options.Session, "-x", "100", "-y", "30")
	c, first := viewportClient(t, f)
	result, e := c.ResizeViewport(context.Background(), 191, 69)
	if e != nil || result.State != terminal.ViewportApplied || result.NativeCalls != 0 {
		t.Fatal("unchanged manual size not represented", result, e)
	}
	if result.Cols != first.Header().Cols || result.Rows != first.Header().Rows || result.Cols == 191 && result.Rows == 69 {
		t.Fatal("requested geometry echoed over manual authority")
	}
	fresh, e := c.Checkpoint(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer fresh.Release()
	if fresh.Header().Epoch <= first.Header().Epoch || fresh.Header().Cols != result.Cols || fresh.Header().Rows != result.Rows {
		t.Fatal("unchanged command did not rebuild baseline")
	}
	ackInputClient(t, c, fresh)
	dimensions := strings.TrimSpace(string(f.command("display-message", "-p", "-t", f.options.Session, "#{pane_width}x#{pane_height}")))
	if dimensions != fmt.Sprintf("%dx%d", result.Cols, result.Rows) {
		t.Fatal("effective dimensions differ from independent native query")
	}
}

func TestV2ViewportLargeGridPreservesUnicodeAndExplicitLink(t *testing.T) {
	f := endpointFixture(t)
	endpointShellMarker(t, f, `printf '\033[2J\033[HVIEWPORT_LINK_READY\n\033]8;;file:///C:/owned/notes.md\007\347\225\214e\314\201\360\237\231\202\033]8;;\007\n'`, "VIEWPORT_LINK_READY")
	c, initial := viewportClient(t, f)
	prior := initial.Header()
	for _, size := range [][2]uint16{{191, 69}, {500, 200}, {120, 32}, {120, 32}} {
		result, e := c.ResizeViewport(context.Background(), size[0], size[1])
		if e != nil || result.State != terminal.ViewportApplied {
			t.Fatal("grid resize failed", e)
		}
		fresh, e := c.Checkpoint(context.Background())
		if e != nil {
			t.Fatal(e)
		}
		h := fresh.Header()
		if h.Scope != prior.Scope || h.Epoch <= prior.Epoch || h.Cols != result.Cols || h.Rows != result.Rows {
			fresh.Release()
			t.Fatal("grid baseline mismatch")
		}
		found := false
		for _, row := range fresh.Rows() {
			for _, run := range row.Runs {
				if run.HasLink && run.Link == "file:///C:/owned/notes.md" && run.Text == "界e\u0301🙂" {
					found = true
				}
			}
		}
		if !found {
			fresh.Release()
			t.Fatal("Unicode/OSC8 lost across viewport baseline")
		}
		ackInputClient(t, c, fresh)
		prior = h
		fresh.Release()
	}
}
