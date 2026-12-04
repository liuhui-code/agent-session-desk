package terminal_test

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func syntheticEvent(seq, id uint64, text string) []byte {
	return []byte(fmt.Sprintf(`{"schema":1,"type":"clipboard","binding":"%x","backend_epoch":"%x","pane_epoch":"%x","event_id":%d,"delivery_seq":%d,"source":"program_osc52","audience":"pane_subscribers","request_id":0,"selector":"c","text_b64":"%s"}`, syntheticV2Scope.Binding, syntheticV2Scope.BackendEpoch, syntheticV2Scope.PaneEpoch, id, seq, base64.StdEncoding.EncodeToString([]byte(text))))
}
func eventSubscriptionPeer(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
	ack, e := readSyntheticV2(d, r)
	if e != nil {
		return e
	}
	if ack.Type != "view_ack" {
		return errors.New("event peer missing baseline ACK")
	}
	sub, e := readSyntheticV2(d, r)
	if e != nil {
		return e
	}
	if sub.Type != "event_subscribe" {
		return errors.New("event peer missing subscription")
	}
	return writeSyntheticV2(peer, wirev2.Control, 3, []byte(fmt.Sprintf(`{"schema":1,"type":"event_subscription","request_id":%d,"binding":"%x","enabled":true}`, sub.Request, syntheticV2Scope.Binding)))
}
func enableEventClient(t *testing.T, c *terminal.PSMuxV2View, v *wirev2.DecodedView) {
	t.Helper()
	ctx, stop := context.WithTimeout(context.Background(), time.Second)
	defer stop()
	h := v.Header()
	if e := c.Acknowledge(ctx, h.Epoch, h.Seq); e != nil {
		t.Fatal(e)
	}
	if yes, e := c.SubscribeProgramClipboard(ctx); e != nil || !yes {
		t.Fatal("event subscription failed", e)
	}
}
func readEventControl(d *wirev2.Decoder, r io.Reader) (string, uint64, error) {
	m, e := d.NextControl(r)
	if e != nil {
		return "", 0, e
	}
	var q struct {
		Type string
		Seq  uint64 `json:"delivery_seq"`
	}
	if e = json.Unmarshal(m.Data, &q); e != nil {
		return "", 0, e
	}
	return q.Type, q.Seq, nil
}

func TestV2DuplicateEventOnlyRepeatsReceipts(t *testing.T) {
	repeated := make(chan struct{})
	c, v := openSyntheticV2(t, nil, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if e := eventSubscriptionPeer(peer, d, r); e != nil {
			return e
		}
		body := syntheticEvent(1, 7, "public duplicate fixture")
		if e := writeSyntheticV2(peer, wirev2.Event, 4, body); e != nil {
			return e
		}
		for _, want := range []string{"event_received", "event_consumed"} {
			kind, seq, e := readEventControl(d, r)
			if e != nil {
				return untilEOF(e)
			}
			if kind != want || seq != 1 {
				return errors.New("original event receipts changed")
			}
		}
		if e := writeSyntheticV2(peer, wirev2.Event, 5, body); e != nil {
			return e
		}
		for _, want := range []string{"event_received", "event_consumed"} {
			kind, seq, e := readEventControl(d, r)
			if e != nil {
				return untilEOF(e)
			}
			if kind != want || seq != 1 {
				return errors.New("duplicate event receipts changed")
			}
		}
		close(repeated)
		return untilSyntheticClose(d, r)
	})
	enableEventClient(t, c, v)
	ctx, stop := context.WithTimeout(context.Background(), 2*time.Second)
	defer stop()
	event, e := c.NextEvent(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer event.Release()
	if e = c.ConsumeEvent(ctx, event, terminal.EventRejected); e != nil {
		t.Fatal(e)
	}
	select {
	case <-repeated:
	case <-ctx.Done():
		t.Fatal("duplicate event did not repeat bounded receipts")
	}
	short, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if duplicate, e := c.NextEvent(short); duplicate != nil || !errors.Is(e, context.DeadlineExceeded) {
		if duplicate != nil {
			duplicate.Release()
		}
		t.Fatal("duplicate event reached the consumer again", e)
	}
	if c.ControlHealth().State == "failed" {
		t.Fatal("cancelling an empty event read revoked binding")
	}
}

func TestV2OutOfOrderLocalCompletionOnlyConsumesContinuousPrefix(t *testing.T) {
	var highest atomic.Uint64
	c, v := openSyntheticV2(t, nil, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if e := eventSubscriptionPeer(peer, d, r); e != nil {
			return e
		}
		for seq := uint64(1); seq <= 2; seq++ {
			if e := writeSyntheticV2(peer, wirev2.Event, seq+3, syntheticEvent(seq, seq, "public prefix fixture")); e != nil {
				return e
			}
		}
		id := uint64(6)
		for {
			m, e := d.NextControl(r)
			if e != nil {
				return untilEOF(e)
			}
			var q struct {
				Type    string
				Seq     uint64 `json:"delivery_seq"`
				Request uint64 `json:"request_id"`
				Nonce   uint64
			}
			if e = json.Unmarshal(m.Data, &q); e != nil {
				return e
			}
			if q.Type == "event_consumed" {
				highest.Store(q.Seq)
			}
			if q.Type == "ping" {
				if e = writeSyntheticV2(peer, wirev2.Control, id, []byte(fmt.Sprintf(`{"schema":1,"type":"pong","request_id":%d,"binding":"%x","nonce":%d}`, q.Request, syntheticV2Scope.Binding, q.Nonce))); e != nil {
					return e
				}
				id++
			}
		}
	})
	enableEventClient(t, c, v)
	ctx, stop := context.WithTimeout(context.Background(), 3*time.Second)
	defer stop()
	first, e := c.NextEvent(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer first.Release()
	second, e := c.NextEvent(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer second.Release()
	short, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	e = c.ConsumeEvent(short, second, terminal.EventRejected)
	cancel()
	if !errors.Is(e, context.DeadlineExceeded) {
		t.Fatal("out-of-order completion jumped the pending prefix", e)
	}
	if e = c.Probe(ctx, 411); e != nil {
		t.Fatal(e)
	}
	if highest.Load() != 0 {
		t.Fatal("out-of-order completion returned unresolved event credit")
	}
	if e = c.ConsumeEvent(ctx, first, terminal.EventRejected); e != nil {
		t.Fatal(e)
	}
	if e = c.ConsumeEvent(ctx, second, terminal.EventRejected); e != nil {
		t.Fatal("accepted local outcome was lost on waiter timeout", e)
	}
	if e = c.Probe(ctx, 412); e != nil {
		t.Fatal(e)
	}
	if highest.Load() != 2 {
		t.Fatal("completed prefix did not retire through both events")
	}
}

func TestV2DuplicateDeliveryCannotAliasAnotherSourceEvent(t *testing.T) {
	consumerReady := make(chan struct{})
	var readyOnce sync.Once
	allowInvalid := func() { readyOnce.Do(func() { close(consumerReady) }) }
	defer allowInvalid()
	c, v := openSyntheticV2(t, nil, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if e := eventSubscriptionPeer(peer, d, r); e != nil {
			return e
		}
		for i, source := range []uint64{7, 9} {
			if e := writeSyntheticV2(peer, wirev2.Event, uint64(i+4), syntheticEvent(uint64(i+1), source, "public identity fixture")); e != nil {
				return e
			}
		}
		for {
			kind, seq, e := readEventControl(d, r)
			if e != nil {
				return untilEOF(e)
			}
			if kind == "event_received" && seq == 2 {
				break
			}
		}
		// event_received is automatic transport custody, not evidence that the
		// subscription waiter or the test's ordered consumer has advanced.
		<-consumerReady
		if e := writeSyntheticV2(peer, wirev2.Event, 6, syntheticEvent(1, 9, "public mismatched source")); e != nil {
			return e
		}
		return untilSyntheticClose(d, r)
	})
	enableEventClient(t, c, v)
	ctx, stop := context.WithTimeout(context.Background(), time.Second)
	defer stop()
	for i := 0; i < 2; i++ {
		value, e := c.NextEvent(ctx)
		if e != nil {
			t.Fatal(e)
		}
		value.Release()
	}
	allowInvalid()
	value, e := c.NextEvent(ctx)
	if value != nil {
		value.Release()
	}
	if value != nil || e == nil || errors.Is(e, context.DeadlineExceeded) || c.ControlHealth().State != "failed" {
		t.Fatal("duplicate delivery reused another source identity without revoking binding", e)
	}
	if !strings.Contains(e.Error(), "event: sequence") {
		t.Fatal("source/delivery mismatch lost its specific phase", e)
	}
}

func TestV2ControlProgressesInsideFragmentedEvent(t *testing.T) {
	partial := make(chan struct{})
	finish := make(chan struct{})
	var once sync.Once
	release := func() { once.Do(func() { close(finish) }) }
	defer release()
	c, v := openSyntheticV2(t, nil, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if e := eventSubscriptionPeer(peer, d, r); e != nil {
			return e
		}
		parts, e := wirev2.NewFragments(wirev2.Message{Kind: wirev2.Event, ID: 4, Data: syntheticEvent(1, 1, strings.Repeat("A", 65536))})
		if e != nil {
			return e
		}
		first, ok := parts.Next()
		if !ok || first.Flags&wirev2.Last != 0 {
			return errors.New("event fixture not fragmented")
		}
		if e = wirev2.WriteRecord(peer, first); e != nil {
			return e
		}
		close(partial)
		q, e := readSyntheticV2(d, r)
		if e != nil {
			return untilEOF(e)
		}
		if q.Type != "ping" {
			return errors.New("partial event blocked the expected control")
		}
		pong := []byte(fmt.Sprintf(`{"schema":1,"type":"pong","request_id":%d,"binding":"%x","nonce":%d}`, q.Request, syntheticV2Scope.Binding, q.Nonce))
		if e = writeSyntheticV2(peer, wirev2.Control, 5, pong); e != nil {
			return e
		}
		<-finish
		for {
			part, ok := parts.Next()
			if !ok {
				break
			}
			if e = wirev2.WriteRecord(peer, part); e != nil {
				return untilEOF(e)
			}
		}
		return untilSyntheticClose(d, r)
	})
	enableEventClient(t, c, v)
	select {
	case <-partial:
	case <-time.After(time.Second):
		t.Fatal("event first fragment not observed")
	}
	ctx, stop := context.WithTimeout(context.Background(), 3*time.Second)
	defer stop()
	if e := c.Probe(ctx, 881); e != nil {
		t.Fatal("partial event held the reader or control dispatcher", e)
	}
	release()
	event, e := c.NextEvent(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer event.Release()
	if len(event.Text()) != 65536 || event.Header().DeliverySeq != 1 {
		t.Fatal("interleaved control replaced partial event assembly")
	}
	if e = c.ConsumeEvent(ctx, event, terminal.EventRejected); e != nil {
		t.Fatal(e)
	}
}
