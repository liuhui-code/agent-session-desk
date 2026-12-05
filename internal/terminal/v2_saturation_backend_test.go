//go:build !windows

package terminal_test

import (
	"context"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func saturationClient(t *testing.T, f writerFixture, ctx context.Context) (*terminal.PSMuxV2View, *wirev2.DecodedView) {
	t.Helper()
	conn, e := f.dial(ctx)
	if e != nil {
		t.Fatal(e)
	}
	c, v, e := terminal.OpenPSMuxV2Input(ctx, conn, f.options, wirev2.BaseFeatures|wirev2.InputReceipt)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { c.Close(); v.Release() })
	ackInputClient(t, c, v)
	return c, v
}

func TestV2ActualEndpointNinetyHeldOwnersPreserveAllProgressClasses(t *testing.T) {
	f := endpointFixture(t)
	endpointShellMarker(t, f, `ASD_SAT_PID=$$; ASD_SAT_TOKEN=kept; printf '\033[2J\033[HSAT_READY\n'`, "SAT_READY")
	ctx, stop := context.WithTimeout(context.Background(), 35*time.Second)
	defer stop()
	c, first := saturationClient(t, f, ctx)
	budget := first.ProjectionBudget()
	if yes, e := c.SubscribeProgramClipboard(ctx); e != nil || !yes {
		t.Fatal("subscribe", e)
	}
	first.Release()
	var held []func() error
	defer func() {
		for _, finish := range held {
			_ = finish()
		}
	}()
	for i := 1; i <= 59; i++ {
		finish, e := terminal.HoldV2ProbeForTest(ctx, c, uint64(i))
		if e != nil {
			t.Fatal("hold control", i, e)
		}
		held = append(held, finish)
	}
	for i := 0; i < 30; i++ {
		finish, e := terminal.HoldV2InputForTest(ctx, c, " ")
		if e != nil {
			t.Fatal("hold input", i, e)
		}
		held = append(held, finish)
	}
	v, finish, e := terminal.HoldV2CheckpointForTest(ctx, c)
	if e != nil {
		t.Fatal("hold view", e)
	}
	held = append(held, finish)
	defer v.Release()
	h := v.Header()
	if len(v.Rows()) != int(h.Rows) {
		t.Fatal("view not fully inspectable")
	}
	controls, inputs, total, bytes := terminal.V2OwnerStatsForTest(c)
	if controls != 60 || inputs != 30 || total != 90 || bytes > wirev2.MaxJSONBudget {
		t.Fatal("saturation envelope", controls, inputs, total, bytes)
	}
	if e = c.Probe(ctx, 9999); e == nil {
		t.Fatal("91st ordinary control admitted")
	}
	if r, err := c.SubmitText(ctx, "must-not-send"); err == nil || r.State != terminal.InputNotSent {
		t.Fatal("31st ordinary input admitted")
	}
	if e = c.Acknowledge(ctx, h.Epoch, h.Seq); e != nil {
		t.Fatal("reserved view ACK", e)
	}
	// Public synthetic OSC52 only. This path performs no host clipboard action.
	eventShellCommand(t, f, "printf '"+eventOSC("public saturation intent")+"'")
	ev, e := c.NextEvent(ctx)
	if e != nil {
		t.Fatal("reserved received receipt", e)
	}
	if ev.Header().Scope != h.Scope {
		ev.Release()
		t.Fatal("event scope changed")
	}
	if e = c.ConsumeEvent(ctx, ev, terminal.EventRejected); e != nil {
		ev.Release()
		t.Fatal("reserved consumed receipt", e)
	}
	ev.Release()
	evidence := c.ControlHealth().Responses
	deadline := time.NewTimer(12 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for c.ControlHealth().Responses == evidence {
		select {
		case <-deadline.C:
			t.Fatal("automatic reserved health did not progress")
		case <-tick.C:
		}
	}
	controls, inputs, total, bytes = terminal.V2OwnerStatsForTest(c)
	if controls < 60 || inputs != 30 || total < 90 || total > 91 || bytes > wirev2.MaxJSONBudget {
		t.Fatal("held result lost or bounds exceeded", controls, inputs, total, bytes)
	}
	fast, other := saturationClient(t, f, ctx)
	defer fast.Close()
	defer other.Release()
	if e = fast.Probe(ctx, 888); e != nil {
		t.Fatal("held client blocked same-pane peer", e)
	}
	for _, finish := range held {
		if e = finish(); e != nil {
			t.Fatal("original result", e)
		}
	}
	held = nil
	r, e := c.SubmitText(ctx, `test "$$" = "$ASD_SAT_PID" && test "$ASD_SAT_TOKEN" = kept && printf '\033[HSAT_ORIGINAL\n'`+"\r")
	if e != nil || r.State != terminal.InputWritten {
		t.Fatal("original shell after release", e)
	}
	waitPublicMarker(t, f, "SAT_ORIGINAL")
	v.Release()
	other.Release()
	fast.Close()
	c.Close()
	if budget.Used() != 0 {
		t.Fatal("original owners did not retire", budget.Used())
	}
	if ctx.Err() != nil {
		t.Fatal(ctx.Err())
	}
	t.Logf("held control=60 input=30; reserved applied ACK, event custody/consumption, actual idle health and peer progressed; quota_peak_observed=%d", bytes)
}
