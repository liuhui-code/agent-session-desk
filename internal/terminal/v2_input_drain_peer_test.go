package terminal_test

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type drainInputAnswer struct {
	result terminal.InputResult
	err    error
}
type drainWaitingContext struct {
	context.Context
	entered chan struct{}
	once    sync.Once
}

func (c *drainWaitingContext) Done() <-chan struct{} {
	c.once.Do(func() { close(c.entered) })
	return c.Context.Done()
}
func drainLatch(t *testing.T) (<-chan struct{}, func()) {
	t.Helper()
	ch := make(chan struct{})
	var once sync.Once
	release := func() { once.Do(func() { close(ch) }) }
	t.Cleanup(release)
	return ch, release
}
func drainStillWaiting(t *testing.T, result <-chan error, stage string) {
	t.Helper()
	select {
	case e := <-result:
		t.Fatalf("drain completed at %s: %v", stage, e)
	case <-time.After(40 * time.Millisecond):
	}
}
func TestV2InputDrainWaitsForFinalCreditAndOriginalWrite(t *testing.T) {
	writeReturn, releaseWrite := drainLatch(t)
	defer releaseWrite()
	allowWritten, releaseWritten := drainLatch(t)
	defer releaseWritten()
	allowCredit, releaseCredit := drainLatch(t)
	defer releaseCredit()
	received, written, credited := make(chan struct{}), make(chan struct{}), make(chan struct{})
	c, v := openSyntheticV2Features(t, func(c net.Conn) net.Conn { return &delayedInputReturn{c, writeReturn} }, wirev2.BaseFeatures|wirev2.InputReceipt, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if q, e := readSyntheticV2(d, r); e != nil || q.Type != "view_ack" {
			return fmt.Errorf("missing drain ACK")
		}
		q, e := readInputQuery(d, r)
		if e != nil {
			return e
		}
		if e = inputReply(peer, 3, q, "received"); e != nil {
			return e
		}
		close(received)
		<-allowWritten
		if e = inputReply(peer, 4, q, "input_written"); e != nil {
			return e
		}
		close(written)
		<-allowCredit
		if e = inputCredit(peer, 5, q.Seq, uint64(q.Bytes)); e != nil {
			return e
		}
		close(credited)
		return untilSyntheticClose(d, r)
	})
	ackInputClient(t, c, v)
	answer := make(chan drainInputAnswer, 1)
	go func() {
		r, e := c.SubmitText(context.Background(), "public drain fixture")
		answer <- drainInputAnswer{r, e}
	}()
	waitInputSignal(t, received)
	waiting := &drainWaitingContext{Context: context.Background(), entered: make(chan struct{})}
	result := make(chan error, 1)
	go func() { result <- c.DrainInputs(waiting) }()
	waitInputSignal(t, waiting.entered)
	drainStillWaiting(t, result, "received only")
	releaseWritten()
	waitInputSignal(t, written)
	drainStillWaiting(t, result, "written without credit")
	releaseCredit()
	waitInputSignal(t, credited)
	drainStillWaiting(t, result, "credit before original Write returns")
	releaseWrite()
	got := <-answer
	if got.err != nil || got.result.State != terminal.InputWritten || !got.result.CreditReturned {
		t.Fatal("original input outcome changed", got)
	}
	if e := <-result; e != nil {
		t.Fatal(e)
	}
}

func TestV2InputDrainSnapshotExcludesLaterInputAndBoundsObservers(t *testing.T) {
	firstSeen, secondSeen := make(chan struct{}), make(chan struct{})
	finishSecond, releaseSecond := drainLatch(t)
	defer releaseSecond()
	c, v := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if q, e := readSyntheticV2(d, r); e != nil || q.Type != "view_ack" {
			return fmt.Errorf("missing drain ACK")
		}
		first, e := readInputQuery(d, r)
		if e != nil {
			return e
		}
		close(firstSeen)
		second, e := readInputQuery(d, r)
		if e != nil {
			return e
		}
		close(secondSeen)
		if e = inputReply(peer, 3, first, "received"); e != nil {
			return e
		}
		if e = inputReply(peer, 4, first, "input_written"); e != nil {
			return e
		}
		if e = inputCredit(peer, 5, first.Seq, uint64(first.Bytes)); e != nil {
			return e
		}
		<-finishSecond
		if e = inputReply(peer, 6, second, "received"); e != nil {
			return e
		}
		if e = inputReply(peer, 7, second, "input_written"); e != nil {
			return e
		}
		if e = inputCredit(peer, 8, second.Seq, uint64(first.Bytes+second.Bytes)); e != nil {
			return e
		}
		return untilSyntheticClose(d, r)
	})
	ackInputClient(t, c, v)
	first := make(chan drainInputAnswer, 1)
	second := make(chan drainInputAnswer, 1)
	go func() { r, e := c.SubmitText(context.Background(), "first"); first <- drainInputAnswer{r, e} }()
	waitInputSignal(t, firstSeen)
	waiting := &drainWaitingContext{Context: context.Background(), entered: make(chan struct{})}
	drained := make(chan error, 1)
	go func() { drained <- c.DrainInputs(waiting) }()
	waitInputSignal(t, waiting.entered)
	if e := c.DrainInputs(context.Background()); e == nil || !strings.Contains(e.Error(), "input-drain: pending") {
		t.Fatal("concurrent drain owner was unbounded", e)
	}
	go func() { r, e := c.SubmitText(context.Background(), "later"); second <- drainInputAnswer{r, e} }()
	waitInputSignal(t, secondSeen)
	select {
	case e := <-drained:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(time.Second):
		t.Fatal("later admission extended the captured drain boundary")
	}
	if got := <-first; got.err != nil || got.result.State != terminal.InputWritten {
		t.Fatal(got)
	}
	select {
	case <-second:
		t.Fatal("drain finalized the later input")
	default:
	}
	releaseSecond()
	if got := <-second; got.err != nil || got.result.State != terminal.InputWritten || got.result.Sequence != 2 {
		t.Fatal(got)
	}
	if e := c.DrainInputs(context.Background()); e != nil {
		t.Fatal("completed drain kept its observer slot", e)
	}
}

func TestV2InputDrainCancellationLeavesOriginalInputAndConnectionUsable(t *testing.T) {
	received := make(chan struct{})
	finish, release := drainLatch(t)
	defer release()
	c, v := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if q, e := readSyntheticV2(d, r); e != nil || q.Type != "view_ack" {
			return fmt.Errorf("missing drain ACK")
		}
		q, e := readInputQuery(d, r)
		if e != nil {
			return e
		}
		if e = inputReply(peer, 3, q, "received"); e != nil {
			return e
		}
		close(received)
		<-finish
		if e = inputReply(peer, 4, q, "input_written"); e != nil {
			return e
		}
		if e = inputCredit(peer, 5, q.Seq, uint64(q.Bytes)); e != nil {
			return e
		}
		ping, e := readSyntheticV2(d, r)
		if e != nil || ping.Type != "ping" || ping.Nonce != 77 {
			return fmt.Errorf("drain cancellation changed subsequent traffic")
		}
		if e = writeSyntheticV2(peer, wirev2.Control, 6, []byte(fmt.Sprintf(`{"schema":1,"type":"pong","request_id":%d,"binding":"%x","nonce":77}`, ping.Request, syntheticV2Scope.Binding))); e != nil {
			return e
		}
		return untilSyntheticClose(d, r)
	})
	ackInputClient(t, c, v)
	answer := make(chan drainInputAnswer, 1)
	go func() {
		r, e := c.SubmitText(context.Background(), "retained original")
		answer <- drainInputAnswer{r, e}
	}()
	waitInputSignal(t, received)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	waiting := &drainWaitingContext{Context: ctx, entered: make(chan struct{})}
	drained := make(chan error, 1)
	go func() { drained <- c.DrainInputs(waiting) }()
	waitInputSignal(t, waiting.entered)
	cancel()
	if e := <-drained; !errors.Is(e, context.Canceled) {
		t.Fatal("drain cancellation lost observer context", e)
	}
	select {
	case <-answer:
		t.Fatal("observer cancellation completed or canceled original input")
	default:
	}
	again := &drainWaitingContext{Context: context.Background(), entered: make(chan struct{})}
	go func() { drained <- c.DrainInputs(again) }()
	waitInputSignal(t, again.entered)
	release()
	if got := <-answer; got.err != nil || got.result.State != terminal.InputWritten || !got.result.CreditReturned {
		t.Fatal("observer changed original outcome", got)
	}
	if e := <-drained; e != nil {
		t.Fatal("observer cancellation kept drain owner", e)
	}
	if e := c.Probe(context.Background(), 77); e != nil {
		t.Fatal("observer cancellation closed input connection", e)
	}
}

func TestV2InputDrainPreservesKnownWrittenAndReportsLostCredit(t *testing.T) {
	for _, final := range []bool{false, true} {
		t.Run(fmt.Sprintf("written=%t", final), func(t *testing.T) {
			written := make(chan struct{})
			closePeer, releasePeer := drainLatch(t)
			defer releasePeer()
			c, v := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
				if q, e := readSyntheticV2(d, r); e != nil || q.Type != "view_ack" {
					return fmt.Errorf("missing drain ACK")
				}
				q, e := readInputQuery(d, r)
				if e != nil {
					return e
				}
				if e = inputReply(peer, 3, q, "received"); e != nil {
					return e
				}
				if final {
					if e = inputReply(peer, 4, q, "input_written"); e != nil {
						return e
					}
				}
				close(written)
				<-closePeer
				return nil
			})
			ackInputClient(t, c, v)
			answer := make(chan drainInputAnswer, 1)
			go func() {
				r, e := c.SubmitText(context.Background(), "known native outcome")
				answer <- drainInputAnswer{r, e}
			}()
			waitInputSignal(t, written)
			waiting := &drainWaitingContext{Context: context.Background(), entered: make(chan struct{})}
			drained := make(chan error, 1)
			go func() { drained <- c.DrainInputs(waiting) }()
			waitInputSignal(t, waiting.entered)
			releasePeer()
			e := <-drained
			got := <-answer
			expected := terminal.InputUncertain
			if final {
				expected = terminal.InputWritten
			}
			if e == nil || got.err == nil || !errors.Is(e, got.err) || got.result.State != expected || got.result.CreditReturned {
				t.Fatal("drain hid lost credit or destroyed verified outcome", e, got)
			}
		})
	}
}

func TestV2InputDrainAcceptsFinalRejectionWithoutClaimingWritten(t *testing.T) {
	seen := make(chan struct{})
	reject, releaseReject := drainLatch(t)
	defer releaseReject()
	c, v := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if q, e := readSyntheticV2(d, r); e != nil || q.Type != "view_ack" {
			return fmt.Errorf("missing drain ACK")
		}
		q, e := readInputQuery(d, r)
		if e != nil {
			return e
		}
		close(seen)
		<-reject
		body := []byte(fmt.Sprintf(`{"schema":1,"type":"input_rejected","request_id":%d,"input_seq":%d,"binding":"%x","queued_items":0,"reason":"input-disabled"}`, q.ID, q.Seq, syntheticV2Scope.Binding))
		if e = writeSyntheticV2(peer, wirev2.Control, 3, body); e != nil {
			return e
		}
		if e = inputCredit(peer, 4, q.Seq, uint64(q.Bytes)); e != nil {
			return e
		}
		return untilSyntheticClose(d, r)
	})
	ackInputClient(t, c, v)
	answer := make(chan drainInputAnswer, 1)
	go func() { r, e := c.SubmitText(context.Background(), "safe rejection"); answer <- drainInputAnswer{r, e} }()
	waitInputSignal(t, seen)
	waiting := &drainWaitingContext{Context: context.Background(), entered: make(chan struct{})}
	drained := make(chan error, 1)
	go func() { drained <- c.DrainInputs(waiting) }()
	waitInputSignal(t, waiting.entered)
	releaseReject()
	if e := <-drained; e != nil {
		t.Fatal(e)
	}
	if got := <-answer; got.err != nil || got.result.State != terminal.InputRejected || got.result.Reason != "input-disabled" || !got.result.CreditReturned {
		t.Fatal("drain changed explicit rejection", got)
	}
}

func TestV2InputDrainEmptyOrReadOnlyDoesNotSpendWireIdentity(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		t.Run(fmt.Sprintf("input=%t", enabled), func(t *testing.T) {
			features := wirev2.BaseFeatures
			if enabled {
				features |= wirev2.InputReceipt
			}
			c, v := openSyntheticV2Features(t, nil, features, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
				if q, e := readSyntheticV2(d, r); e != nil || q.Type != "view_ack" {
					return fmt.Errorf("missing drain ACK")
				}
				ping, e := readSyntheticV2(d, r)
				if e != nil || ping.Type != "ping" || ping.Request != 3 || ping.Nonce != 91 {
					return fmt.Errorf("empty drain spent wire or request identity")
				}
				if e = writeSyntheticV2(peer, wirev2.Control, 3, []byte(fmt.Sprintf(`{"schema":1,"type":"pong","request_id":3,"binding":"%x","nonce":91}`, syntheticV2Scope.Binding))); e != nil {
					return e
				}
				return untilSyntheticClose(d, r)
			})
			ackInputClient(t, c, v)
			e := c.DrainInputs(context.Background())
			if enabled && e != nil || !enabled && (e == nil || !strings.Contains(e.Error(), "input-drain: unavailable")) {
				t.Fatal("drain factory permission changed", e)
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if e = c.DrainInputs(ctx); !errors.Is(e, context.Canceled) {
				t.Fatal(e)
			}
			if e = c.Probe(context.Background(), 91); e != nil {
				t.Fatal(e)
			}
		})
	}
}
