package terminal_test

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestV2InputDrainDefinitivelyCancelledQueueDoesNotWaitForUnrelatedControl(t *testing.T) {
	writeReturn, releaseWrite := drainLatch(t)
	defer releaseWrite()
	probeSeen := make(chan struct{})
	c, v := openSyntheticV2Features(t, func(c net.Conn) net.Conn { return &delayedProbeReturn{c, writeReturn} }, wirev2.BaseFeatures|wirev2.InputReceipt, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if q, e := readSyntheticV2(d, r); e != nil || q.Type != "view_ack" {
			return fmt.Errorf("missing drain ACK")
		}
		for i, nonce := range []uint64{11, 12} {
			q, e := readSyntheticV2(d, r)
			if e != nil || q.Type != "ping" || q.Nonce != nonce || q.Request != uint64(3+2*i) {
				return fmt.Errorf("cancelled input reached wire or changed identity")
			}
			if e = writeSyntheticV2(peer, wirev2.Control, uint64(3+i), []byte(fmt.Sprintf(`{"schema":1,"type":"pong","request_id":%d,"binding":"%x","nonce":%d}`, q.Request, syntheticV2Scope.Binding, nonce))); e != nil {
				return e
			}
			if i == 0 {
				close(probeSeen)
			}
		}
		return untilSyntheticClose(d, r)
	})
	ackInputClient(t, c, v)
	probe := make(chan error, 1)
	go func() { probe <- c.Probe(context.Background(), 11) }()
	waitInputSignal(t, probeSeen)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	admitted := &inputAdmissionContext{Context: ctx, entered: make(chan struct{})}
	answer := make(chan drainInputAnswer, 1)
	go func() { r, e := c.SubmitText(admitted, "never delivered"); answer <- drainInputAnswer{r, e} }()
	waitInputSignal(t, admitted.entered)
	waiting := &drainWaitingContext{Context: context.Background(), entered: make(chan struct{})}
	drained := make(chan error, 1)
	go func() { drained <- c.DrainInputs(waiting) }()
	waitInputSignal(t, waiting.entered)
	cancel()
	if got := <-answer; !errors.Is(got.err, context.Canceled) || got.result.State != terminal.InputNotSent || got.result.Sequence != 0 {
		t.Fatal("unsent cancellation lost proof", got)
	}
	if e := <-drained; e != nil {
		t.Fatal("drain rejected a definitively unsent input", e)
	}
	select {
	case <-probe:
		t.Fatal("drain finished unrelated in-flight control")
	default:
	}
	releaseWrite()
	if e := <-probe; e != nil {
		t.Fatal(e)
	}
	if e := c.Probe(context.Background(), 12); e != nil {
		t.Fatal(e)
	}
}
