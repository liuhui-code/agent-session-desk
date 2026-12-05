//go:build !windows

package terminal_test

import (
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/hostclipboard"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"testing"
	"time"
)

func TestNativeCopyPointerKeepsOriginalGestureAndReliableYank(t *testing.T) {
	t.Run("existing-copy", func(t *testing.T) { nativeCopyPointerReliableYank(t, false) })
	t.Run("live-drag-begin", func(t *testing.T) { nativeCopyPointerReliableYank(t, true) })
}

func nativeCopyPointerReliableYank(t *testing.T, live bool) {
	f, receipt := copySpyFixture(t, false)
	endpointShellMarker(t, f, `printf '\033[2J\033[HCOPY_POINTER_PUBLIC_LINE\nSECOND_PUBLIC_LINE\nCOPY_POINTER_READY\n'`, "COPY_POINTER_READY")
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
	commands := []wirev2.CopyCommand{
		{Action: wirev2.CopyPointerDown, X: 0, Y: 1},
		{Action: wirev2.CopyPointerDrag, X: 10, Y: 1},
		{Action: wirev2.CopyPointerUp, X: 10, Y: 1},
	}
	var v *wirev2.DecodedView
	if live {
		if !first.Retain() {
			t.Fatal("initial owner ended")
		}
		v = first
		commands = []wirev2.CopyCommand{{Action: wirev2.CopyDragBegin, DX: 0, DY: 1, X: 10, Y: 1}, {Action: wirev2.CopyPointerUp, X: 10, Y: 1}}
	} else {
		v = copyCommandView(t, c, first.Header(), wirev2.CopyCommand{Action: wirev2.CopyEnter})
	}
	defer func() { v.Release() }()
	var releaseRequest uint64
	for _, command := range commands {
		r, e := c.CopyPointerCommand(ctx, command)
		if e != nil || r.State != terminal.CommandApplied || !r.CreditReturned {
			t.Fatalf("pointer action %v state %v err %v", command.Action, r.State, e)
		}
		releaseRequest = r.RequestID
		next, e := c.Checkpoint(ctx)
		if e != nil {
			t.Fatal(e)
		}
		if next.Header().Scope != first.Header().Scope {
			t.Fatal("pointer rebound original pane")
		}
		v.Release()
		v = next
		ackInputClient(t, c, v)
	}
	if v.Header().CopyMode {
		t.Fatal("real release did not finish native selection")
	}
	event, e := c.NextEvent(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer event.Release()
	if event.Header().Source != "user_yank" || event.Header().RequestID != releaseRequest || event.Text() != "SECOND_PUBL" {
		t.Fatal("release did not keep yank origin")
	}
	if e = c.ConsumeEvent(ctx, event, terminal.EventRejected); e != nil {
		t.Fatal(e)
	}
	if spyCount(t, receipt) != 1 {
		t.Fatal("pointer leaked native clipboard side effect")
	}
}

func TestNativeCopyPointerConnectionBindsRunAndObservesOneHostWrite(t *testing.T) {
	f, receipt := copySpyFixture(t, false)
	endpointShellMarker(t, f, `printf '\033[2J\033[HCOPY_POINTER_PUBLIC_LINE\nSECOND_PUBLIC_LINE\nCOPY_POINTER_READY\n'`, "COPY_POINTER_READY")
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	socket, e := f.dial(ctx)
	if e != nil {
		t.Fatal(e)
	}
	core, first, e := terminal.OpenPSMuxV2CopyPointer(ctx, socket, f.options, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.CopyState|wirev2.CopyInteraction|wirev2.CopyPointer)
	if e != nil {
		t.Fatal(e)
	}
	budget := first.ProjectionBudget()
	c, e := terminal.NewPSMuxV2Connection(core, first, "owned-copy-session", "owned-copy-run")
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	target := terminal.ViewTarget{SessionID: "owned-copy-session", RunID: "owned-copy-run", Generation: 3, DeletionGeneration: 7}
	if e = c.BindViewTarget(target); e != nil {
		t.Fatal(e)
	}
	if c.CopyPointerAvailable() {
		t.Fatal("pointer granted without host consumer")
	}
	if e = c.EnableHostClipboard(target); e != nil {
		t.Fatal(e)
	}
	if !c.CopyPointerAvailable() {
		t.Fatal("negotiated pointer missing")
	}
	var screen terminal.Screen
	defer func() { screen.Release() }()
	apply := func() {
		next, e := c.Next(ctx)
		if e != nil {
			t.Fatal(e)
		}
		screen.Release()
		screen = next
		if e = c.ApplyViewTarget(screen, target); e != nil {
			t.Fatal(e)
		}
	}
	apply()
	if e = c.EnterCopyMode(ctx); e != nil {
		t.Fatal(e)
	}
	apply()
	for _, a := range []struct {
		action string
		x      int
	}{{"down", 0}, {"drag", 10}, {"up", 10}} {
		if e = c.Pointer(ctx, a.action, a.x, 1); e != nil {
			t.Fatal(a.action, e)
		}
		apply()
	}
	intent, e := c.NextHostClipboard(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if intent.Target() != target {
		t.Fatal("yank changed local Run/generation")
	}
	text, e := intent.Claim(target)
	if e != nil || text != "SECOND_PUBL" {
		t.Fatal("wrong native selection or host permission", e)
	}
	if _, e = intent.Claim(target); e == nil {
		t.Fatal("same yank claimed twice")
	}
	lease, e := intent.ReserveHostOutput(hostclipboard.OutputCost(len(text)))
	if e != nil {
		t.Fatal(e)
	}
	sink := new(copyPointerHostSink)
	out := hostclipboard.NewOutput(sink)
	ticket, e := out.Prepare(text)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = out.Write([]byte(ticket.Sequence())); e != nil {
		t.Fatal(e)
	}
	if e = ticket.Wait(); e != nil {
		t.Fatal(e)
	}
	if e = intent.Complete(ctx, terminal.EventRequestSent); e != nil {
		t.Fatal(e)
	}
	lease.Release()
	out.Close()
	if sink.writes != 1 || spyCount(t, receipt) != 1 {
		t.Fatal("duplicate host attempt or native clipboard outlet")
	}
	c.RevokeViewTarget()
	if c.Pointer(ctx, "up", 10, 1) == nil {
		t.Fatal("deleted/old generation retained pointer path")
	}
	screen.Release()
	waitV2Stopped(t, core)
	if budget.Used() != 0 {
		t.Fatal("pointer/host owner retained after shutdown", budget.Used())
	}
	endpointShellMarker(t, f, `test "$$" = "$ASD_COPY_SCOPE_PID" && printf 'COPY_POINTER_ORIGINAL_SHELL\n'`, "COPY_POINTER_ORIGINAL_SHELL")
	t.Log("actual Main/copy -> original Run -> one observed substitute host Write; source process retained; no OS clipboard")
}

type copyPointerHostSink struct{ writes int }

func (s *copyPointerHostSink) Write(p []byte) (int, error) { s.writes++; return len(p), nil }
