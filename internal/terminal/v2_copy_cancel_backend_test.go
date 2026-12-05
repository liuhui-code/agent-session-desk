//go:build !windows

package terminal_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestNativeCopyCancelRetiresOnlyOriginalGestureWithoutYank(t *testing.T) {
	f, receipt := copySpyFixture(t, false)
	endpointShellMarker(t, f, `printf '\033[2J\033[HCOPY_CANCEL_PUBLIC_LINE\nCOPY_CANCEL_READY\n'`, "COPY_CANCEL_READY")
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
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
	// More than the source's 64 slots: cancellation must retire the future event,
	// not merely drop Go's handle or wait for a later unrelated command/close.
	for i := 0; i < 66; i++ {
		for _, command := range []wirev2.CopyCommand{{Action: wirev2.CopyPointerDown, X: 0, Y: 0}, {Action: wirev2.CopyPointerDrag, X: 7, Y: 0}, {Action: wirev2.CopyPointerCancel}} {
			if i == 0 && command.Action == wirev2.CopyPointerCancel {
				f.command("send-keys", "-t", f.options.Session, "-X", "cursor-right")
				f.command("send-keys", "-t", f.options.Session, "-X", "cursor-left")
				next, e := c.Checkpoint(ctx)
				if e != nil {
					t.Fatal(e)
				}
				v.Release()
				v = next
				ackInputClient(t, c, v)
			}
			before := v.Header()
			r, e := c.CopyPointerCommand(ctx, command)
			if e != nil || r.State != terminal.CommandApplied {
				t.Fatalf("gesture %d action %v result %v: %v", i, command.Action, r.State, e)
			}
			next, e := c.Checkpoint(ctx)
			if e != nil {
				t.Fatal(e)
			}
			if !next.Header().CopyMode || next.Header().Scope != first.Header().Scope {
				t.Fatal("cancel changed copy mode or identity")
			}
			after := next.Header()
			if command.Action == wirev2.CopyPointerCancel && (before.HasSelection != after.HasSelection || before.Selection != after.Selection || before.CopyCursor != after.CopyCursor || before.ScrollOffset != after.ScrollOffset) {
				t.Fatal("cancel altered shared copy view")
			}
			v.Release()
			v = next
			ackInputClient(t, c, v)
		}
	}
	short, stop := context.WithTimeout(ctx, 30*time.Millisecond)
	defer stop()
	if event, e := c.NextEvent(short); !errors.Is(e, context.DeadlineExceeded) {
		if event != nil {
			event.Release()
		}
		t.Fatal("cancel produced an event", e)
	}
	if spyCount(t, receipt) != 1 {
		t.Fatal("cancel leaked host clipboard effect")
	}
	if r, e := c.CopyPointerCommand(ctx, wirev2.CopyCommand{Action: wirev2.CopyPointerUp}); e == nil || r.State != terminal.CommandNotSent {
		t.Fatal("cancelled gesture retained release authority")
	}
	h := v.Header()
	v.Release()
	v = copyCommandView(t, c, h, wirev2.CopyCommand{Action: wirev2.CopyExit})
	endpointShellMarker(t, f, `test "$$" = "$ASD_COPY_SCOPE_PID" && printf 'COPY_CANCEL_ORIGINAL_SHELL\n'`, "COPY_CANCEL_ORIGINAL_SHELL")
}
