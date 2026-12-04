package terminal_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestV2ViewportUsesInputCreditAndRequiresFreshCheckpoint(t *testing.T) {
	c, v := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.Viewport, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if q, e := readSyntheticV2(d, r); e != nil || q.Type != "view_ack" {
			return fmt.Errorf("missing baseline ACK")
		}
		m, e := d.Next(r)
		if e != nil {
			return e
		}
		var q struct {
			inputQuery
			Operation  string
			Cols, Rows uint16
			Epoch      uint64 `json:"view_epoch"`
			View       uint64 `json:"view_seq"`
		}
		if m.Kind != wirev2.Input || json.Unmarshal(m.Data, &q) != nil || q.Operation != "resize" || q.Cols != 3 || q.Rows != 1 || q.Epoch != 1 || q.View != 1 {
			return fmt.Errorf("wrong resize encoding")
		}
		q.Bytes = len(m.Data)
		out := []byte(fmt.Sprintf(`{"schema":1,"type":"viewport_result","request_id":%d,"input_seq":%d,"binding":"%x","cols":2,"rows":1,"native_calls":1}`, q.ID, q.Seq, syntheticV2Scope.Binding))
		if e = writeSyntheticV2(peer, wirev2.Control, 3, out); e != nil {
			return e
		}
		if e = inputCredit(peer, 4, q.Seq, uint64(q.Bytes)); e != nil {
			return e
		}
		ck, e := readSyntheticV2(d, r)
		if e != nil || ck.Type != "checkpoint" {
			return fmt.Errorf("missing resync")
		}
		ckOut := []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint_result","request_id":%d,"binding":"%x","view_epoch":2,"seq":2}`, ck.Request, syntheticV2Scope.Binding))
		if e = writeSyntheticV2(peer, wirev2.Control, 5, ckOut); e != nil {
			return e
		}
		screen := strings.Replace(string(syntheticV2View(2, "xy")), `"cols":1`, `"cols":2`, 1)
		screen = strings.Replace(screen, `"width":1`, `"width":2`, 1)
		screen = strings.Replace(screen, `"view_epoch":1`, `"view_epoch":2`, 1)
		if e = writeSyntheticV2(peer, wirev2.View, 6, []byte(screen)); e != nil {
			return e
		}
		if a, e := readSyntheticV2(d, r); e != nil || a.Type != "view_ack" {
			return fmt.Errorf("missing new ACK")
		}
		next, e := readInputQuery(d, r)
		if e != nil || next.Seq != 2 {
			return fmt.Errorf("resize did not share sequence")
		}
		if e = inputReply(peer, 7, next, "received"); e != nil {
			return e
		}
		if e = inputReply(peer, 8, next, "input_written"); e != nil {
			return e
		}
		if e = inputCredit(peer, 9, 2, uint64(q.Bytes+next.Bytes)); e != nil {
			return e
		}
		return untilSyntheticClose(d, r)
	})
	ackInputClient(t, c, v)
	result, e := c.ResizeViewport(context.Background(), 3, 1)
	if e != nil || result.State != terminal.ViewportApplied || !result.CreditReturned || result.Cols != 2 || result.Rows != 1 || result.NativeCalls != 1 {
		t.Fatalf("actual viewport not returned: %+v %v", result, e)
	}
	if e = c.Acknowledge(context.Background(), 1, 1); e == nil {
		t.Fatal("old ACK reopened baseline")
	}
	if x, e := c.SubmitText(context.Background(), "blocked"); e == nil || x.State != terminal.InputNotSent {
		t.Fatal("input admitted on obsolete grid")
	}
	fresh, e := c.Checkpoint(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer fresh.Release()
	if x, e := c.SubmitText(context.Background(), "blocked"); e == nil || x.State != terminal.InputNotSent {
		t.Fatal("unacknowledged checkpoint admitted input")
	}
	ackInputClient(t, c, fresh)
	if x, e := c.SubmitText(context.Background(), "ok"); e != nil || x.State != terminal.InputWritten {
		t.Fatal("new baseline not usable", e)
	}
}
