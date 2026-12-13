package terminal_test

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestConnectionRoutesAllCopyInputAtItsAppliedModeBoundary(t *testing.T) {
	for _, test := range []struct {
		name, action, text string
		send               func(terminal.Connection, context.Context) error
		resume             bool
	}{
		{"text", "text", "/public 界", func(c terminal.Connection, ctx context.Context) error { return c.SendText(ctx, "/public 界") }, false},
		{"paste", "exit", "", func(c terminal.Connection, ctx context.Context) error { return c.Paste(ctx, "query\r\n界") }, true},
		{"Enter", "key", "Enter", func(c terminal.Connection, ctx context.Context) error {
			return c.SendKeyEvent(ctx, terminal.KeyEvent{Identity: terminal.IdentityEnter, Text: "\r"})
		}, false},
		{"CtrlC", "key", "C-c", func(c terminal.Connection, ctx context.Context) error {
			return c.SendKeyEvent(ctx, terminal.KeyEvent{Key: "c", Mod: terminal.KeyCtrl})
		}, false},
		{"CtrlCNamed", "key", "C-c", func(c terminal.Connection, ctx context.Context) error { return c.SendKey(ctx, "C-c") }, false},
		{"UnselectedCtrlC", "exit", "", func(c terminal.Connection, ctx context.Context) error { return c.SendKey(ctx, "C-c") }, true},
		{"BackTab", "key", "BTab", func(c terminal.Connection, ctx context.Context) error {
			return c.SendKeyEvent(ctx, terminal.KeyEvent{Identity: terminal.IdentityTab, Mod: terminal.KeyShift})
		}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			initial := []byte(strings.Replace(string(syntheticV2View(1, "x")), `"copy_mode":false`, `"copy_mode":true`, 1))
			if strings.HasPrefix(test.name, "CtrlC") {
				initial = []byte(strings.Replace(string(initial), `"scroll_offset":0`, `"scroll_offset":0,"selection":{"start_row":0,"start_col":0,"end_row":0,"end_col":0,"mode":"char"}`, 1))
			}
			core, first := openSyntheticV2FeaturesFrame(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.CopyState|wirev2.CopyInteraction, initial, func(p net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
				if _, e := readSyntheticV2(d, r); e != nil {
					return e
				}
				subscribe, e := readSyntheticV2(d, r)
				if e != nil || subscribe.Type != "event_subscribe" {
					return fmt.Errorf("copy input preceded reliable subscription: %s", subscribe.Type)
				}
				if e = writeSyntheticV2(p, wirev2.Control, 3, []byte(fmt.Sprintf(`{"schema":1,"type":"event_subscription","request_id":%d,"binding":"%x","enabled":true}`, subscribe.Request, syntheticV2Scope.Binding))); e != nil {
					return e
				}
				m, e := d.Next(r)
				if e != nil {
					return e
				}
				var q struct {
					ID      uint64 `json:"request_id"`
					Seq     uint64 `json:"input_seq"`
					Op      string `json:"operation"`
					Action  string `json:"copy_action"`
					Payload string `json:"payload_b64"`
				}
				if e = json.Unmarshal(m.Data, &q); e != nil {
					return e
				}
				bytes, e := base64.StdEncoding.DecodeString(q.Payload)
				if e != nil || m.Kind != wirev2.Input || q.Op != "copy" || q.Action != test.action || string(bytes) != test.text {
					return fmt.Errorf("copy input escaped native copy route: op=%s action=%s", q.Op, q.Action)
				}
				reply := []byte(fmt.Sprintf(`{"schema":1,"type":"copy_state_result","request_id":%d,"input_seq":%d,"binding":"%x","cols":1,"rows":1,"copy_mode":true,"scroll_offset":0,"yank_event_id":0}`, q.ID, q.Seq, syntheticV2Scope.Binding))
				if test.resume {
					reply = []byte(strings.Replace(strings.Replace(string(reply), `,"yank_event_id":0`, "", 1), `"copy_mode":true`, `"copy_mode":false`, 1))
				}
				if e = writeSyntheticV2(p, wirev2.Control, 4, reply); e != nil {
					return e
				}
				if e = inputCredit(p, 5, q.Seq, uint64(len(m.Data))); e != nil {
					return e
				}
				// A command must request a new baseline instead of reusing old cells.
				ck, e := readSyntheticV2(d, r)
				if e != nil || ck.Type != "checkpoint" {
					return fmt.Errorf("copy input skipped rebuild")
				}
				if e = writeSyntheticV2(p, wirev2.Control, 6, []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint_result","request_id":%d,"binding":"%x","view_epoch":2,"seq":2}`, ck.Request, syntheticV2Scope.Binding))); e != nil {
					return e
				}
				frame := strings.Replace(string(initial), `"view_epoch":1,"seq":1`, `"view_epoch":2,"seq":2`, 1)
				if test.resume {
					frame = strings.Replace(frame, `"copy_mode":true`, `"copy_mode":false`, 1)
				}
				if e = writeSyntheticV2(p, wirev2.View, 7, []byte(frame)); e != nil {
					return e
				}
				if test.resume {
					ack, e := readSyntheticV2(d, r)
					if e != nil || ack.Type != "view_ack" {
						return fmt.Errorf("paste skipped applied exit baseline")
					}
					next, e := d.Next(r)
					if e != nil {
						return e
					}
					var input struct {
						ID      uint64 `json:"request_id"`
						Seq     uint64 `json:"input_seq"`
						Op      string `json:"operation"`
						Payload string `json:"payload_b64"`
					}
					if e = json.Unmarshal(next.Data, &input); e != nil {
						return e
					}
					data, e := base64.StdEncoding.DecodeString(input.Payload)
					op, payload := "paste", "query\r\n界"
					if test.name == "UnselectedCtrlC" {
						op, payload = "text", "\x03"
					}
					if e != nil || input.Op != op || string(data) != payload || input.Seq != q.Seq+1 {
						return fmt.Errorf("paste duplicated, changed or stayed in copy")
					}
					iq := inputQuery{ID: input.ID, Seq: input.Seq, Bytes: len(next.Data)}
					if e = inputReply(p, 8, iq, "received"); e != nil {
						return e
					}
					if e = inputReply(p, 9, iq, "input_written"); e != nil {
						return e
					}
					if e = inputCredit(p, 10, iq.Seq, uint64(len(m.Data)+len(next.Data))); e != nil {
						return e
					}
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
			consumer, ok := any(c).(interface {
				EnableHostClipboard(terminal.ViewTarget) error
			})
			if !ok {
				t.Fatal("connection has no synchronous scoped host consumer activation")
			}
			if e = consumer.EnableHostClipboard(target); e != nil {
				t.Fatal(e)
			}
			ctx, stop := context.WithTimeout(context.Background(), time.Second)
			defer stop()
			screen, e := c.Next(ctx)
			if e != nil {
				t.Fatal(e)
			}
			defer screen.Release()
			// Deliver before Apply: the route must wait, then use the newly applied mode.
			done := make(chan error, 1)
			go func() { done <- test.send(c, ctx) }()
			if e = c.ApplyViewTarget(screen, target); e != nil {
				t.Fatal(e)
			}
			if !test.resume {
				if e = <-done; e != nil {
					t.Fatal(e)
				}
			}
			next, e := c.Next(ctx)
			if e != nil {
				t.Fatal(e)
			}
			defer next.Release()
			if next.CopyMode == test.resume {
				t.Fatal("wrong native mode after operation")
			}
			if test.resume {
				select {
				case e := <-done:
					t.Fatal("paste returned before exit screen applied", e)
				default:
				}
				if e = c.ApplyViewTarget(next, target); e != nil {
					t.Fatal(e)
				}
				if e = <-done; e != nil {
					t.Fatal(e)
				}
			}
		})
	}
}
