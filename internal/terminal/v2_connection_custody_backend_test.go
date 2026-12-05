//go:build !windows

package terminal_test

import (
	"context"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestNativeScreenCustodySurvivesDelayedUIPresentation(t *testing.T) {
	f := endpointFixture(t)
	endpointShellMarker(t, f, `ASD_CUSTODY_PID=$$; printf '\033[2J\033[HCUSTODY_READY\n'`, "CUSTODY_READY")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	socket, err := f.dial(ctx)
	if err != nil {
		t.Fatal(err)
	}
	core, first, err := terminal.OpenPSMuxV2Input(ctx, socket, f.options, wirev2.BaseFeatures|wirev2.InputReceipt)
	if err != nil {
		t.Fatal(err)
	}
	c, err := terminal.NewPSMuxV2Connection(core, first, "owned-s", "owned-r")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	budget := first.ProjectionBudget()
	target := terminal.ViewTarget{SessionID: "owned-s", RunID: "owned-r", Generation: 1}
	if err = c.BindViewTarget(target); err != nil {
		t.Fatal(err)
	}
	s, err := c.Next(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Release()
	// Actual native consumer deadline is 5s. No ApplyViewTarget, UI update or
	// additional terminal input may be needed to retire transport custody.
	timer := time.NewTimer(6 * time.Second)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	case <-timer.C:
	}
	if err = core.Probe(ctx, 19); err != nil {
		t.Fatal("UI delay expired native transport custody", err)
	}
	if err = c.ApplyViewTarget(s, target); err != nil {
		t.Fatal(err)
	}
	if err = c.SendText(ctx, `test "$$" = "$ASD_CUSTODY_PID" && printf '\033[HCUSTODY_SAME_SHELL\n'`); err != nil {
		t.Fatal(err)
	}
	if err = c.SendKey(ctx, "Enter"); err != nil {
		t.Fatal(err)
	}
	if err = c.DrainInputs(ctx); err != nil {
		t.Fatal(err)
	}
	c.Close()
	s.Release()
	waitV2Stopped(t, core)
	if budget.Used() != 0 {
		t.Fatal("custody retained owners after close", budget.Used())
	}
	endpointShellMarker(t, f, `test "$$" = "$ASD_CUSTODY_PID" && printf '\033[HCUSTODY_STILL_ORIGINAL\n'`, "CUSTODY_STILL_ORIGINAL")
	t.Log("6s without UI Apply; real 5s native consumer deadline retired; original shell accepts input; Go owners zero")
}
