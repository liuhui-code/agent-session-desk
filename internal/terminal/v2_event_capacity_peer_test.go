package terminal_test

import (
	"bufio"
	"context"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestV2EventPendingQueueBoundsCountAndEncodedBytes(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		accepted   int
	}{{"count", "public bounded queue", 64}, {"bytes", strings.Repeat("A", 32768), 5}} {
		t.Run(tc.name, func(t *testing.T) {
			full := make(chan struct{})
			overflow := make(chan struct{})
			defer close(overflow)
			c, v := openSyntheticV2(t, nil, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
				if e := eventSubscriptionPeer(peer, d, r); e != nil {
					return e
				}
				for seq := uint64(1); seq <= uint64(tc.accepted); seq++ {
					if e := writeSyntheticV2(peer, wirev2.Event, seq+3, syntheticEvent(seq, seq, tc.text)); e != nil {
						return untilEOF(e)
					}
				}
				close(full)
				<-overflow
				seq := uint64(tc.accepted + 1)
				if e := writeSyntheticV2(peer, wirev2.Event, seq+3, syntheticEvent(seq, seq, tc.text)); e != nil {
					return untilEOF(e)
				}
				return untilSyntheticClose(d, r)
			})
			enableEventClient(t, c, v)
			select {
			case <-full:
			case <-time.After(time.Second):
				t.Fatal("bounded source did not deliver admissible queue")
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			retained, e := c.NextEvent(ctx)
			if e != nil {
				t.Fatal(e)
			}
			defer retained.Release()
			// Release the overflow gate without using it as a second deferred close.
			overflow <- struct{}{}
			timer := time.NewTimer(time.Second)
			defer timer.Stop()
			for c.ControlHealth().State != "failed" {
				select {
				case <-c.HealthChanges():
				case <-timer.C:
					t.Fatal("event quota did not close only this binding")
				}
			}
			failure := c.ControlHealth().Failure
			if failure == nil || !strings.Contains(failure.Error(), "event: capacity") {
				t.Fatal("queue limit lost its precise cause", failure)
			}
			c.Close()
			if retained.Text() != tc.text {
				t.Fatal("failure invalidated a retained read-only intent")
			}
		})
	}
}
