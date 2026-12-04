package terminal_test

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type delayedEventReceiptReturn struct {
	net.Conn
	kind    string
	arrived chan struct{}
	release <-chan struct{}
	once    sync.Once
}

func (c *delayedEventReceiptReturn) Write(p []byte) (int, error) {
	n, e := c.Conn.Write(p)
	if n == len(p) && bytes.Contains(p, []byte(`"type":"`+c.kind+`"`)) {
		c.once.Do(func() { close(c.arrived) })
		<-c.release
	}
	return n, e
}
func TestV2EventReceiptsRequireActualWriteCompletion(t *testing.T) {
	for _, kind := range []string{"event_received", "event_consumed"} {
		t.Run(kind, func(t *testing.T) {
			releaseWrite := make(chan struct{})
			var once sync.Once
			release := func() { once.Do(func() { close(releaseWrite) }) }
			defer release()
			arrived := make(chan struct{})
			c, v := openSyntheticV2(t, func(conn net.Conn) net.Conn {
				return &delayedEventReceiptReturn{Conn: conn, kind: kind, arrived: arrived, release: releaseWrite}
			}, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
				if e := eventSubscriptionPeer(peer, d, r); e != nil {
					return e
				}
				if e := writeSyntheticV2(peer, wirev2.Event, 4, syntheticEvent(1, 1, "public write fence")); e != nil {
					return e
				}
				for _, want := range []string{"event_received", "event_consumed"} {
					got, seq, e := readEventControl(d, r)
					if e != nil {
						return untilEOF(e)
					}
					if got != want || seq != 1 {
						return errors.New("receipt fence order or multiplicity changed")
					}
				}
				return untilSyntheticClose(d, r)
			})
			enableEventClient(t, c, v)
			ctx, stop := context.WithTimeout(context.Background(), 3*time.Second)
			defer stop()
			event, e := c.NextEvent(ctx)
			if e != nil {
				t.Fatal(e)
			}
			defer event.Release()
			completed := make(chan error, 1)
			go func() { completed <- c.ConsumeEvent(ctx, event, terminal.EventRejected) }()
			select {
			case <-arrived:
			case <-ctx.Done():
				t.Fatal("original receipt did not reach controlled Write return")
			}
			timer := time.NewTimer(50 * time.Millisecond)
			select {
			case e := <-completed:
				timer.Stop()
				t.Fatal("native receipt observation retired unfinished original Write", e)
			case <-timer.C:
			}
			release()
			if e := <-completed; e != nil {
				t.Fatal(e)
			}
			if event.Text() != "public write fence" {
				t.Fatal("receipt completion invalidated external owner")
			}
		})
	}
}
