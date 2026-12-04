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

func TestV2QueuedMutationCancellationRestoresOriginalBaselineWithoutWriting(t *testing.T) {
	for _, kind := range []string{"resize", "copy"} {
		t.Run(kind, func(t *testing.T) {
			release := make(chan struct{})
			var once sync.Once
			unlock := func() { once.Do(func() { close(release) }) }
			defer unlock()
			credited := make(chan struct{})
			c, v := openSyntheticV2Features(t, func(c net.Conn) net.Conn { return &delayedInputReturn{c, release} }, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.Viewport|wirev2.CopyState, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
				if _, e := readSyntheticV2(d, r); e != nil {
					return e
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
				if e = inputCredit(peer, 5, 1, uint64(first.Bytes)); e != nil {
					return e
				}
				close(credited)
				next, e := readInputQuery(d, r)
				if e != nil || next.Seq != 2 || next.ID != first.ID+2 {
					return fmt.Errorf("cancelled mutation reached wire or consumed sequence")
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
			original := make(chan error, 1)
			go func() { _, e := c.SubmitText(context.Background(), "first"); original <- e }()
			waitInputSignal(t, credited)
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
			if kind == "copy" {
				r, e := c.CopyStateCommand(ctx, wirev2.CopyCommand{Action: wirev2.CopyEnter})
				if e != context.DeadlineExceeded || r.State != terminal.CommandNotSent || r.Sequence != 0 {
					t.Fatal("queued copy cancellation became uncertain", r, e)
				}
			} else {
				r, e := c.ResizeViewport(ctx, 2, 1)
				if e != context.DeadlineExceeded || r.State != terminal.ViewportNotSent || r.Sequence != 0 {
					t.Fatal("queued resize cancellation became uncertain", r, e)
				}
			}
			cancel()
			if e := c.Acknowledge(context.Background(), v.Header().Epoch, v.Header().Seq); e != nil {
				t.Fatal("unchanged baseline not restored", e)
			}
			unlock()
			if e := <-original; e != nil {
				t.Fatal("observer cancellation altered original input", e)
			}
			if r, e := c.SubmitText(context.Background(), "after"); e != nil || r.State != terminal.InputWritten {
				t.Fatal("original input route not restored", e)
			}
		})
	}
}
