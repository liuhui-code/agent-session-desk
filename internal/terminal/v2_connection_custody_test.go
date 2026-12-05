package terminal_test

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

// A complete validated Screen belongs to transport even if Model.Update has
// not run. Custody must not grant the unpresented frame input authority.
func TestV2ScreenCustodyAcknowledgesBeforeUIPresentation(t *testing.T) {
	acked := make(chan struct{})
	core, first := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		q, e := readSyntheticV2(d, r)
		if e != nil || q.Type != "view_ack" {
			return fmt.Errorf("missing custody ACK: %v", e)
		}
		close(acked)
		return untilSyntheticClose(d, r)
	})
	c, err := terminal.NewPSMuxV2Connection(core, first, "s", "r")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	target := terminal.ViewTarget{SessionID: "s", RunID: "r", Generation: 1, DeletionGeneration: 2}
	if err = c.BindViewTarget(target); err != nil {
		t.Fatal(err)
	}
	s, err := c.Next(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Release()
	select {
	case <-acked:
	case <-time.After(300 * time.Millisecond):
		t.Fatal("transport ACK waits for UI presentation")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if err = c.SendText(ctx, "must not send before presentation"); err == nil {
		t.Fatal("transport custody granted terminal input")
	}
	wrong := target
	wrong.DeletionGeneration++
	if err = c.ApplyViewTarget(s, wrong); err == nil {
		t.Fatal("foreign deletion generation presented")
	}
	if err = c.ApplyViewTarget(s, target); err != nil {
		t.Fatal(err)
	}
	if err = c.ApplyViewTarget(s, target); err != nil {
		t.Fatal("duplicate presentation", err)
	}
	c.RevokeViewTarget()
	if err = c.ApplyViewTarget(s, target); err == nil {
		t.Fatal("late presentation revived target")
	}
}
