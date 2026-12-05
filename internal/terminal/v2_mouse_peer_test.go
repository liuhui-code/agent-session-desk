package terminal_test

import (
	"bufio"
	"context"
	"encoding/json"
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

func TestV2MouseUsesOneGestureAndOneOrderedRecordPerRealEvent(t *testing.T) {
	actions := []string{"press", "drag", "release", "hover", "wheel-up", "wheel-down"}
	core, first := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.ProgramMouse, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		ack, e := readSyntheticV2(d, r)
		if e != nil || ack.Type != "view_ack" {
			return fmt.Errorf("no applied ACK: %v", e)
		}
		message, total, gesture := uint64(3), uint64(0), uint64(0)
		for i, action := range actions {
			m, e := d.Next(r)
			if e != nil {
				return e
			}
			var raw struct {
				ID    uint64 `json:"request_id"`
				Seq   uint64 `json:"input_seq"`
				Epoch uint64 `json:"view_epoch"`
				View  uint64 `json:"view_seq"`
				Op    string `json:"operation"`
				Mouse struct {
					Action  string `json:"action"`
					Gesture uint64 `json:"gesture"`
					Mod     uint8  `json:"modifiers"`
				} `json:"mouse"`
			}
			if e = json.Unmarshal(m.Data, &raw); e != nil {
				return e
			}
			if i == 0 {
				gesture = raw.ID
			}
			wantGesture := gesture
			if i >= 3 {
				wantGesture = 0
			}
			if m.Kind != wirev2.Input || raw.Seq != uint64(i+1) || raw.Epoch != 1 || raw.View != 1 || raw.Op != "mouse" || raw.Mouse.Action != action || raw.Mouse.Gesture != wantGesture || raw.Mouse.Mod != 7 {
				return fmt.Errorf("wrong mouse action %d", i)
			}
			q := inputQuery{ID: raw.ID, Seq: raw.Seq, Bytes: len(m.Data)}
			if e = inputReply(peer, message, q, "received"); e != nil {
				return e
			}
			message++
			if e = inputReply(peer, message, q, "input_written"); e != nil {
				return e
			}
			message++
			total += uint64(len(m.Data))
			if e = inputCredit(peer, message, raw.Seq, total); e != nil {
				return e
			}
			message++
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
	s, e := c.Next(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Release()
	if e = c.ApplyViewTarget(s, target); e != nil {
		t.Fatal(e)
	}
	for _, action := range []string{"down", "drag", "up", "move", "wheel-up", "wheel-down"} {
		button := "left"
		if action == "move" || action == "wheel-up" || action == "wheel-down" {
			button = "none"
		}
		if e = c.Mouse(context.Background(), action, button, 7, 0, 0); e != nil {
			t.Fatal(action, e)
		}
	}
	c.Close()
}

func TestV2WrittenMouseHoldBlocksStateMutationUntilRealRelease(t *testing.T) {
	core, first := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.ProgramMouse|wirev2.Viewport|wirev2.CopyState, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		q, e := readSyntheticV2(d, r)
		if e != nil || q.Type != "view_ack" {
			return fmt.Errorf("no ACK")
		}
		message, total := uint64(3), uint64(0)
		for i, operation := range []string{"mouse", "text", "mouse"} {
			m, e := d.Next(r)
			if e != nil {
				return e
			}
			var q struct {
				ID  uint64 `json:"request_id"`
				Seq uint64 `json:"input_seq"`
				Op  string `json:"operation"`
			}
			if e = json.Unmarshal(m.Data, &q); e != nil || q.Op != operation {
				return fmt.Errorf("state mutation overtook held gesture: %v", e)
			}
			input := inputQuery{ID: q.ID, Seq: q.Seq, Bytes: len(m.Data)}
			if q.Seq != uint64(i+1) {
				return fmt.Errorf("wrong input order")
			}
			if e = inputReply(peer, message, input, "received"); e != nil {
				return e
			}
			message++
			if e = inputReply(peer, message, input, "input_written"); e != nil {
				return e
			}
			message++
			total += uint64(len(m.Data))
			if e = inputCredit(peer, message, q.Seq, total); e != nil {
				return e
			}
			message++
		}
		return untilSyntheticClose(d, r)
	})
	c, e := terminal.NewPSMuxV2Connection(core, first, "s", "r")
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	target := terminal.ViewTarget{SessionID: "s", RunID: "r", Generation: 1}
	if e = c.BindViewTarget(target); e != nil {
		t.Fatal(e)
	}
	s, e := c.Next(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Release()
	if e = c.ApplyViewTarget(s, target); e != nil {
		t.Fatal(e)
	}
	if e = c.Mouse(ctx, "down", "left", 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	if e = c.Resize(ctx, 1, 1); !errors.Is(e, terminal.ErrInputNotSent) {
		t.Fatal("resize did not preserve held gesture", e)
	}
	if e = c.EnterCopyMode(ctx); !errors.Is(e, terminal.ErrInputNotSent) {
		t.Fatal("copy did not preserve held gesture", e)
	}
	if e = c.SendText(ctx, "public"); e != nil {
		t.Fatal("rejected mutation closed ordinary input", e)
	}
	if e = c.Mouse(ctx, "up", "left", 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	c.Close()
}

func TestV2ExternalViewEpochChangeRevokesHeldGestureWithoutSyntheticUp(t *testing.T) {
	core, first := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.ProgramMouse, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		ack, e := readSyntheticV2(d, r)
		if e != nil || ack.Type != "view_ack" {
			return fmt.Errorf("no ACK")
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
		input := inputQuery{ID: q.ID, Seq: q.Seq, Bytes: len(m.Data)}
		if e = inputReply(peer, 3, input, "received"); e != nil {
			return e
		}
		if e = inputReply(peer, 4, input, "input_written"); e != nil {
			return e
		}
		if e = inputCredit(peer, 5, q.Seq, uint64(len(m.Data))); e != nil {
			return e
		}
		checkpoint, e := readSyntheticV2(d, r)
		if e != nil || checkpoint.Type != "checkpoint" {
			return fmt.Errorf("no checkpoint")
		}
		body := []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint_result","request_id":%d,"view_epoch":2,"seq":2,"binding":"%x"}`, checkpoint.Request, syntheticV2Scope.Binding))
		if e = writeSyntheticV2(peer, wirev2.Control, 6, body); e != nil {
			return e
		}
		view := []byte(strings.NewReplacer(`"view_epoch":1`, `"view_epoch":2`, `"cols":1`, `"cols":2`).Replace(string(syntheticV2View(2, "x"))))
		if e = writeSyntheticV2(peer, wirev2.View, 7, view); e != nil {
			return e
		}
		// The closed client sends neither ACK nor invented release in the new epoch.
		_, e = d.Next(r)
		if errors.Is(e, io.EOF) {
			return nil
		}
		return fmt.Errorf("old gesture emitted more work: %v", e)
	})
	defer core.Close()
	defer first.Release()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	h := first.Header()
	if e := core.Acknowledge(ctx, h.Epoch, h.Seq); e != nil {
		t.Fatal(e)
	}
	if r, e := core.SubmitMouse(ctx, wirev2.MouseCommand{Action: wirev2.MousePress}); e != nil || r.State != terminal.InputWritten {
		t.Fatal(r, e)
	}
	next, e := core.Checkpoint(ctx)
	if next != nil {
		next.Release()
		t.Fatal("new epoch gained old gesture authority")
	}
	var failure *wirev2.Error
	if !errors.As(e, &failure) || failure.Phase != "mouse" || failure.Reason != "view-changed" {
		t.Fatal("held gesture survived epoch change", e)
	}
	if first.Header().Seq != 1 {
		t.Fatal("old complete view was mutated")
	}
}
