package terminal_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"net"
	"strings"
	"testing"
	"time"
)

func TestConnectionRejectedMutationRebuildsWithoutPeriodicRefresh(t *testing.T) {
	for _, test := range []struct {
		name       string
		features   wirev2.Features
		copy       bool
		subscribed bool
		send       func(*terminal.PSMuxV2Connection, context.Context) error
	}{
		{"copy-key", wirev2.CopyState | wirev2.CopyInteraction, true, true, func(c *terminal.PSMuxV2Connection, ctx context.Context) error { return c.SendText(ctx, "x") }},
		{"copy-enter", wirev2.CopyState, false, false, func(c *terminal.PSMuxV2Connection, ctx context.Context) error { return c.EnterCopyMode(ctx) }},
		{"viewport", wirev2.Viewport, false, false, func(c *terminal.PSMuxV2Connection, ctx context.Context) error { return c.Resize(ctx, 4, 1) }},
	} {
		t.Run(test.name, func(t *testing.T) {
			initial := syntheticV2View(1, "x")
			if test.copy {
				initial = []byte(strings.Replace(string(initial), `"copy_mode":false`, `"copy_mode":true`, 1))
			}
			core, first := openSyntheticV2FeaturesFrame(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt|test.features, initial, func(p net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
				if _, e := readSyntheticV2(d, r); e != nil {
					return e
				}
				message := uint64(3)
				if test.subscribed {
					sub, e := readSyntheticV2(d, r)
					if e != nil || sub.Type != "event_subscribe" {
						return fmt.Errorf("subscription missing")
					}
					if e = writeSyntheticV2(p, wirev2.Control, message, []byte(fmt.Sprintf(`{"schema":1,"type":"event_subscription","request_id":%d,"binding":"%x","enabled":true}`, sub.Request, syntheticV2Scope.Binding))); e != nil {
						return e
					}
					message++
				}
				m, e := d.Next(r)
				if e != nil {
					return e
				}
				var q struct {
					ID  uint64 `json:"request_id"`
					Seq uint64 `json:"input_seq"`
				}
				if e = json.Unmarshal(m.Data, &q); e != nil {
					return e
				}
				if e = writeSyntheticV2(p, wirev2.Control, message, []byte(fmt.Sprintf(`{"schema":1,"type":"input_rejected","request_id":%d,"input_seq":%d,"binding":"%x","queued_items":0,"reason":"mode-refused"}`, q.ID, q.Seq, syntheticV2Scope.Binding))); e != nil {
					return e
				}
				message++
				if e = inputCredit(p, message, q.Seq, uint64(len(m.Data))); e != nil {
					return e
				}
				message++
				ck, e := readSyntheticV2(d, r)
				if e != nil {
					return e
				}
				if ck.Type != "checkpoint" {
					return fmt.Errorf("rejection skipped new baseline")
				}
				if e = writeSyntheticV2(p, wirev2.Control, message, []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint_result","request_id":%d,"binding":"%x","view_epoch":2,"seq":2}`, ck.Request, syntheticV2Scope.Binding))); e != nil {
					return e
				}
				message++
				frame := strings.Replace(string(initial), `"view_epoch":1,"seq":1`, `"view_epoch":2,"seq":2`, 1)
				if e = writeSyntheticV2(p, wirev2.View, message, []byte(frame)); e != nil {
					return e
				}
				message++
				if ack, err := readSyntheticV2(d, r); err != nil || ack.Type != "view_ack" {
					return fmt.Errorf("new baseline not acknowledged")
				}
				following, err := d.Next(r)
				if err != nil {
					return err
				}
				var input struct {
					ID      uint64 `json:"request_id"`
					Seq     uint64 `json:"input_seq"`
					Op      string `json:"operation"`
					Payload string `json:"payload_b64"`
				}
				if err = json.Unmarshal(following.Data, &input); err != nil {
					return err
				}
				if following.Kind != wirev2.Input || input.ID <= q.ID || input.Seq != q.Seq+1 || input.Payload != "bmV4dA==" {
					return fmt.Errorf("rejected input replayed or later input changed")
				}
				if test.copy {
					if input.Op != "copy" {
						return fmt.Errorf("new copy input escaped to PTY")
					}
					if err = writeSyntheticV2(p, wirev2.Control, message, []byte(fmt.Sprintf(`{"schema":1,"type":"copy_state_result","request_id":%d,"input_seq":%d,"binding":"%x","cols":1,"rows":1,"copy_mode":true,"scroll_offset":0,"yank_event_id":0}`, input.ID, input.Seq, syntheticV2Scope.Binding))); err != nil {
						return err
					}
					message++
				} else {
					if input.Op != "text" {
						return fmt.Errorf("ordinary input route changed")
					}
					for _, kind := range []string{"received", "input_written"} {
						items := 0
						if kind == "input_written" {
							items = 1
						}
						if err = writeSyntheticV2(p, wirev2.Control, message, []byte(fmt.Sprintf(`{"schema":1,"type":"%s","request_id":%d,"input_seq":%d,"binding":"%x","queued_items":%d,"reason":""}`, kind, input.ID, input.Seq, syntheticV2Scope.Binding, items))); err != nil {
							return err
						}
						message++
					}
				}
				if err = inputCredit(p, message, input.Seq, uint64(len(m.Data)+len(following.Data))); err != nil {
					return err
				}
				return untilSyntheticClose(d, r)
			})
			c, e := terminal.NewPSMuxV2Connection(core, first, "s", "r")
			if e != nil {
				t.Fatal(e)
			}
			defer c.Close()
			target := terminal.ViewTarget{SessionID: "s", RunID: "r", Generation: 1}
			if e = c.BindViewTarget(target); e != nil {
				t.Fatal(e)
			}
			if test.subscribed {
				if e = c.EnableHostClipboard(target); e != nil {
					t.Fatal(e)
				}
			}
			ctx, stop := context.WithTimeout(context.Background(), time.Second)
			defer stop()
			screen, e := c.Next(ctx)
			if e != nil {
				t.Fatal(e)
			}
			defer screen.Release()
			if e = c.ApplyViewTarget(screen, target); e != nil {
				t.Fatal(e)
			}
			if e = test.send(c, ctx); !errors.Is(e, terminal.ErrInputNotSent) {
				t.Fatal("missing known rejection", e)
			}
			// No Refresh call: even a rejected wire mutation spent the old view credit.
			next, e := c.Next(ctx)
			if e != nil {
				t.Fatal("rejected mutation waits for unrelated periodic refresh", e)
			}
			defer next.Release()
			if e = c.ApplyViewTarget(next, target); e != nil {
				t.Fatal(e)
			}
			if e = c.SendText(ctx, "next"); e != nil {
				t.Fatal("new input after rejected mutation unavailable", e)
			}
		})
	}
}
