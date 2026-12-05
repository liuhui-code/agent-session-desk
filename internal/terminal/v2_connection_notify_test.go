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

func TestV2ChangeNotificationWakesConnectionWithoutRefresh(t *testing.T) {
	acked := make(chan struct{})
	core, first := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt|4096, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		q, e := readSyntheticV2(d, r)
		if e != nil || q.Type != "view_ack" {
			return fmt.Errorf("missing custody ACK: %v", e)
		}
		if e = writeSyntheticV2(peer, wirev2.Control, 3, []byte(fmt.Sprintf(`{"schema":1,"type":"view_changed","binding":"%x","view_epoch":1,"seq":1}`, syntheticV2Scope.Binding))); e != nil {
			return e
		}
		q, e = readSyntheticV2(d, r)
		if e != nil || q.Type != "checkpoint" {
			return fmt.Errorf("no event-driven capture: %v", e)
		}
		if e = writeSyntheticV2(peer, wirev2.Control, 4, []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint_result","request_id":%d,"binding":"%x","view_epoch":1,"seq":2}`, q.Request, syntheticV2Scope.Binding))); e != nil {
			return e
		}
		if e = writeSyntheticV2(peer, wirev2.View, 5, syntheticV2View(2, "y")); e != nil {
			return e
		}
		q, e = readSyntheticV2(d, r)
		if e != nil || q.Type != "view_ack" {
			return fmt.Errorf("no next custody ACK: %v", e)
		}
		close(acked)
		return untilSyntheticClose(d, r)
	})
	c, err := terminal.NewPSMuxV2Connection(core, first, "s", "r")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	target := terminal.ViewTarget{SessionID: "s", RunID: "r", Generation: 1}
	if err = c.BindViewTarget(target); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	s, err := c.Next(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Release()
	if err = c.ApplyViewTarget(s, target); err != nil {
		t.Fatal(err)
	}
	next, err := c.Next(ctx) // no Refresh, no input, no polling task
	if err != nil {
		t.Fatal(err)
	}
	defer next.Release()
	if next.RowAt(0).RunAt(0).Text != "y" {
		t.Fatal("notification did not fetch latest complete view")
	}
	waitInputSignal(t, acked)
	c.Close()
}
