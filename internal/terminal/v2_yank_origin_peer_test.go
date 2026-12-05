package terminal_test

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func syntheticYank(seq, event, request uint64) []byte {
	s := string(syntheticEvent(seq, event, "public original yank"))
	s = strings.NewReplacer(`"source":"program_osc52"`, `"source":"user_yank"`, `"audience":"pane_subscribers"`, `"audience":"origin_binding"`, `"request_id":0`, fmt.Sprintf(`"request_id":%d`, request)).Replace(s)
	return []byte(s)
}
func TestUserYankWaitsForOriginalCopyResultInEitherWireOrder(t *testing.T) {
	for _, eventFirst := range []bool{true, false} {
		t.Run(fmt.Sprint(eventFirst), func(t *testing.T) {
			first := make(chan struct{})
			resume := make(chan struct{})
			c, v := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.CopyState|wirev2.CopyInteraction, func(p net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
				if e := eventSubscriptionPeer(p, d, r); e != nil {
					return e
				}
				q, e := readInputQuery(d, r)
				if e != nil {
					return e
				}
				event := syntheticYank(1, 7, q.ID)
				result := []byte(fmt.Sprintf(`{"schema":1,"type":"copy_state_result","request_id":%d,"input_seq":%d,"binding":"%x","cols":1,"rows":1,"copy_mode":false,"scroll_offset":0,"yank_event_id":7}`, q.ID, q.Seq, syntheticV2Scope.Binding))
				if eventFirst {
					e = writeSyntheticV2(p, wirev2.Event, 4, event)
				} else {
					e = writeSyntheticV2(p, wirev2.Control, 4, result)
					if e == nil {
						e = inputCredit(p, 5, q.Seq, uint64(q.Bytes))
					}
				}
				if e != nil {
					return e
				}
				close(first)
				<-resume
				if eventFirst {
					e = writeSyntheticV2(p, wirev2.Control, 5, result)
					if e == nil {
						e = inputCredit(p, 6, q.Seq, uint64(q.Bytes))
					}
				} else {
					e = writeSyntheticV2(p, wirev2.Event, 6, event)
				}
				if e != nil {
					return e
				}
				return hostReceiptsOnly(d, r)
			})
			enableEventClient(t, c, v)
			result := make(chan error, 1)
			go func() {
				_, e := c.CopyStateCommand(context.Background(), wirev2.CopyCommand{Action: wirev2.CopyKey, Text: "Enter"})
				result <- e
			}()
			<-first
			if eventFirst {
				ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
				if event, e := c.NextEvent(ctx); !errors.Is(e, context.DeadlineExceeded) {
					if event != nil {
						event.Release()
					}
					cancel()
					close(resume)
					t.Fatal("unconfirmed source gained host authority", e)
				}
				cancel()
			} else {
				if e := <-result; e != nil {
					close(resume)
					t.Fatal(e)
				}
			}
			close(resume)
			if eventFirst {
				if e := <-result; e != nil {
					t.Fatal(e)
				}
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			event, e := c.NextEvent(ctx)
			if e != nil {
				t.Fatal(e)
			}
			defer event.Release()
			if event.Header().RequestID == 0 || event.Header().Source != "user_yank" {
				t.Fatal("lost original requester")
			}
			if e = c.ConsumeEvent(ctx, event, terminal.EventRejected); e != nil {
				t.Fatal(e)
			}
		})
	}
}

func TestMalformedYankCorrelationNeverBecomesAHoldableHostEvent(t *testing.T) {
	for _, kind := range []string{"foreign-request", "different-event", "zero-event", "missing-result-evidence"} {
		t.Run(kind, func(t *testing.T) {
			c, v := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.CopyState|wirev2.CopyInteraction, func(p net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
				expectedClose := func(e error) error {
					if errors.Is(e, io.EOF) || errors.Is(e, io.ErrUnexpectedEOF) || errors.Is(e, io.ErrClosedPipe) || errors.Is(e, net.ErrClosed) {
						return nil
					}
					return e
				}
				if e := eventSubscriptionPeer(p, d, r); e != nil {
					return e
				}
				q, e := readInputQuery(d, r)
				if e != nil {
					return e
				}
				request := q.ID
				if kind == "foreign-request" {
					request++
				}
				if e = writeSyntheticV2(p, wirev2.Event, 4, syntheticYank(1, 7, request)); e != nil {
					return expectedClose(e)
				}
				event := uint64(7)
				if kind == "different-event" {
					event = 8
				}
				if kind == "zero-event" {
					event = 0
				}
				suffix := fmt.Sprintf(`,"yank_event_id":%d`, event)
				if kind == "missing-result-evidence" {
					suffix = ""
				}
				reply := []byte(fmt.Sprintf(`{"schema":1,"type":"copy_state_result","request_id":%d,"input_seq":%d,"binding":"%x","cols":1,"rows":1,"copy_mode":false,"scroll_offset":0%s}`, q.ID, q.Seq, syntheticV2Scope.Binding, suffix))
				if e = writeSyntheticV2(p, wirev2.Control, 5, reply); e != nil {
					return expectedClose(e)
				}
				return expectedClose(untilSyntheticClose(d, r))
			})
			enableEventClient(t, c, v)
			_, e := c.CopyStateCommand(context.Background(), wirev2.CopyCommand{Action: wirev2.CopyKey, Text: "Enter"})
			if e == nil || !strings.Contains(e.Error(), "event:") {
				t.Fatal("bad origin did not preserve its explicit first cause", e)
			}
			ctx, stop := context.WithTimeout(context.Background(), time.Second)
			defer stop()
			event, e := c.NextEvent(ctx)
			if e == nil || event != nil {
				if event != nil {
					event.Release()
				}
				t.Fatal("malformed correlation obtained a host payload")
			}
			c.Close()
			v.Release()
			if v.ProjectionBudget().Used() != 0 {
				t.Fatal("rejected origin leaked payload budget")
			}
		})
	}
}
