package terminal_test

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"net"
	"testing"
	"time"
)

func TestV2NotifiedConnectionDoesNotCaptureForInputReceiptAlone(t *testing.T) {
	core, first := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.ViewNotify, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		q, e := readSyntheticV2(d, r)
		if e != nil || q.Type != "view_ack" {
			return fmt.Errorf("no initial ACK: %v", e)
		}
		input, e := readInputQuery(d, r)
		if e != nil {
			return e
		}
		if e = inputReply(peer, 3, input, "received"); e != nil {
			return e
		}
		if e = inputReply(peer, 4, input, "input_written"); e != nil {
			return e
		}
		if e = inputCredit(peer, 5, input.Seq, uint64(input.Bytes)); e != nil {
			return e
		}
		q, e = readSyntheticV2(d, r)
		if e != nil {
			return e
		}
		if q.Type != "ping" {
			return fmt.Errorf("native receipt alone requested a %s without visible change", q.Type)
		}
		if e = writeSyntheticV2(peer, wirev2.Control, 6, []byte(fmt.Sprintf(`{"schema":1,"type":"pong","request_id":%d,"nonce":%d,"binding":"%x"}`, q.Request, q.Nonce, syntheticV2Scope.Binding))); e != nil {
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
	s, e := c.Next(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Release()
	if e = c.ApplyViewTarget(s, target); e != nil {
		t.Fatal(e)
	}
	if e = c.SendKey(context.Background(), "Enter"); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	next, e := c.Next(ctx)
	next.Release()
	cancel()
	if !errors.Is(e, context.DeadlineExceeded) {
		t.Fatal("written input manufactured a screen update", e)
	}
	ctx, cancel = context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if e = core.Probe(ctx, 73); e != nil {
		t.Fatal("no-output input damaged idle binding", e)
	}
	c.Close()
}
