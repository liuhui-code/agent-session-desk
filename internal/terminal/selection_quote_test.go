package terminal_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestSelectionQuoteRejectsProgramClipboardAndLiveScreen(t *testing.T) {
	c, screen, intent, target, _, _ := hostIntentFixture(t, func(_ net.Conn, d *wirev2.Decoder, r *bufio.Reader) error { return hostReceiptsOnly(d, r) })
	if _, ok := intent.SelectionRequestID(); ok {
		t.Fatal("program OSC52 became a selected-text source")
	}
	if _, e := intent.BorrowSelectionQuote(target, 1); e == nil {
		t.Fatal("program clipboard accepted as terminal selection")
	}
	frame, _ := screen.FrameIdentity()
	if id, e := c.RequestSelectionQuote(context.Background(), frame); e == nil || id != 0 {
		t.Fatal("live screen requested a copy key", id, e)
	}
	if _, e := intent.Claim(target); e != nil {
		t.Fatal("refused quote damaged ordinary clipboard custody", e)
	}
	if e := intent.Complete(context.Background(), terminal.EventRequestSent); e != nil {
		t.Fatal(e)
	}
}

func TestSelectionQuoteUsesExactRequestWithoutHostEffect(t *testing.T) {
	for _, eventFirst := range []bool{true, false} {
		t.Run(fmt.Sprint(eventFirst), func(t *testing.T) {
			view := strings.Replace(string(syntheticV2View(1, "x")), `"copy_mode":false`, `"copy_mode":true,"selection":{"start_row":0,"start_col":0,"end_row":0,"end_col":0,"mode":"char"}`, 1)
			subscribed := make(chan struct{})
			core, first := openSyntheticV2FeaturesFrame(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.CopyState|wirev2.CopyInteraction, []byte(view), func(p net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
				if e := eventSubscriptionPeer(p, d, r); e != nil {
					return e
				}
				close(subscribed)
				message, e := d.Next(r)
				if e != nil {
					return e
				}
				var q struct {
					inputQuery
					Operation string
					Action    string `json:"copy_action"`
					Payload   string `json:"payload_b64"`
				}
				if e = json.Unmarshal(message.Data, &q); e != nil {
					return e
				}
				q.Bytes = len(message.Data)
				if message.Kind != wirev2.Input || q.Operation != "copy" || q.Action != "key" || q.Payload != "Qy1j" {
					return fmt.Errorf("selection request escaped scoped native C-c: %+v", q)
				}
				result := []byte(fmt.Sprintf(`{"schema":1,"type":"copy_state_result","request_id":%d,"input_seq":%d,"binding":"%x","cols":1,"rows":1,"copy_mode":true,"scroll_offset":0,"yank_event_id":7}`, q.ID, q.Seq, syntheticV2Scope.Binding))
				if eventFirst {
					if e = writeSyntheticV2(p, wirev2.Event, 4, syntheticYank(1, 7, q.ID)); e != nil {
						return e
					}
					if e = writeSyntheticV2(p, wirev2.Control, 5, result); e != nil {
						return e
					}
				} else {
					if e = writeSyntheticV2(p, wirev2.Control, 4, result); e != nil {
						return e
					}
					if e = writeSyntheticV2(p, wirev2.Event, 5, syntheticYank(1, 7, q.ID)); e != nil {
						return e
					}
				}
				if e = inputCredit(p, 6, q.Seq, uint64(q.Bytes)); e != nil {
					return e
				}
				return hostReceiptsOnly(d, r)
			})
			budget := first.ProjectionBudget()
			c, e := terminal.NewPSMuxV2Connection(core, first, "s", "r")
			if e != nil {
				t.Fatal(e)
			}
			defer c.Close()
			target := terminal.ViewTarget{SessionID: "s", RunID: "r", Generation: 2}
			if e = c.BindViewTarget(target); e != nil {
				t.Fatal(e)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			screen, e := c.Next(ctx)
			if e != nil {
				t.Fatal(e)
			}
			defer screen.Release()
			if e = c.ApplyViewTarget(screen, target); e != nil {
				t.Fatal(e)
			}
			if e = c.EnableHostClipboard(target); e != nil {
				t.Fatal(e)
			}
			intents := make(chan *terminal.HostClipboardIntent, 1)
			go func() { i, _ := c.NextHostClipboard(ctx); intents <- i }()
			<-subscribed
			frame, _ := screen.FrameIdentity()
			stale := frame
			stale.Sequence++
			if id, e := c.RequestSelectionQuote(ctx, stale); id != 0 || e == nil {
				t.Fatal("stale frame requested selection", id, e)
			}
			pressure := budget.Reserve(uint64(wirev2.MaxJSONBudget) - budget.Used() - 256)
			if pressure == nil {
				t.Fatal("could not establish bounded pressure")
			}
			id, refusal := c.RequestSelectionQuote(ctx, frame)
			pressure.Release()
			if id != 0 || !errors.Is(refusal, terminal.ErrInputNotSent) {
				t.Fatal("known refusal would disconnect instead of leaving input unsent", id, refusal)
			}
			id, e = c.RequestSelectionQuote(ctx, frame)
			if e != nil || id == 0 {
				t.Fatal("request", id, e)
			}
			intent := <-intents
			if intent == nil {
				t.Fatal("missing scoped yank")
			}
			if got, ok := intent.SelectionRequestID(); !ok || got != id {
				t.Fatal("wrong origin", got, ok)
			}
			bad := target
			bad.RunID = "other"
			if _, e = intent.BorrowSelectionQuote(bad, id); e == nil {
				t.Fatal("foreign Run borrowed payload")
			}
			if _, e = intent.BorrowSelectionQuote(target, id+1); e == nil {
				t.Fatal("foreign request borrowed payload")
			}
			if text, e := intent.BorrowSelectionQuote(target, id); e != nil || text != "public original yank" {
				t.Fatal("quote", text, e)
			}
			if e = intent.Complete(ctx, terminal.EventRequestSent); e == nil {
				t.Fatal("borrow granted host output permission")
			}
			if e = intent.Complete(ctx, terminal.EventRejected); e != nil {
				t.Fatal(e)
			}
		})
	}
}
