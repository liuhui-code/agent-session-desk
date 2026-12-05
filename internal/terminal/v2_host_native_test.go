//go:build !windows

package terminal_test

import (
	"context"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/hostclipboard"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestNativeIntentConnectionUsesObservedHostWriteWithoutChangingShell(t *testing.T) {
	f := endpointFixture(t)
	endpointShellMarker(t, f, `ASD_HOST_PID=$$; ASD_HOST_TOKEN=kept; printf '\033[2J\033[HHOST_READY\n'`, "HOST_READY")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	socket, e := f.dial(ctx)
	if e != nil {
		t.Fatal(e)
	}
	core, first, e := terminal.OpenPSMuxV2Input(ctx, socket, f.options, wirev2.BaseFeatures|wirev2.InputReceipt)
	if e != nil {
		t.Fatal(e)
	}
	budget := first.ProjectionBudget()
	c, e := terminal.NewPSMuxV2Connection(core, first, "owned-session", "owned-run")
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	target := terminal.ViewTarget{SessionID: "owned-session", RunID: "owned-run", Generation: 1}
	if e = c.BindViewTarget(target); e != nil {
		t.Fatal(e)
	}
	screen, e := c.Next(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer screen.Release()
	if e = c.ApplyViewTarget(screen, target); e != nil {
		t.Fatal(e)
	}
	// Exercise the adapter's normal ACK fence via a real empty shell Enter.
	if e = c.SendKey(ctx, "Enter"); e != nil {
		t.Fatal(e)
	}
	if enabled, e := core.SubscribeProgramClipboard(ctx); e != nil || !enabled {
		t.Fatal(e)
	}
	eventShellCommand(t, f, "printf '"+eventOSC("public native host 界")+"'")
	intent, e := c.NextHostClipboard(ctx)
	if e != nil {
		t.Fatal(e)
	}
	text, e := intent.Claim(target)
	if e != nil || text != "public native host 界" {
		t.Fatal("native claim", e)
	}
	lease, e := intent.ReserveHostOutput(hostclipboard.OutputCost(len(text)))
	if e != nil {
		t.Fatal(e)
	}
	// Owned memory sink only: never a real OS clipboard or user's terminal.
	out := hostclipboard.NewOutput(discardHostOutput{})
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
	c.Close()
	screen.Release()
	deadline := time.Now().Add(time.Second)
	for budget.Used() != 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if budget.Used() != 0 {
		t.Fatal("native closed host owner retained", budget.Used())
	}
	endpointShellMarker(t, f, `test "$$" = "$ASD_HOST_PID" && printf '\033[HHOST_AFTER_%s\n' "$ASD_HOST_TOKEN"`, "HOST_AFTER_kept")
	t.Log("native live parser -> scoped Connection -> observed substitute Write -> consumed; original shell identity preserved; no OS clipboard")
}

type discardHostOutput struct{}

func (discardHostOutput) Write(p []byte) (int, error) { return len(p), nil }
