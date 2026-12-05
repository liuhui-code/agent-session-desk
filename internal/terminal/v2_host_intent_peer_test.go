package terminal_test

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestUnclaimedHostIntentLosesPermissionAndStorageOnRevocation(t *testing.T) {
	core, first := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if e := eventSubscriptionPeer(peer, d, r); e != nil {
			return e
		}
		if e := writeSyntheticV2(peer, wirev2.Event, 4, syntheticEvent(1, 7, "public scoped intent")); e != nil {
			return e
		}
		return untilSyntheticClose(d, r)
	})
	budget := first.ProjectionBudget()
	c, e := terminal.NewPSMuxV2Connection(core, first, "s", "r")
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	target := terminal.ViewTarget{SessionID: "s", RunID: "r", Generation: 3, DeletionGeneration: 2}
	if e = c.BindViewTarget(target); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	screen, e := c.Next(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer screen.Release()
	if e = c.ApplyViewTarget(screen, target); e != nil {
		t.Fatal(e)
	}
	intent, e := c.NextHostClipboard(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if intent.Target() != target {
		t.Fatal("intent did not bind exact local Run/generation")
	}
	if strings.Contains(fmt.Sprintf("%v %#v", intent, intent), "public scoped intent") {
		t.Fatal("diagnostic leaked payload")
	}
	c.RevokeViewTarget()
	if _, e = intent.Claim(target); e == nil {
		t.Fatal("revoked old intent retained a host permission")
	}
	screen.Release()
	waitV2Stopped(t, core)
	if budget.Used() != 0 {
		t.Fatal("unclaimed intent retained budget after binding ended", budget.Used())
	}
}
