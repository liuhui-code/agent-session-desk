package terminal_test

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestV2PreAdmissionViewWaitTimeoutIsNotSentAndDoesNotKillBinding(t *testing.T) {
	core, first := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if _, e := readResyncCommand(d, r, "view_ack"); e != nil {
			return e
		}
		q, e := readInputQuery(d, r)
		if e != nil {
			return e
		}
		if q.Seq != 1 {
			return fmt.Errorf("unadmitted wait consumed input sequence")
		}
		if e = inputReply(peer, 3, q, "received"); e != nil {
			return e
		}
		if e = inputReply(peer, 4, q, "input_written"); e != nil {
			return e
		}
		if e = inputCredit(peer, 5, q.Seq, uint64(q.Bytes)); e != nil {
			return e
		}
		return untilSyntheticClose(d, r)
	})
	c, e := terminal.NewPSMuxV2Connection(core, first, "s", "r")
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	target := terminal.ViewTarget{SessionID: "s", RunID: "r", Generation: 1}
	if e = c.BindViewTarget(target); e != nil {
		t.Fatal(e)
	}
	screen, e := c.Next(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer screen.Release()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	e = c.SendText(ctx, "not accepted")
	if !errors.Is(e, terminal.ErrInputNotSent) || !errors.Is(e, context.DeadlineExceeded) || core.ControlHealth().State == "failed" {
		t.Fatal("pre-admission timeout became stream failure", e)
	}
	if e = c.ApplyViewTarget(screen, target); e != nil {
		t.Fatal(e)
	}
	if e = c.SendText(context.Background(), "once after apply"); e != nil {
		t.Fatal(e)
	}
}
