package terminal_test

import (
	"bufio"
	"context"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"net"
	"testing"
	"time"
	"unsafe"
)

func TestAppliedAckAndAutomaticHealthUsePrepaidProgressAtFullOrdinaryBudget(t *testing.T) {
	replied := make(chan struct{})
	c, first := openSyntheticV2(t, nil, func(p net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		q, e := readSyntheticV2(d, r)
		if e != nil || q.Type != "view_ack" {
			return fmt.Errorf("applied ACK missing: %v", e)
		}
		q, e = readSyntheticV2(d, r)
		if e != nil || q.Type != "ping" {
			return fmt.Errorf("automatic health missing: %v", e)
		}
		if e = writeSyntheticV2(p, wirev2.Control, 3, []byte(fmt.Sprintf(`{"schema":1,"type":"pong","request_id":%d,"binding":"%x","nonce":%d}`, q.Request, syntheticV2Scope.Binding, q.Nonce))); e != nil {
			return e
		}
		close(replied)
		return untilSyntheticClose(d, r)
	})
	budget := first.ProjectionBudget()
	pressure := budget.Reserve(uint64(wirev2.MaxJSONBudget) - budget.Used() - uint64(unsafe.Sizeof(wirev2.ViewLease{})))
	if pressure == nil || budget.Used() != wirev2.MaxJSONBudget {
		t.Fatal("ordinary quota not full")
	}
	defer pressure.Release()
	ctx, cancel := context.WithTimeout(context.Background(), 14*time.Second)
	defer cancel()
	h := first.Header()
	if e := c.Acknowledge(ctx, h.Epoch, h.Seq); e != nil {
		t.Fatal("reserved ACK descriptor used ordinary quota", e)
	}
	if e := c.Probe(ctx, 9); e == nil {
		t.Fatal("ordinary public probe borrowed protected progress quota")
	}
	select {
	case <-replied:
	case <-ctx.Done():
		t.Fatal("automatic health could not progress")
	}
	for c.ControlHealth().Responses < 2 {
		if ctx.Err() != nil {
			t.Fatal("Pong not observed")
		}
		time.Sleep(time.Millisecond)
	}
	if budget.Used() != wirev2.MaxJSONBudget {
		t.Fatal("protected progress raised/returned live ordinary quota")
	}
	pressure.Release()
	first.Release()
	c.Close()
	if budget.Used() != 0 {
		t.Fatal("progress reservation outlived original owners", budget.Used())
	}
}
