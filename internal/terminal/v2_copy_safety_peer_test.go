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

func TestV2CopyStateEarlyAppliedAndCreditRetainOriginalWriteOwner(t *testing.T) {
	release := make(chan struct{})
	var once sync.Once
	unlock := func() { once.Do(func() { close(release) }) }
	defer unlock()
	credited := make(chan struct{})
	c, v := openSyntheticV2Features(t, func(c net.Conn) net.Conn { return &delayedInputReturn{c, release} }, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.CopyState, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if _, e := readSyntheticV2(d, r); e != nil {
			return e
		}
		q, e := readInputQuery(d, r)
		if e != nil {
			return e
		}
		if e = copyStateReply(peer, 3, q, true, 0); e != nil {
			return e
		}
		if e = inputCredit(peer, 4, 1, uint64(q.Bytes)); e != nil {
			return e
		}
		close(credited)
		return untilSyntheticClose(d, r)
	})
	ackInputClient(t, c, v)
	done := make(chan error, 1)
	go func() {
		r, e := c.CopyStateCommand(context.Background(), wirev2.CopyCommand{Action: wirev2.CopyEnter})
		if e == nil && (r.State != terminal.CommandApplied || !r.CreditReturned) {
			e = fmt.Errorf("missing applied evidence")
		}
		done <- e
	}()
	waitInputSignal(t, credited)
	select {
	case <-done:
		t.Fatal("early copy credit retired original Write")
	default:
	}
	if _, e := c.Checkpoint(context.Background()); e == nil {
		t.Fatal("early copy credit allowed checkpoint")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	e := c.DrainInputs(ctx)
	cancel()
	if e != context.DeadlineExceeded {
		t.Fatal("copy drain lost original owner", e)
	}
	unlock()
	if e = <-done; e != nil {
		t.Fatal(e)
	}
}

func TestV2CopyStateKnownAppliedSurvivesLostCreditWithoutRetry(t *testing.T) {
	c, v := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.CopyState, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if _, e := readSyntheticV2(d, r); e != nil {
			return e
		}
		q, e := readInputQuery(d, r)
		if e != nil {
			return e
		}
		return copyStateReply(peer, 3, q, true, 0) // closes without credit
	})
	ackInputClient(t, c, v)
	r, e := c.CopyStateCommand(context.Background(), wirev2.CopyCommand{Action: wirev2.CopyEnter})
	if e == nil || r.State != terminal.CommandApplied || r.CreditReturned {
		t.Fatal("known applied state hidden by later EOF", r, e)
	}
	if x, e := c.CopyStateCommand(context.Background(), wirev2.CopyCommand{Action: wirev2.CopyEnter}); e == nil || x.State != terminal.CommandNotSent {
		t.Fatal("failed binding replayed copy mutation")
	}
}

func TestV2CopyStateRejectsNativeByteOrViewportReceipt(t *testing.T) {
	for _, kind := range []string{"received", "input_written", "viewport"} {
		t.Run(kind, func(t *testing.T) {
			c, v := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.Viewport|wirev2.CopyState, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
				if _, e := readSyntheticV2(d, r); e != nil {
					return e
				}
				q, e := readInputQuery(d, r)
				if e != nil {
					return e
				}
				if kind == "viewport" {
					e = viewportReply(peer, 3, q)
				} else {
					e = inputReply(peer, 3, q, kind)
				}
				if e != nil {
					return e
				}
				return untilSyntheticClose(d, r)
			})
			ackInputClient(t, c, v)
			r, e := c.CopyStateCommand(context.Background(), wirev2.CopyCommand{Action: wirev2.CopyEnter})
			if e == nil || r.State != terminal.CommandUncertain || r.CreditReturned {
				t.Fatal("wrong receipt authenticated copy state", r, e)
			}
		})
	}
}

func TestV2CopyStateUnselectedCapabilityDoesNotWriteOrFreezeOrdinaryInput(t *testing.T) {
	c, v := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if _, e := readSyntheticV2(d, r); e != nil {
			return e
		}
		q, e := readInputQuery(d, r)
		if e != nil || q.Seq != 1 {
			return fmt.Errorf("unsupported copy emitted input")
		}
		if e = inputReply(peer, 3, q, "received"); e != nil {
			return e
		}
		if e = inputReply(peer, 4, q, "input_written"); e != nil {
			return e
		}
		if e = inputCredit(peer, 5, 1, uint64(q.Bytes)); e != nil {
			return e
		}
		return untilSyntheticClose(d, r)
	})
	ackInputClient(t, c, v)
	if r, e := c.CopyStateCommand(context.Background(), wirev2.CopyCommand{Action: wirev2.CopyEnter}); e == nil || r.State != terminal.CommandNotSent {
		t.Fatal("unselected copy executed")
	}
	if r, e := c.SubmitText(context.Background(), "ordinary"); e != nil || r.State != terminal.InputWritten {
		t.Fatal("unsupported copy froze ordinary terminal", e)
	}
}
