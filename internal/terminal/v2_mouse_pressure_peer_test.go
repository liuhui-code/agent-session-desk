package terminal_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestMouseReleaseKeepsItsOutboxWhenThirtyInputsAndViewBudgetAreFull(t *testing.T) {
	full := make(chan struct{})
	core, first := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.ProgramMouse, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		ack, e := readSyntheticV2(d, r)
		if e != nil || ack.Type != "view_ack" {
			return fmt.Errorf("no ACK")
		}
		read := func() (inputQuery, string, error) {
			m, e := d.Next(r)
			if e != nil {
				return inputQuery{}, "", e
			}
			var q struct {
				ID    uint64 `json:"request_id"`
				Seq   uint64 `json:"input_seq"`
				Op    string `json:"operation"`
				Mouse struct {
					Action string `json:"action"`
				} `json:"mouse"`
			}
			e = json.Unmarshal(m.Data, &q)
			return inputQuery{ID: q.ID, Seq: q.Seq, Bytes: len(m.Data)}, q.Mouse.Action, e
		}
		press, action, e := read()
		if e != nil || action != "press" {
			return fmt.Errorf("no press: %v", e)
		}
		if e = inputReply(peer, 3, press, "received"); e != nil {
			return e
		}
		if e = inputReply(peer, 4, press, "input_written"); e != nil {
			return e
		}
		total := uint64(press.Bytes)
		if e = inputCredit(peer, 5, 1, total); e != nil {
			return e
		}
		message := uint64(6)
		var pending [31]inputQuery
		for i := 0; i < 30; i++ {
			q, action, e := read()
			if e != nil || action != "" {
				return fmt.Errorf("ordinary input %d: %v", i, e)
			}
			pending[i] = q
			if e = inputReply(peer, message, q, "received"); e != nil {
				return e
			}
			message++
		}
		close(full)
		up, action, e := read()
		if e != nil || action != "release" || up.Seq != 32 {
			return fmt.Errorf("protected release not delivered: %v", e)
		}
		pending[30] = up
		if e = inputReply(peer, message, up, "received"); e != nil {
			return e
		}
		message++
		for _, q := range pending {
			if e = inputReply(peer, message, q, "input_written"); e != nil {
				return e
			}
			message++
			total += uint64(q.Bytes)
		}
		if e = inputCredit(peer, message, 32, total); e != nil {
			return e
		}
		return untilSyntheticClose(d, r)
	})
	defer core.Close()
	budget := first.ProjectionBudget()
	h := first.Header()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if e := core.Acknowledge(ctx, h.Epoch, h.Seq); e != nil {
		t.Fatal(e)
	}
	first.Release()
	if r, e := core.SubmitMouse(ctx, wirev2.MouseCommand{Action: wirev2.MousePress, Button: 0}); e != nil || r.State != terminal.InputWritten {
		t.Fatal(r, e)
	}
	ended := make(chan error, 30)
	for range 30 {
		go func() {
			r, e := core.SubmitText(ctx, "public")
			if e == nil && r.State != terminal.InputWritten {
				e = fmt.Errorf("not written")
			}
			ended <- e
		}()
	}
	waitInputSignal(t, full)
	if _, e := core.SubmitText(ctx, "must refuse"); e == nil {
		t.Fatal("ordinary input borrowed a protected slot")
	}
	left := uint64(wirev2.MaxJSONBudget) - budget.Used()
	var pressure *wirev2.ViewLease
	for overhead := uint64(0); overhead < 256; overhead++ {
		pressure = budget.Reserve(left - overhead)
		if pressure != nil {
			break
		}
	}
	if pressure == nil {
		t.Fatal("could not occupy quota")
	}
	defer pressure.Release()
	if r, e := core.SubmitMouse(ctx, wirev2.MouseCommand{Action: wirev2.MouseRelease, Button: 0}); e != nil || r.State != terminal.InputWritten || !r.CreditReturned {
		t.Fatal("release competed for ordinary/global quota", r, e)
	}
	for range 30 {
		if e := <-ended; e != nil {
			t.Fatal(e)
		}
	}
}
