//go:build !windows

package terminal_test

import (
	"context"
	"errors"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"testing"
	"time"
)

func TestNativeCopyFreshViewCannotReauthorizePeerReplacedGesture(t *testing.T) {
	f, receipt := copySpyFixture(t, false)
	copyHistory(t, f)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	socket, e := f.dial(ctx)
	if e != nil {
		t.Fatal(e)
	}
	c, first, e := terminal.OpenPSMuxV2CopyPointer(ctx, socket, f.options, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.CopyState|wirev2.CopyInteraction|wirev2.CopyPointer)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	defer first.Release()
	enableEventClient(t, c, first)
	v := copyCommandView(t, c, first.Header(), wirev2.CopyCommand{Action: wirev2.CopyEnter})
	defer func() { v.Release() }()
	refresh := func() {
		next, e := c.Checkpoint(ctx)
		if e != nil {
			t.Fatal(e)
		}
		v.Release()
		v = next
		ackInputClient(t, c, v)
	}
	for _, a := range []wirev2.CopyCommand{{Action: wirev2.CopyPointerDown, X: 0, Y: 1}, {Action: wirev2.CopyPointerDrag, X: 10, Y: 1}} {
		r, e := c.CopyPointerCommand(ctx, a)
		if e != nil || r.State != terminal.CommandApplied {
			t.Fatal("original pointer", e)
		}
		refresh()
	}
	selection := v.Header().Selection
	f.command("send-keys", "-t", f.options.Session, "-X", "cursor-right")
	f.command("send-keys", "-t", f.options.Session, "-X", "cursor-left")
	refresh() // A new legitimate view is not a new authority for the old gesture.
	if !v.Header().HasSelection || v.Header().Selection != selection {
		t.Fatal("fixture did not restore equal visible selection")
	}
	r, e := c.CopyPointerCommand(ctx, wirev2.CopyCommand{Action: wirev2.CopyPointerUp, X: 10, Y: 1})
	if e != nil || r.State != terminal.CommandRejected || r.Reason != "mode-stale" || !r.CreditReturned {
		t.Fatal("new view reauthorized old native gesture", r, e)
	}
	short, stop := context.WithTimeout(ctx, 30*time.Millisecond)
	event, eventErr := c.NextEvent(short)
	stop()
	if event != nil {
		event.Release()
		t.Fatal("stale release published a yank")
	}
	if !errors.Is(eventErr, context.DeadlineExceeded) {
		t.Fatal("known stale release ended original stream", eventErr)
	}
	refresh()
	next := copyCommandView(t, c, v.Header(), wirev2.CopyCommand{Action: wirev2.CopyExit})
	v.Release()
	v = next
	if spyCount(t, receipt) != 1 {
		t.Fatal("stale release leaked host side effect")
	}
	endpointShellMarker(t, f, `test "$$" = "$ASD_COPY_SCOPE_PID" && printf 'COPY_GESTURE_SCOPE_KEPT\n'`, "COPY_GESTURE_SCOPE_KEPT")
}
