package terminal_test

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestV2ConnectionRequiresExactLocalRunAndCannotRebindAfterRevocation(t *testing.T) {
	acked := make(chan struct{})
	core, first := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		q, e := readSyntheticV2(d, r)
		if e != nil || q.Type != "view_ack" {
			return fmt.Errorf("expected applied ACK: %v", e)
		}
		close(acked)
		return untilSyntheticClose(d, r)
	})
	c, e := terminal.NewPSMuxV2Connection(core, first, "logical-session", "run-A")
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	target := terminal.ViewTarget{SessionID: "logical-session", RunID: "run-A", Generation: 7, DeletionGeneration: 3}
	wrong := target
	wrong.RunID = "run-B"
	if c.BindViewTarget(wrong) == nil {
		t.Fatal("foreign Run obtained local authority")
	}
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
	waitInputSignal(t, acked)
	c.RevokeViewTarget()
	if c.BindViewTarget(target) == nil {
		t.Fatal("old generation regained authority")
	}
	if c.SendText(context.Background(), "must not send") == nil {
		t.Fatal("revoked target accepted input")
	}
}

func TestV2AppliedScreenQueuesAckWithoutBlockingUIOrWaitingForMoreInput(t *testing.T) {
	read := make(chan struct{})
	acked := make(chan struct{})
	core, first := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		<-read
		q, e := readSyntheticV2(d, r)
		if e != nil {
			return e
		}
		if q.Type != "view_ack" {
			return fmt.Errorf("expected applied-view ACK")
		}
		close(acked)
		_, e = d.NextControl(r)
		if errors.Is(e, io.EOF) {
			return nil
		}
		return fmt.Errorf("duplicate or unexpected message after applied ACK: %v", e)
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
	returned := make(chan error, 1)
	go func() { returned <- c.ApplyViewTarget(s, target) }()
	select {
	case e = <-returned:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(250 * time.Millisecond):
		close(read)
		t.Fatal("applying UI screen blocked on socket")
	}
	close(read)
	waitInputSignal(t, acked)
	if e = c.ApplyViewTarget(s, target); e != nil {
		t.Fatal("duplicate local application should be idempotent", e)
	}
	c.Close()
}

func TestV2ConnectionSendsTextEnterBackTabAndPasteExactlyOnceAfterUIApply(t *testing.T) {
	type want struct{ op, payload string }
	wants := []want{{"text", "界🐈"}, {"keys", "Enter"}, {"keys", "BTab"}, {"paste", "one\r\ntwo\n"}}
	core, first := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		ack, e := readSyntheticV2(d, r)
		if e != nil || ack.Type != "view_ack" {
			return fmt.Errorf("input preceded applied ACK: %v", e)
		}
		message, total := uint64(3), uint64(0)
		for index, w := range wants {
			m, e := d.Next(r)
			if e != nil {
				return e
			}
			if m.Kind != wirev2.Input {
				return fmt.Errorf("not input")
			}
			var raw struct {
				ID      uint64 `json:"request_id"`
				Seq     uint64 `json:"input_seq"`
				Op      string `json:"operation"`
				Payload string `json:"payload_b64"`
			}
			if e = json.Unmarshal(m.Data, &raw); e != nil {
				return e
			}
			payload, e := base64.StdEncoding.DecodeString(raw.Payload)
			if e != nil || raw.Seq != uint64(index+1) || raw.Op != w.op || string(payload) != w.payload {
				return fmt.Errorf("wrong input semantics at %d", index)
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
		_, e = d.Next(r)
		if errors.Is(e, io.EOF) {
			return nil
		}
		return fmt.Errorf("unexpected duplicate input: %v", e)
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
	screen, e := c.Next(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer screen.Release()
	sent := make(chan error, 1)
	go func() { sent <- c.SendText(context.Background(), wants[0].payload) }()
	select {
	case e = <-sent:
		t.Fatal("input returned before UI applied screen", e)
	case <-time.After(20 * time.Millisecond):
	}
	if e = c.ApplyViewTarget(screen, target); e != nil {
		t.Fatal(e)
	}
	if e = <-sent; e != nil {
		t.Fatal(e)
	}
	for _, key := range []terminal.KeyEvent{{Identity: terminal.IdentityEnter, Text: "\r"}, {Identity: terminal.IdentityTab, Mod: terminal.KeyShift}} {
		if e = c.SendKeyEvent(context.Background(), key); e != nil {
			t.Fatal(e)
		}
	}
	if e = c.Paste(context.Background(), wants[3].payload); e != nil {
		t.Fatal(e)
	}
	if e = c.DrainInputs(context.Background()); e != nil {
		t.Fatal(e)
	}
	c.Close()
}

func TestV2ConnectionPrepaysAdapterOwnerAndReturnsUnusedFirstViewOnClose(t *testing.T) {
	core, first := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error { return untilSyntheticClose(d, r) })
	budget := first.ProjectionBudget()
	before := budget.Used()
	c, e := terminal.NewPSMuxV2Connection(core, first, "s", "r")
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	if budget.Used() <= before {
		t.Fatal("adapter owners were not prepaid")
	}
	c.Close()
	waitV2Stopped(t, core)
	if budget.Used() != 0 {
		t.Fatal("unbound/unused adapter retained first-view memory", budget.Used())
	}
}

func TestV2ConnectionPreservesOriginalCoreFailureWhileWaitingForScreen(t *testing.T) {
	failed := make(chan struct{})
	applied := make(chan struct{})
	core, first := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		q, e := readSyntheticV2(d, r)
		if e != nil || q.Type != "view_ack" {
			return fmt.Errorf("no applied ACK")
		}
		// Custody ACK no longer implies Model.Update ran. Inject this test's
		// post-presentation failure at its actual intended boundary.
		<-applied
		if e = writeSyntheticV2(peer, wirev2.Control, 3, []byte(`{"schema":1,"type":"failed","phase":"endpoint","reason":"producer-timeout","declared":123,"read":17}`)); e != nil {
			return e
		}
		close(failed)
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
	close(applied)
	waitInputSignal(t, failed)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if e = core.Probe(ctx, 7); e == nil {
		t.Fatal("core failure not delivered")
	}
	_, e = c.Next(ctx)
	var failure *wirev2.Error
	if !errors.As(e, &failure) || failure.Phase != "peer-endpoint" || failure.Reason != "producer-timeout" || failure.Declared != 123 || failure.Read != 17 {
		t.Fatal("adapter replaced first structural cause", e)
	}
}
