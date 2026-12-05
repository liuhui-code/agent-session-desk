package terminal_test

import (
	"bufio"
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func hostIntentFixture(t *testing.T, end func(net.Conn, *wirev2.Decoder, *bufio.Reader) error) (*terminal.PSMuxV2Connection, terminal.Screen, *terminal.HostClipboardIntent, terminal.ViewTarget, *wirev2.ViewBudget, *terminal.PSMuxV2View) {
	t.Helper()
	core, first := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt, func(p net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if e := eventSubscriptionPeer(p, d, r); e != nil {
			return e
		}
		if e := writeSyntheticV2(p, wirev2.Event, 4, syntheticEvent(1, 7, "public lifecycle")); e != nil {
			return e
		}
		return end(p, d, r)
	})
	budget := first.ProjectionBudget()
	c, e := terminal.NewPSMuxV2Connection(core, first, "s", "r")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { c.Close() })
	target := terminal.ViewTarget{SessionID: "s", RunID: "r", Generation: 2, DeletionGeneration: 3}
	if e = c.BindViewTarget(target); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	s, e := c.Next(ctx)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(s.Release)
	if e = c.ApplyViewTarget(s, target); e != nil {
		t.Fatal(e)
	}
	intent, e := c.NextHostClipboard(ctx)
	if e != nil {
		t.Fatal(e)
	}
	return c, s, intent, target, budget, core
}
func hostReceiptsOnly(d *wirev2.Decoder, r *bufio.Reader) error {
	for _, want := range []string{"event_received", "event_consumed"} {
		kind, seq, e := readEventControl(d, r)
		if e != nil {
			return e
		}
		if kind != want || seq != 1 {
			return errors.New("unexpected host receipt")
		}
	}
	return untilSyntheticClose(d, r)
}
func TestHostIntentChecksAllIdentityFieldsAndClaimsOnlyOnce(t *testing.T) {
	c, _, i, target, _, _ := hostIntentFixture(t, func(_ net.Conn, d *wirev2.Decoder, r *bufio.Reader) error { return hostReceiptsOnly(d, r) })
	for _, mutate := range []func(*terminal.ViewTarget){func(t *terminal.ViewTarget) { t.SessionID = "other" }, func(t *terminal.ViewTarget) { t.RunID = "other" }, func(t *terminal.ViewTarget) { t.Generation++ }, func(t *terminal.ViewTarget) { t.DeletionGeneration++ }} {
		bad := target
		mutate(&bad)
		if _, e := i.Claim(bad); e == nil {
			t.Fatal("wrong identity claimed")
		}
	}
	if text, e := i.Claim(target); e != nil || text != "public lifecycle" {
		t.Fatal("claim", e)
	}
	if _, e := i.Claim(target); e == nil {
		t.Fatal("double host invocation permitted")
	}
	ctx, stop := context.WithTimeout(context.Background(), time.Second)
	defer stop()
	if e := i.Complete(ctx, terminal.EventRequestSent); e != nil {
		t.Fatal(e)
	}
	if e := i.Complete(ctx, terminal.EventRequestSent); e != nil {
		t.Fatal("same completion not idempotent", e)
	}
	if e := i.Complete(ctx, terminal.EventFailed); e == nil {
		t.Fatal("changed effect outcome")
	}
	c.Close()
}
func TestClaimedIntentKeepsOutputOwnerUntilRealAttemptEnds(t *testing.T) {
	received := make(chan struct{})
	c, s, i, target, budget, core := hostIntentFixture(t, func(_ net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		kind, _, e := readEventControl(d, r)
		if e != nil {
			return e
		}
		if kind != "event_received" {
			return errors.New("missing receive")
		}
		close(received)
		return untilSyntheticClose(d, r)
	})
	if _, e := i.Claim(target); e != nil {
		t.Fatal(e)
	}
	lease, e := i.ReserveHostOutput(4096)
	if e != nil {
		t.Fatal(e)
	}
	<-received
	c.Close()
	s.Release()
	waitV2Stopped(t, core)
	if budget.Used() <= 4096 {
		t.Fatal("claimed payload retired before host Write ended", budget.Used())
	}
	if e = i.Complete(context.Background(), terminal.EventFailed); e == nil {
		t.Fatal("closed binding completion claimed delivered receipt")
	}
	lease.Release()
	if budget.Used() != 0 {
		t.Fatal("ended host owner leaked", budget.Used())
	}
}
