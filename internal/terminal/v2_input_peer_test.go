package terminal_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type inputQuery struct {
	ID    uint64 `json:"request_id"`
	Seq   uint64 `json:"input_seq"`
	Kind  string `json:"type"`
	Bytes int
}

func waitInputSignal(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatal("bounded input signal missing")
	}
}
func readInputQuery(d *wirev2.Decoder, r *bufio.Reader) (inputQuery, error) {
	var q inputQuery
	m, e := d.Next(r)
	if e != nil {
		return q, e
	}
	if m.Kind != wirev2.Input {
		return q, fmt.Errorf("expected synthetic input")
	}
	if e = json.Unmarshal(m.Data, &q); e != nil {
		return q, e
	}
	q.Bytes = len(m.Data)
	if q.Seq == 0 || q.ID == 0 || q.Kind != "input" {
		return q, fmt.Errorf("bad synthetic input identity")
	}
	return q, nil
}
func inputReply(peer net.Conn, message uint64, q inputQuery, kind string) error {
	items := 0
	if kind == "input_written" {
		items = 1
	}
	return writeSyntheticV2(peer, wirev2.Control, message, []byte(fmt.Sprintf(`{"schema":1,"type":"%s","request_id":%d,"input_seq":%d,"binding":"%x","queued_items":%d,"reason":""}`, kind, q.ID, q.Seq, syntheticV2Scope.Binding, items)))
}
func inputCredit(peer net.Conn, message, through, bytes uint64) error {
	return writeSyntheticV2(peer, wirev2.Control, message, []byte(fmt.Sprintf(`{"schema":1,"type":"input_credit","binding":"%x","through_input_seq":%d,"released_bytes":%d}`, syntheticV2Scope.Binding, through, bytes)))
}
func ackInputClient(t *testing.T, c *terminal.PSMuxV2View, v *wirev2.DecodedView) {
	t.Helper()
	h := v.Header()
	if e := c.Acknowledge(context.Background(), h.Epoch, h.Seq); e != nil {
		t.Fatal(e)
	}
}

type delayedInputReturn struct {
	net.Conn
	release <-chan struct{}
}

func (c *delayedInputReturn) Write(p []byte) (int, error) {
	n, e := c.Conn.Write(p)
	if n == len(p) && bytes.Contains(p, []byte(`"type":"input"`)) {
		<-c.release
	}
	return n, e
}

type inputAdmissionContext struct {
	context.Context
	entered chan struct{}
	once    sync.Once
}

func (c *inputAdmissionContext) Err() error {
	c.once.Do(func() { close(c.entered) })
	return c.Context.Err()
}
func TestV2InputEarlyPeerCreditKeepsOriginalWriteAndCancelledSequence(t *testing.T) {
	release := make(chan struct{})
	var once sync.Once
	unlock := func() { once.Do(func() { close(release) }) }
	defer unlock()
	credited := make(chan struct{})
	c, v := openSyntheticV2Features(t, func(c net.Conn) net.Conn { return &delayedInputReturn{c, release} }, wirev2.BaseFeatures|wirev2.InputReceipt, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if q, e := readSyntheticV2(d, r); e != nil || q.Type != "view_ack" {
			return fmt.Errorf("missing input ACK")
		}
		first, e := readInputQuery(d, r)
		if e != nil {
			return e
		}
		if e = inputReply(peer, 3, first, "received"); e != nil {
			return e
		}
		if e = inputReply(peer, 4, first, "input_written"); e != nil {
			return e
		}
		if e = inputCredit(peer, 5, first.Seq, uint64(first.Bytes)); e != nil {
			return e
		}
		close(credited)
		next, e := readInputQuery(d, r)
		if e != nil {
			return e
		}
		if next.Seq != 2 || next.ID != first.ID+2 {
			return fmt.Errorf("cancelled queued input consumed a sequence or wrote bytes")
		}
		if e = inputReply(peer, 6, next, "received"); e != nil {
			return e
		}
		if e = inputReply(peer, 7, next, "input_written"); e != nil {
			return e
		}
		if e = inputCredit(peer, 8, 2, uint64(first.Bytes+next.Bytes)); e != nil {
			return e
		}
		return untilSyntheticClose(d, r)
	})
	ackInputClient(t, c, v)
	done := make(chan error, 1)
	go func() {
		result, e := c.SubmitText(context.Background(), "first")
		if e == nil && (result.State != terminal.InputWritten || !result.CreditReturned) {
			e = fmt.Errorf("early peer result lost native evidence")
		}
		done <- e
	}()
	waitInputSignal(t, credited)
	until := time.Now().Add(time.Second)
	for c.ControlHealth().Responses < 4 {
		if time.Now().After(until) {
			t.Fatal("peer credit not processed")
		}
		time.Sleep(time.Millisecond)
	}
	select {
	case <-done:
		t.Fatal("original input Write owner retired early")
	case <-time.After(25 * time.Millisecond):
	}
	baseCtx, cancel := context.WithCancel(context.Background())
	ctx := &inputAdmissionContext{Context: baseCtx, entered: make(chan struct{})}
	cancelled := make(chan terminal.InputResult, 1)
	go func() { result, _ := c.SubmitText(ctx, "cancelled"); cancelled <- result }()
	waitInputSignal(t, ctx.entered)
	_ = c.ControlHealth() // admission held the same state mutex before cancellation
	cancel()
	if result := <-cancelled; result.State != terminal.InputNotSent || result.Sequence != 0 {
		t.Fatal("unsent cancellation became delivery", result)
	}
	unlock()
	if e := <-done; e != nil {
		t.Fatal(e)
	}
	result, e := c.SubmitText(context.Background(), "after")
	if e != nil || result.Sequence != 2 || result.State != terminal.InputWritten {
		t.Fatal("next input failed after queued cancellation", result, e)
	}
}

func TestV2InputSaturationKeepsControlAndRequiresExactCumulativeCredit(t *testing.T) {
	filled := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer unblock()
	c, v := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if q, e := readSyntheticV2(d, r); e != nil || q.Type != "view_ack" {
			return fmt.Errorf("missing saturation ACK")
		}
		var requests [30]inputQuery
		total := uint64(0)
		for i := range requests {
			q, e := readInputQuery(d, r)
			if e != nil {
				return e
			}
			if q.Seq != uint64(i+1) {
				return fmt.Errorf("input sequence reordered")
			}
			requests[i] = q
			total += uint64(q.Bytes)
		}
		close(filled)
		ping, e := readSyntheticV2(d, r)
		if e != nil || ping.Type != "ping" {
			return fmt.Errorf("input saturation consumed control")
		}
		if e = writeSyntheticV2(peer, wirev2.Control, 3, []byte(fmt.Sprintf(`{"schema":1,"type":"pong","request_id":%d,"binding":"%x","nonce":%d}`, ping.Request, syntheticV2Scope.Binding, ping.Nonce))); e != nil {
			return e
		}
		<-release
		id := uint64(4)
		for _, q := range requests {
			if e = inputReply(peer, id, q, "received"); e != nil {
				return e
			}
			id++
			if e = inputReply(peer, id, q, "input_written"); e != nil {
				return e
			}
			id++
		}
		if e = inputCredit(peer, id, 30, total); e != nil {
			return e
		}
		id++
		next, e := readInputQuery(d, r)
		if e != nil {
			return e
		}
		if next.Seq != 31 {
			return fmt.Errorf("retirement did not return credit")
		}
		if e = inputReply(peer, id, next, "received"); e != nil {
			return e
		}
		id++
		if e = inputReply(peer, id, next, "input_written"); e != nil {
			return e
		}
		id++
		if e = inputCredit(peer, id, 31, total+uint64(next.Bytes)); e != nil {
			return e
		}
		return untilSyntheticClose(d, r)
	})
	ackInputClient(t, c, v)
	results := make(chan error, 30)
	for i := 0; i < 30; i++ {
		go func() {
			result, e := c.SubmitText(context.Background(), "public saturation")
			if e == nil && (result.State != terminal.InputWritten || !result.CreditReturned) {
				e = fmt.Errorf("input did not finish with retired credit")
			}
			results <- e
		}()
	}
	waitInputSignal(t, filled)
	if result, e := c.SubmitText(context.Background(), "over limit"); e == nil || result.State != terminal.InputNotSent {
		t.Fatal("over-limit input admitted", result, e)
	}
	if e := c.Probe(context.Background(), 955); e != nil {
		t.Fatal("input saturation blocked control", e)
	}
	select {
	case <-results:
		t.Fatal("input completed without result/credit")
	default:
	}
	unblock()
	for i := 0; i < 30; i++ {
		if e := <-results; e != nil {
			t.Fatal(e)
		}
	}
	result, e := c.SubmitText(context.Background(), "after credit")
	if e != nil || result.Sequence != 31 || !result.CreditReturned {
		t.Fatal("capacity did not recover", result, e)
	}
}

func TestV2InputRejectsCreditWithoutFinalResultAndWrongByteTotal(t *testing.T) {
	for _, mode := range []string{"before-result", "wrong-bytes", "wrong-binding", "future-sequence"} {
		t.Run(mode, func(t *testing.T) {
			c, v := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
				if _, e := readSyntheticV2(d, r); e != nil {
					return e
				}
				q, e := readInputQuery(d, r)
				if e != nil {
					return e
				}
				id := uint64(3)
				if mode != "before-result" {
					if e = inputReply(peer, id, q, "received"); e != nil {
						return e
					}
					id++
					if e = inputReply(peer, id, q, "input_written"); e != nil {
						return e
					}
					id++
				}
				seq, n, binding := q.Seq, uint64(q.Bytes), syntheticV2Scope.Binding
				switch mode {
				case "wrong-bytes":
					n++
				case "future-sequence":
					seq++
				case "wrong-binding":
					binding[0] ^= 255
				}
				e = writeSyntheticV2(peer, wirev2.Control, id, []byte(fmt.Sprintf(`{"schema":1,"type":"input_credit","binding":"%x","through_input_seq":%d,"released_bytes":%d}`, binding, seq, n)))
				if e != nil {
					return e
				}
				return untilSyntheticClose(d, r)
			})
			ackInputClient(t, c, v)
			result, e := c.SubmitText(context.Background(), "public rejection")
			if e == nil || !strings.Contains(e.Error(), "credit-order") {
				t.Fatal("credit validation did not own failure", e)
			}
			if e == nil || result.CreditReturned || c.ControlHealth().State != "failed" {
				t.Fatal("unproven credit accepted", result, e)
			}
			if mode != "before-result" && result.State != terminal.InputWritten {
				t.Fatal("later transport failure erased native written evidence", result, e)
			}
			if mode == "before-result" && result.State != terminal.InputUncertain {
				t.Fatal("unknown delivery promoted", result, e)
			}
		})
	}
}

func TestV2ReadOnlyFactoryDoesNotGrantInputOrSpendRequestIdentity(t *testing.T) {
	c, v := openSyntheticV2(t, nil, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if q, e := readSyntheticV2(d, r); e != nil || q.Type != "view_ack" {
			return fmt.Errorf("missing readonly ACK")
		}
		ping, e := readSyntheticV2(d, r)
		if e != nil {
			return e
		}
		if ping.Type != "ping" || ping.Request != 3 {
			return fmt.Errorf("readonly factory sent input or spent an ID")
		}
		if e = writeSyntheticV2(peer, wirev2.Control, 3, []byte(fmt.Sprintf(`{"schema":1,"type":"pong","request_id":3,"binding":"%x","nonce":%d}`, syntheticV2Scope.Binding, ping.Nonce))); e != nil {
			return e
		}
		return untilSyntheticClose(d, r)
	})
	ackInputClient(t, c, v)
	result, e := c.SubmitText(context.Background(), "must not send")
	if e == nil || result.State != terminal.InputNotSent {
		t.Fatal("readonly factory granted input", result, e)
	}
	result, e = c.SubmitKey(context.Background(), terminal.KeyEvent{Identity: terminal.IdentityEnter})
	if e == nil || result.State != terminal.InputNotSent || result.RequestID != 0 {
		t.Fatal("readonly factory granted key input", result, e)
	}
	result, e = c.SubmitPaste(context.Background(), "must not paste")
	if e == nil || result.State != terminal.InputNotSent || result.RequestID != 0 {
		t.Fatal("readonly factory granted paste input", result, e)
	}
	if e = c.Probe(context.Background(), 77); e != nil {
		t.Fatal(e)
	}
}
