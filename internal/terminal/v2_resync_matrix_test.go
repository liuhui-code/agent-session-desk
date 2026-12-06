package terminal_test

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

const resyncFeatures = wirev2.BaseFeatures | wirev2.InputReceipt | wirev2.CopyState | wirev2.LineDelta | wirev2.ViewResync

func resyncResult(kind string, id, epoch, seq uint64) []byte {
	return []byte(fmt.Sprintf(`{"schema":1,"type":"%s","request_id":%d,"view_epoch":%d,"seq":%d,"binding":"%x"}`, kind, id, epoch, seq, syntheticV2Scope.Binding))
}
func resyncEpoch(data []byte, epoch uint64) []byte {
	return bytes.Replace(data, []byte(`"view_epoch":1`), []byte(fmt.Sprintf(`"view_epoch":%d`, epoch)), 1)
}
func readResyncCommand(d *wirev2.Decoder, r *bufio.Reader, kind string) (syntheticV2Control, error) {
	q, e := readSyntheticV2(d, r)
	if e == nil && q.Type != kind {
		e = fmt.Errorf("expected %s, got %s", kind, q.Type)
	}
	return q, e
}
func ackFirst(t *testing.T, c interface {
	Acknowledge(context.Context, uint64, uint64) error
}, v *wirev2.DecodedView) {
	t.Helper()
	h := v.Header()
	if e := c.Acknowledge(context.Background(), h.Epoch, h.Seq); e != nil {
		t.Fatal(e)
	}
}

func TestV2ResyncAttemptBudgetAndNormalACKReset(t *testing.T) {
	for _, reset := range []bool{false, true} {
		t.Run(fmt.Sprint(reset), func(t *testing.T) {
			c, first := openSyntheticV2Features(t, nil, resyncFeatures, func(p net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
				id, epoch, seq := uint64(3), uint64(1), uint64(1)
				send := func(kind wirev2.Kind, data []byte) error { e := writeSyntheticV2(p, kind, id, data); id++; return e }
				for i := 0; i < 3; i++ {
					if _, e := readResyncCommand(d, r, "view_ack"); e != nil {
						return e
					}
					q, e := readResyncCommand(d, r, "view_update")
					if e != nil {
						return e
					}
					if reset && i == 2 {
						seq++
						if e = send(wirev2.Control, resyncResult("view_update_result", q.Request, epoch, seq)); e != nil {
							return e
						}
						if e = send(wirev2.View, resyncEpoch(syntheticLineView(seq, seq-1, "g"), epoch)); e != nil {
							return e
						}
						if _, e = readResyncCommand(d, r, "view_ack"); e != nil {
							return e
						}
						q, e = readResyncCommand(d, r, "view_update")
						if e != nil {
							return e
						}
					}
					seq += 2
					if e = send(wirev2.Control, resyncResult("view_update_result", q.Request, epoch, seq)); e != nil {
						return e
					}
					if e = send(wirev2.View, resyncEpoch(syntheticLineView(seq, seq-1, "z"), epoch)); e != nil {
						return e
					}
					if !reset && i == 2 {
						return untilSyntheticClose(d, r)
					}
					q, e = readResyncCommand(d, r, "view_resync")
					if e != nil {
						return e
					}
					epoch++
					seq++
					if e = send(wirev2.Control, resyncResult("view_resync_result", q.Request, epoch, seq)); e != nil {
						return e
					}
					if e = send(wirev2.View, resyncEpoch(syntheticV2View(seq, "r"), epoch)); e != nil {
						return e
					}
				}
				return untilSyntheticClose(d, r)
			})
			current := first
			for i := 0; i < 3; i++ {
				ackFirst(t, c, current)
				if reset && i == 2 {
					v, e := c.Update(context.Background())
					if e != nil {
						t.Fatal(e)
					}
					defer v.Release()
					current = v
					ackFirst(t, c, current)
				}
				v, e := c.Update(context.Background())
				if !reset && i == 2 {
					if e == nil || v != nil || !strings.Contains(e.Error(), "attempt-limit") {
						t.Fatal("recovery not bounded", e)
					}
					break
				}
				if e != nil {
					t.Fatal(e)
				}
				defer v.Release()
				current = v
			}
			if first.Rows()[0].Runs[0].Text != "x" {
				t.Fatal("old image mutated")
			}
			if c.ViewTransferStats().Resyncs != map[bool]uint64{false: 2, true: 3}[reset] {
				t.Fatal(c.ViewTransferStats())
			}
		})
	}
}

func TestV2DuplicateLogicalFrameRetiredWithoutAdvancingState(t *testing.T) {
	sent := make(chan struct{})
	c, first := openSyntheticV2Features(t, nil, resyncFeatures, func(p net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if _, e := readResyncCommand(d, r, "view_ack"); e != nil {
			return e
		}
		for _, id := range []uint64{3, 4} {
			if e := writeSyntheticV2(p, wirev2.View, id, syntheticV2View(1, "x")); e != nil {
				return e
			}
		}
		if _, e := readResyncCommand(d, r, "view_ack"); e != nil {
			return e
		}
		close(sent)
		for {
			q, e := readSyntheticV2(d, r)
			if e != nil {
				return untilEOF(e)
			}
			if q.Type == "view_ack" {
				continue
			}
			if q.Type != "view_update" {
				return fmt.Errorf("unexpected command")
			}
			if e = writeSyntheticV2(p, wirev2.Control, 5, resyncResult("view_update_result", q.Request, 1, 2)); e != nil {
				return e
			}
			if e = writeSyntheticV2(p, wirev2.View, 6, syntheticLineView(2, 1, "z")); e != nil {
				return e
			}
			return untilSyntheticClose(d, r)
		}
	})
	ackFirst(t, c, first)
	select {
	case <-sent:
	case <-time.After(time.Second):
		t.Fatal("repeat ACK absent")
	}
	deadline := time.Now().Add(time.Second)
	for c.ViewTransferStats().Ignored < 2 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if c.ControlHealth().ReceivedViewSeq != 1 || c.ViewTransferStats().Ignored != 2 {
		t.Fatal("duplicates advanced state", c.ViewTransferStats())
	}
	v, e := c.Update(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	v.Release()
}

func TestV2ResyncFailuresNeverReplaceLastCompleteImage(t *testing.T) {
	for _, fault := range []string{"binding", "epoch", "delta", "bad-json", "no-response", "no-view", "partial", "cancel"} {
		t.Run(fault, func(t *testing.T) {
			pending := make(chan struct{})
			c, first := openSyntheticV2Features(t, nil, resyncFeatures, func(p net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
				if _, e := readResyncCommand(d, r, "view_ack"); e != nil {
					return e
				}
				q, e := readResyncCommand(d, r, "view_update")
				if e != nil {
					return e
				}
				if e = writeSyntheticV2(p, wirev2.Control, 3, resyncResult("view_update_result", q.Request, 1, 3)); e != nil {
					return e
				}
				if e = writeSyntheticV2(p, wirev2.View, 4, syntheticLineView(3, 2, "z")); e != nil {
					return e
				}
				q, e = readResyncCommand(d, r, "view_resync")
				if e != nil {
					return e
				}
				close(pending)
				if fault == "no-response" || fault == "cancel" {
					return untilSyntheticClose(d, r)
				}
				if e = writeSyntheticV2(p, wirev2.Control, 5, resyncResult("view_resync_result", q.Request, 2, 4)); e != nil {
					return untilEOF(e)
				}
				if fault == "no-view" {
					return untilSyntheticClose(d, r)
				}
				data := resyncEpoch(syntheticV2View(4, "r"), 2)
				switch fault {
				case "binding":
					data = bytes.Replace(data, []byte(`"session_name":"owned"`), []byte(`"session_name":"foreign"`), 1)
				case "epoch":
					data = resyncEpoch(syntheticV2View(4, "r"), 1)
				case "delta":
					data = resyncEpoch(syntheticLineView(4, 3, "r"), 2)
				case "bad-json":
					data = []byte(`{"schema":`)
				case "partial":
					f, _ := wirev2.NewFragments(wirev2.Message{Kind: wirev2.View, ID: 6, Data: data})
					rec, _ := f.Next()
					var encoded bytes.Buffer
					wirev2.WriteRecord(&encoded, rec)
					record := encoded.Bytes()
					if _, e = p.Write(record[:len(record)-1]); e != nil {
						return untilEOF(e)
					}
					return untilSyntheticClose(d, r)
				}
				if e = writeSyntheticV2(p, wirev2.View, 6, data); e != nil {
					return untilEOF(e)
				}
				return untilSyntheticClose(d, r)
			})
			ackFirst(t, c, first)
			ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
			defer cancel()
			if fault == "cancel" {
				go func() { <-pending; cancel() }()
			}
			v, e := c.Update(ctx)
			if e == nil || v != nil || c.ControlHealth().State != "failed" || first.Rows()[0].Runs[0].Text != "x" {
				t.Fatal("failed recovery retained authority", e)
			}
			budget := first.ProjectionBudget()
			first.Release()
			c.Close()
			if budget.Used() != 0 {
				t.Fatal("recovery owner leak", budget.Used())
			}
		})
	}
}

func TestV2OldFramesCannotEraseFirstViewStartDeadline(t *testing.T) {
	c, first := openSyntheticV2Features(t, nil, resyncFeatures, func(p net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if _, e := readResyncCommand(d, r, "view_ack"); e != nil {
			return e
		}
		q, e := readResyncCommand(d, r, "view_update")
		if e != nil {
			return e
		}
		if e = writeSyntheticV2(p, wirev2.Control, 3, resyncResult("view_update_result", q.Request, 1, 2)); e != nil {
			return e
		}
		for id := uint64(4); id < 60; id++ {
			if e = writeSyntheticV2(p, wirev2.View, id, syntheticV2View(1, "x")); e != nil {
				return nil
			} // expected connection expiry
			time.Sleep(100 * time.Millisecond)
		}
		return untilSyntheticClose(d, r)
	})
	ackFirst(t, c, first)
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	defer cancel()
	v, e := c.Update(ctx)
	if v != nil {
		v.Release()
	}
	if e == nil || !strings.Contains(e.Error(), "view-start: timeout") {
		t.Fatal("old frames erased start deadline", e)
	}
}
