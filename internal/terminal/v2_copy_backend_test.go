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

func copyStateClient(t *testing.T, f writerFixture) (*terminal.PSMuxV2View, *wirev2.DecodedView) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	conn, e := f.dial(ctx)
	if e != nil {
		t.Fatal(e)
	}
	c, v, e := terminal.OpenPSMuxV2CopyState(ctx, conn, f.options, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.Viewport|wirev2.CopyState)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { c.Close(); v.Release() })
	ackInputClient(t, c, v)
	return c, v
}
func copyCommandView(t *testing.T, c *terminal.PSMuxV2View, prior wirev2.ViewHeader, command wirev2.CopyCommand) *wirev2.DecodedView {
	t.Helper()
	r, e := c.CopyStateCommand(context.Background(), command)
	if e != nil || r.State != terminal.CommandApplied || !r.CreditReturned {
		t.Fatal("native copy command did not apply", command.Action, r, e)
	}
	v, e := c.Checkpoint(context.Background())
	if e != nil {
		t.Fatal("copy checkpoint failed", command.Action, e)
	}
	h := v.Header()
	if h.Scope != prior.Scope || h.Epoch <= prior.Epoch || h.Cols != r.Cols || h.Rows != r.Rows || h.CopyMode != r.CopyMode || h.ScrollOffset != r.ScrollOffset {
		v.Release()
		t.Fatal("copy result and original native baseline differ", command.Action)
	}
	ackInputClient(t, c, v)
	return v
}
func copyViewText(v *wirev2.DecodedView) string {
	var b strings.Builder
	for _, row := range v.Rows() {
		for _, run := range row.Runs {
			b.WriteString(run.Text)
		}
		b.WriteByte('\n')
	}
	return b.String()
}
func copyHistory(t *testing.T, f writerFixture) {
	t.Helper()
	endpointShellMarker(t, f, `ASD_COPY_PID=$$; ASD_COPY_TOKEN=kept; i=1; while test "$i" -le 64; do printf 'COPY_LINE_%03d\n' "$i"; i=$((i+1)); done; printf '\033]8;;file:///C:/owned/copy.md\007\347\225\214e\314\201\360\237\231\202\033]8;;\007\nCOPY_HISTORY_READY\n'`, "COPY_HISTORY_READY")
}

func TestV2CopyStateNativeSelectionSearchScrollAndExitKeepOriginalShell(t *testing.T) {
	f := endpointFixture(t)
	copyHistory(t, f)
	c, initial := copyStateClient(t, f)
	prior := initial.Header()
	run := func(command wirev2.CopyCommand, check func(*wirev2.DecodedView)) {
		v := copyCommandView(t, c, prior, command)
		defer v.Release()
		prior = v.Header()
		if check != nil {
			check(v)
		}
	}
	run(wirev2.CopyCommand{Action: wirev2.CopyEnter}, func(v *wirev2.DecodedView) {
		if !v.Header().CopyMode {
			t.Fatal("not in original copy engine")
		}
	})
	run(wirev2.CopyCommand{Action: wirev2.CopyScroll, Lines: 6, Up: true}, func(v *wirev2.DecodedView) {
		if v.Header().ScrollOffset != 6 {
			t.Fatal("copy scroll not applied")
		}
	})
	run(wirev2.CopyCommand{Action: wirev2.CopyMove, DX: -500}, nil)
	run(wirev2.CopyCommand{Action: wirev2.CopyAnchor}, nil)
	run(wirev2.CopyCommand{Action: wirev2.CopyMove, DX: 8}, func(v *wirev2.DecodedView) {
		if !v.Header().HasSelection {
			t.Fatal("native selection absent")
		}
	})
	run(wirev2.CopyCommand{Action: wirev2.CopyRectangle}, func(v *wirev2.DecodedView) {
		if v.Header().Selection.Mode != "rect" {
			t.Fatal("rectangle selection not preserved")
		}
	})
	run(wirev2.CopyCommand{Action: wirev2.CopyClear}, func(v *wirev2.DecodedView) {
		if v.Header().HasSelection {
			t.Fatal("selection not cleared")
		}
	})
	run(wirev2.CopyCommand{Action: wirev2.CopySelectLine}, func(v *wirev2.DecodedView) {
		if !v.Header().HasSelection || v.Header().Selection.Mode != "line" {
			t.Fatal("native line selection absent")
		}
	})
	run(wirev2.CopyCommand{Action: wirev2.CopyClear}, nil)
	run(wirev2.CopyCommand{Action: wirev2.CopySearch, Search: "COPY_LINE_020"}, func(v *wirev2.DecodedView) {
		if len(v.Highlights()) == 0 || !strings.Contains(copyViewText(v), "COPY_LINE_020") {
			t.Fatal("search did not reach retained history")
		}
	})
	run(wirev2.CopyCommand{Action: wirev2.CopySearch, Search: "界e\u0301🙂", Forward: true}, func(v *wirev2.DecodedView) {
		found := false
		for _, row := range v.Rows() {
			for _, run := range row.Runs {
				if run.HasLink && run.Link == "file:///C:/owned/copy.md" && run.Text == "界e\u0301🙂" {
					found = true
				}
			}
		}
		if !found || len(v.Highlights()) == 0 {
			t.Fatal("Unicode search or explicit link lost")
		}
	})
	run(wirev2.CopyCommand{Action: wirev2.CopySearchNext}, nil)
	run(wirev2.CopyCommand{Action: wirev2.CopySearchPrevious}, nil)
	run(wirev2.CopyCommand{Action: wirev2.CopyPage, Up: true}, nil)
	run(wirev2.CopyCommand{Action: wirev2.CopyPage}, nil)
	run(wirev2.CopyCommand{Action: wirev2.CopyExit}, func(v *wirev2.DecodedView) {
		if v.Header().CopyMode || v.Header().ScrollOffset != 0 {
			t.Fatal("native copy exit did not restore live screen")
		}
	})
	in, e := c.SubmitText(context.Background(), `test "$$" = "$ASD_COPY_PID" && test "$ASD_COPY_TOKEN" = kept && printf '\033[HCOPY_ORIGINAL_SHELL\n'`+"\r")
	if e != nil || in.State != terminal.InputWritten {
		t.Fatal("original shell unusable after copy exit", e)
	}
	waitPublicMarker(t, f, "COPY_ORIGINAL_SHELL")
	t.Log("12 finite copy actions preserved original native identity, selection/search metadata and post-exit input")
}

func TestV2CopyStateResizeAndUnicodeSearchRetainFrozenPaneIdentity(t *testing.T) {
	f := endpointFixture(t)
	copyHistory(t, f)
	c, initial := copyStateClient(t, f)
	copied := copyCommandView(t, c, initial.Header(), wirev2.CopyCommand{Action: wirev2.CopyEnter})
	defer copied.Release()
	resized, e := c.ResizeViewport(context.Background(), 500, 200)
	if e != nil || resized.State != terminal.ViewportApplied {
		t.Fatal("resize in copy failed", e)
	}
	large, e := c.Checkpoint(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer large.Release()
	h := large.Header()
	if !h.CopyMode || h.Scope != initial.Header().Scope || h.Epoch <= copied.Header().Epoch || h.Cols != resized.Cols || h.Rows != resized.Rows {
		t.Fatal("resize lost frozen original pane")
	}
	ackInputClient(t, c, large)
	searched := copyCommandView(t, c, h, wirev2.CopyCommand{Action: wirev2.CopySearch, Search: "界e\u0301🙂", Forward: true})
	if len(searched.Highlights()) == 0 {
		searched.Release()
		t.Fatal("search after native resize lost Unicode history")
	}
	live := copyCommandView(t, c, searched.Header(), wirev2.CopyCommand{Action: wirev2.CopyExit})
	searched.Release()
	if live.Header().CopyMode {
		t.Fatal("copy exit failed after large resize")
	}
	live.Release()
	in, e := c.SubmitText(context.Background(), `test "$$" = "$ASD_COPY_PID" && printf '\033[HCOPY_RESIZE_ORIGINAL\n'`+"\r")
	if e != nil || in.State != terminal.InputWritten {
		t.Fatal("original shell lost after frozen resize", e)
	}
	waitPublicMarker(t, f, "COPY_RESIZE_ORIGINAL")
}
