//go:build !windows

package terminal_test

import (
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"testing"
	"time"
)

func TestNativeClipboardOffKeepsCopyNavigationSearchAndGestureWithoutHostYank(t *testing.T) {
	f, receipt := copySpyFixture(t, false)
	copyHistory(t, f)
	f.command("set-option", "-t", f.options.Session, "set-clipboard", "off")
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
	ackInputClient(t, c, first)
	if enabled, e := c.SubscribeProgramClipboard(ctx); e != nil || enabled {
		t.Fatal("off policy granted host subscription", e)
	}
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
	for _, command := range []wirev2.CopyCommand{{Action: wirev2.CopyKey, Text: "Down"}, {Action: wirev2.CopyText, Text: "/"}, {Action: wirev2.CopyKey, Text: "Escape"}} {
		r, e := c.CopyStateCommand(ctx, command)
		if e != nil || r.State != terminal.CommandApplied || !r.CreditReturned {
			t.Fatal("off policy blocked local copy input", r, e)
		}
		refresh()
	}
	for _, command := range []wirev2.CopyCommand{{Action: wirev2.CopyPointerDown, X: 0, Y: 1}, {Action: wirev2.CopyPointerDrag, X: 7, Y: 1}, {Action: wirev2.CopyPointerUp, X: 7, Y: 1}} {
		r, e := c.CopyPointerCommand(ctx, command)
		if e != nil || r.State != terminal.CommandApplied || !r.CreditReturned {
			t.Fatal("off policy blocked local pointer", r, e)
		}
		refresh()
	}
	if v.Header().CopyMode || spyCount(t, receipt) != 1 {
		t.Fatal("local release leaked native host effect or failed to finish")
	}
	if len(f.command("show-buffer", "-t", f.options.Session)) == 0 {
		t.Fatal("off policy lost native local copy buffer")
	}
	f.command("set-option", "-t", f.options.Session, "set-clipboard", "on")
	refresh()
	h := v.Header()
	v.Release()
	v = copyCommandView(t, c, h, wirev2.CopyCommand{Action: wirev2.CopyEnter})
	r, e := c.CopyStateCommand(ctx, wirev2.CopyCommand{Action: wirev2.CopyKey, Text: "Down"})
	if e != nil || r.State != terminal.CommandRejected || r.Reason != "mode-refused" {
		t.Fatal("enabled clipboard without subscription gained effect route", r, e)
	}
	refresh()
	h = v.Header()
	v.Release()
	v = copyCommandView(t, c, h, wirev2.CopyCommand{Action: wirev2.CopyExit})
	endpointShellMarker(t, f, `test "$$" = "$ASD_COPY_SCOPE_PID" && printf 'COPY_POLICY_ORIGINAL_SHELL\n'`, "COPY_POLICY_ORIGINAL_SHELL")
}

func TestNativeClipboardOffConnectionKeepsRunButCannotGrantHostOrDeletedInput(t *testing.T) {
	f, receipt := copySpyFixture(t, false)
	copyHistory(t, f)
	f.command("set-option", "-t", f.options.Session, "set-clipboard", "off")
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
	c, e := terminal.NewPSMuxV2Connection(core, first, "owned-policy-session", "owned-policy-run")
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	target := terminal.ViewTarget{SessionID: "owned-policy-session", RunID: "owned-policy-run", Generation: 3, DeletionGeneration: 7}
	if e = c.BindViewTarget(target); e != nil {
		t.Fatal(e)
	}
	if e = c.EnableHostClipboard(target); e != nil {
		t.Fatal(e)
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
	if e = c.SendKey(ctx, "Down"); e != nil {
		t.Fatal("negative policy subscription blocked connection input", e)
	}
	apply()
	for _, a := range []struct {
		name string
		x    int
	}{{"down", 0}, {"drag", 7}, {"up", 7}} {
		if e = c.Pointer(ctx, a.name, a.x, 1); e != nil {
			t.Fatal("connection local gesture", a.name, e)
		}
		apply()
	}
	if c.HostClipboardReadReady() || spyCount(t, receipt) != 1 {
		t.Fatal("off policy gained host route")
	}
	if intent, e := c.NextHostClipboard(ctx); intent != nil || e == nil {
		t.Fatal("off policy produced host intent", e)
	}
	c.RevokeViewTarget()
	if c.SendKey(ctx, "Enter") == nil || c.CancelCopyPointer(ctx) == nil {
		t.Fatal("local-only policy bypassed revoked Run")
	}
	c.Close()
	screen.Release()
	waitV2Stopped(t, core)
	if budget.Used() != 0 {
		t.Fatal("local-only copy retained Go owners", budget.Used())
	}
	endpointShellMarker(t, f, `test "$$" = "$ASD_COPY_SCOPE_PID" && printf 'COPY_POLICY_CONNECTION_ORIGINAL\n'`, "COPY_POLICY_CONNECTION_ORIGINAL")
}

func TestNativeClipboardPolicyABACannotReauthorizeOriginalGesture(t *testing.T) {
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
	for _, a := range []wirev2.CopyCommand{{Action: wirev2.CopyPointerDown, X: 0, Y: 1}, {Action: wirev2.CopyPointerDrag, X: 7, Y: 1}} {
		r, e := c.CopyPointerCommand(ctx, a)
		if e != nil || r.State != terminal.CommandApplied {
			t.Fatal(e)
		}
		refresh()
	}
	selection := v.Header().Selection
	f.command("set-option", "-t", f.options.Session, "set-clipboard", "off")
	f.command("set-option", "-t", f.options.Session, "set-clipboard", "on")
	refresh()
	if v.Header().Selection != selection {
		t.Fatal("fixture failed to keep equal visible selection")
	}
	r, e := c.CopyPointerCommand(ctx, wirev2.CopyCommand{Action: wirev2.CopyPointerUp, X: 7, Y: 1})
	if e != nil || r.State != terminal.CommandRejected || r.Reason != "mode-stale" || !r.CreditReturned {
		t.Fatal("policy ABA restored revoked gesture", r, e)
	}
	if spyCount(t, receipt) != 1 {
		t.Fatal("policy revocation leaked clipboard effect")
	}
	refresh()
	h := v.Header()
	v.Release()
	v = copyCommandView(t, c, h, wirev2.CopyCommand{Action: wirev2.CopyExit})
	endpointShellMarker(t, f, `test "$$" = "$ASD_COPY_SCOPE_PID" && printf 'COPY_POLICY_ABA_ORIGINAL\n'`, "COPY_POLICY_ABA_ORIGINAL")
}
