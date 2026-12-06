package terminal_test

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestV2GapResyncKeepsBindingAndLastCompleteOwner(t *testing.T) {
	seen, resume := make(chan struct{}), make(chan struct{})
	features := wirev2.BaseFeatures | wirev2.InputReceipt | wirev2.CopyState | wirev2.LineDelta | wirev2.ViewResync
	c, first := openSyntheticV2Features(t, nil, features, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if _, err := readSyntheticV2(d, r); err != nil {
			return err
		}
		q, err := readSyntheticV2(d, r)
		if err != nil {
			return err
		}
		result := func(kind string, id, epoch, seq uint64) []byte {
			return []byte(fmt.Sprintf(`{"schema":1,"type":"%s","request_id":%d,"view_epoch":%d,"seq":%d,"binding":"%x"}`, kind, id, epoch, seq, syntheticV2Scope.Binding))
		}
		if err = writeSyntheticV2(peer, wirev2.Control, 3, result("view_update_result", q.Request, 1, 3)); err != nil {
			return err
		}
		if err = writeSyntheticV2(peer, wirev2.View, 4, syntheticLineView(3, 2, "z")); err != nil {
			return err
		}
		q, err = readSyntheticV2(d, r)
		if err != nil || q.Type != "view_resync" {
			return fmt.Errorf("missing explicit resync")
		}
		if err = writeSyntheticV2(peer, wirev2.Control, 5, result("view_resync_result", q.Request, 2, 4)); err != nil {
			return err
		}
		close(seen)
		<-resume
		full := bytes.Replace(syntheticV2View(4, "r"), []byte(`"view_epoch":1`), []byte(`"view_epoch":2`), 1)
		if err = writeSyntheticV2(peer, wirev2.View, 6, full); err != nil {
			return err
		}
		return untilSyntheticClose(d, r)
	})
	h := first.Header()
	if err := c.Acknowledge(context.Background(), h.Epoch, h.Seq); err != nil {
		t.Fatal(err)
	}
	type answer struct {
		v *wirev2.DecodedView
		e error
	}
	done := make(chan answer, 1)
	go func() { v, e := c.Update(context.Background()); done <- answer{v, e} }()
	select {
	case <-seen:
	case <-time.After(3 * time.Second):
		t.Fatal("no recovery")
	}
	if c.ControlHealth().State != "resyncing" || first.Rows()[0].Runs[0].Text != "x" {
		t.Fatal("sync lost last frame or control response cleared syncing")
	}
	if _, err := c.SubmitText(context.Background(), "never write"); err == nil {
		t.Fatal("old frame authorized input during resync")
	}
	close(resume)
	select {
	case a := <-done:
		if a.e != nil || a.v == nil {
			t.Fatal(a.e)
		}
		defer a.v.Release()
		if a.v.Header().Scope != h.Scope || a.v.Header().Epoch != 2 || a.v.Header().Seq != 4 || a.v.Rows()[0].Runs[0].Text != "r" {
			t.Fatal("recovery changed identity or returned partial image")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("recovery did not complete")
	}
}
