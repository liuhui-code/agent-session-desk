package terminal_test

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func viewportReply(peer net.Conn, id uint64, q inputQuery) error {
	return writeSyntheticV2(peer, wirev2.Control, id, []byte(fmt.Sprintf(`{"schema":1,"type":"viewport_result","request_id":%d,"input_seq":%d,"binding":"%x","cols":1,"rows":1,"native_calls":0}`, q.ID, q.Seq, syntheticV2Scope.Binding)))
}

func TestV2ViewportEarlyAppliedCreditCannotRetireOriginalWrite(t *testing.T) {
	release := make(chan struct{})
	var once sync.Once
	unlock := func() { once.Do(func() { close(release) }) }
	defer unlock()
	credited := make(chan struct{})
	c, v := openSyntheticV2Features(t, func(c net.Conn) net.Conn { return &delayedInputReturn{c, release} }, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.Viewport, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if _, e := readSyntheticV2(d, r); e != nil {
			return e
		}
		q, e := readInputQuery(d, r)
		if e != nil {
			return e
		}
		if e = viewportReply(peer, 3, q); e != nil {
			return e
		}
		if e = inputCredit(peer, 4, 1, uint64(q.Bytes)); e != nil {
			return e
		}
		close(credited)
		return untilSyntheticClose(d, r)
	})
	ackInputClient(t, c, v)
	result := make(chan error, 1)
	go func() {
		r, e := c.ResizeViewport(context.Background(), 1, 1)
		if e == nil && (r.State != terminal.ViewportApplied || !r.CreditReturned) {
			e = fmt.Errorf("missing applied evidence")
		}
		result <- e
	}()
	waitInputSignal(t, credited)
	select {
	case <-result:
		t.Fatal("early peer credit retired original Write")
	default:
	}
	if _, e := c.Checkpoint(context.Background()); e == nil {
		t.Fatal("checkpoint overtook original Write")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	e := c.DrainInputs(ctx)
	cancel()
	if e != context.DeadlineExceeded {
		t.Fatal("drain did not retain viewport owner", e)
	}
	unlock()
	if e = <-result; e != nil {
		t.Fatal(e)
	}
	if e = c.DrainInputs(context.Background()); e != nil {
		t.Fatal(e)
	}
}

func TestV2ViewportUnavailableDoesNotWriteOrPoisonOrdinaryInput(t *testing.T) {
	c, v := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if _, e := readSyntheticV2(d, r); e != nil {
			return e
		}
		q, e := readInputQuery(d, r)
		if e != nil || q.Seq != 1 {
			return fmt.Errorf("unavailable resize wrote an input")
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
	ackInputClient(t, c, v)
	if r, e := c.ResizeViewport(context.Background(), 80, 24); e == nil || r.State != terminal.ViewportNotSent {
		t.Fatal("unselected feature executed")
	}
	if r, e := c.SubmitText(context.Background(), "ordinary"); e != nil || r.State != terminal.InputWritten {
		t.Fatal("unsupported feature poisoned input", e)
	}
}

func TestV2ViewportRejectedStillInvalidatesOldGrid(t *testing.T) {
	c, v := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.Viewport, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if _, e := readSyntheticV2(d, r); e != nil {
			return e
		}
		q, e := readInputQuery(d, r)
		if e != nil {
			return e
		}
		rejected := []byte(fmt.Sprintf(`{"schema":1,"type":"input_rejected","request_id":%d,"input_seq":%d,"binding":"%x","queued_items":0,"reason":"resource-refused"}`, q.ID, q.Seq, syntheticV2Scope.Binding))
		if e = writeSyntheticV2(peer, wirev2.Control, 3, rejected); e != nil {
			return e
		}
		if e = inputCredit(peer, 4, 1, uint64(q.Bytes)); e != nil {
			return e
		}
		return untilSyntheticClose(d, r)
	})
	ackInputClient(t, c, v)
	r, e := c.ResizeViewport(context.Background(), 2, 1)
	if e != nil || r.State != terminal.ViewportRejected || !r.CreditReturned || r.Reason != "resource-refused" {
		t.Fatal("safe refusal lost", r, e)
	}
	if e = c.Acknowledge(context.Background(), 1, 1); e == nil {
		t.Fatal("old baseline resumed after refusal")
	}
	if r, e := c.SubmitText(context.Background(), "old"); e == nil || r.State != terminal.InputNotSent {
		t.Fatal("old coordinates admitted")
	}
}

func TestV2ViewportCannotAcceptInputWrittenOrMismatchedAppliedResult(t *testing.T) {
	for _, kind := range []string{"input_written", "wrong-sequence", "native-uncertain"} {
		t.Run(kind, func(t *testing.T) {
			c, v := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.Viewport, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
				if _, e := readSyntheticV2(d, r); e != nil {
					return e
				}
				q, e := readInputQuery(d, r)
				if e != nil {
					return e
				}
				switch kind {
				case "input_written":
					e = inputReply(peer, 3, q, "input_written")
				case "wrong-sequence":
					q.Seq++
					e = viewportReply(peer, 3, q)
				default:
					e = writeSyntheticV2(peer, wirev2.Control, 3, []byte(`{"schema":1,"type":"failed","phase":"viewport","reason":"native-uncertain","declared":0,"read":0}`))
				}
				if e != nil {
					return e
				}
				return untilSyntheticClose(d, r)
			})
			ackInputClient(t, c, v)
			r, e := c.ResizeViewport(context.Background(), 2, 1)
			if e == nil || r.State != terminal.ViewportUncertain || r.CreditReturned {
				t.Fatal("unverified resize reported success", r, e)
			}
			if x, e := c.SubmitText(context.Background(), "retry"); e == nil || x.State != terminal.InputNotSent {
				t.Fatal("failed binding resumed input")
			}
		})
	}
}
