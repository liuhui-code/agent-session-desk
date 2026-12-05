package terminal_test

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"net"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func syntheticLineView(seq, base uint64, text string) []byte {
	data := syntheticV2View(seq, text)
	data = bytes.Replace(data, []byte(`"type":"checkpoint"`), []byte(`"type":"delta"`), 1)
	data = bytes.Replace(data, []byte(`"base_seq":0`), []byte(fmt.Sprintf(`"base_seq":%d`, base)), 1)
	return bytes.Replace(data, []byte(`"rows_v2":[{"runs":`), []byte(`"changes":[{"row":0,"runs":`), 1)
}

func TestV2LineUpdateRequiresOwnAcknowledgementAndKeepsOldOwner(t *testing.T) {
	features := wirev2.BaseFeatures | wirev2.InputReceipt | wirev2.CopyState | wirev2.LineDelta
	c, first := openSyntheticV2Features(t, nil, features, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		ack, err := readSyntheticV2(d, r)
		if err != nil || ack.Type != "view_ack" {
			return fmt.Errorf("initial ACK missing")
		}
		update, err := readSyntheticV2(d, r)
		if err != nil || update.Type != "view_update" {
			return fmt.Errorf("update missing")
		}
		result := []byte(fmt.Sprintf(`{"schema":1,"type":"view_update_result","request_id":%d,"view_epoch":1,"seq":2,"binding":"%x"}`, update.Request, syntheticV2Scope.Binding))
		if err = writeSyntheticV2(peer, wirev2.Control, 3, result); err != nil {
			return err
		}
		if err = writeSyntheticV2(peer, wirev2.View, 4, syntheticLineView(2, 1, "z")); err != nil {
			return err
		}
		return untilSyntheticClose(d, r)
	})
	if _, err := c.Update(context.Background()); err == nil {
		t.Fatal("unACKed baseline allowed update")
	}
	h := first.Header()
	if err := c.Acknowledge(context.Background(), h.Epoch, h.Seq); err != nil {
		t.Fatal(err)
	}
	next, err := c.Update(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer next.Release()
	if next.Header().Delta || next.Rows()[0].Runs[0].Text != "z" || first.Rows()[0].Runs[0].Text != "x" {
		t.Fatal("partial or mutated complete image")
	}
	if _, err = c.Update(context.Background()); err == nil {
		t.Fatal("pending image ACK skipped")
	}
	line := c.ViewTransferStats()
	if line.Deltas != 1 {
		t.Fatal("delta not recorded")
	}
	budget := first.ProjectionBudget()
	c.Close()
	first.Release()
	next.Release()
	if budget.Used() != 0 {
		t.Fatal("closed reader retained encoded baseline", budget.Used())
	}
}

func TestV2LinePeerRejectsWrongBaseAndWrongResultKind(t *testing.T) {
	for _, kind := range []string{"bad-base", "wrong-result", "unselected"} {
		t.Run(kind, func(t *testing.T) {
			features := wirev2.BaseFeatures | wirev2.InputReceipt | wirev2.CopyState
			if kind != "unselected" {
				features |= wirev2.LineDelta
			}
			c, first := openSyntheticV2Features(t, nil, features, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
				if _, err := readSyntheticV2(d, r); err != nil {
					return err
				}
				q, err := readSyntheticV2(d, r)
				if err != nil {
					return err
				}
				resultKind := "view_update_result"
				if kind == "wrong-result" || kind == "unselected" {
					resultKind = "checkpoint_result"
				}
				result := []byte(fmt.Sprintf(`{"schema":1,"type":"%s","request_id":%d,"view_epoch":1,"seq":3,"binding":"%x"}`, resultKind, q.Request, syntheticV2Scope.Binding))
				if err = writeSyntheticV2(peer, wirev2.Control, 3, result); err != nil {
					return untilEOF(err)
				}
				if kind == "wrong-result" {
					return untilSyntheticClose(d, r)
				}
				base := uint64(1)
				if kind == "bad-base" {
					base = 2
				}
				if err = writeSyntheticV2(peer, wirev2.View, 4, syntheticLineView(3, base, "z")); err != nil {
					return untilEOF(err)
				}
				return untilSyntheticClose(d, r)
			})
			h := first.Header()
			if err := c.Acknowledge(context.Background(), h.Epoch, h.Seq); err != nil {
				t.Fatal(err)
			}
			v, err := c.Update(context.Background())
			if err == nil || v != nil || first.Rows()[0].Runs[0].Text != "x" || !strings.Contains(c.ControlHealth().State, "failed") {
				t.Fatal("bad delta gained authority", err)
			}
		})
	}
}
