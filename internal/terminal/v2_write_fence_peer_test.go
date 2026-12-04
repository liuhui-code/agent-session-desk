package terminal_test

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

type delayedProbeReturn struct {
	net.Conn
	release <-chan struct{}
}

func (c *delayedProbeReturn) Write(p []byte) (int, error) {
	n, e := c.Conn.Write(p)
	if n == len(p) && bytes.Contains(p, []byte(`"type":"ping"`)) {
		<-c.release
	}
	return n, e
}
func TestV2ReplyDoesNotFinishAPIBeforeOriginalWriteReturns(t *testing.T) {
	exerciseV2WriteFence(t, false)
}
func TestV2SuccessfulReplyCannotHideStalledOriginalWrite(t *testing.T) { exerciseV2WriteFence(t, true) }
func exerciseV2WriteFence(t *testing.T, stalled bool) {
	releaseWrite := make(chan struct{})
	var once sync.Once
	release := func() { once.Do(func() { close(releaseWrite) }) }
	defer release()
	replied := make(chan struct{})
	c, _ := openSyntheticV2(t, func(conn net.Conn) net.Conn { return &delayedProbeReturn{Conn: conn, release: releaseWrite} }, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		for i := 0; i < 2; i++ {
			ping, e := readSyntheticV2(d, r)
			if e != nil {
				return untilEOF(e)
			}
			if ping.Type != "ping" {
				return fmt.Errorf("synthetic ping missing")
			}
			data := []byte(fmt.Sprintf(`{"schema":1,"type":"pong","request_id":%d,"binding":"%x","nonce":%d}`, ping.Request, syntheticV2Scope.Binding, ping.Nonce))
			if e = writeSyntheticV2(peer, wirev2.Control, uint64(i+3), data); e != nil {
				return e
			}
			if i == 0 {
				close(replied)
			}
		}
		return untilSyntheticClose(d, r)
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() { result <- c.Probe(ctx, 11) }()
	select {
	case <-replied:
	case <-time.After(time.Second):
		t.Fatal("peer did not send early correlated reply")
	}
	if stalled {
		select {
		case e := <-result:
			if e == nil || !strings.Contains(e.Error(), "finalize-timeout") {
				t.Fatal("write stall confused with pong loss or success", e)
			}
		case <-time.After(6 * time.Second):
			t.Fatal("matched reply hid an unfinished original write from supervision")
		}
		release()
		return
	}
	timer := time.NewTimer(100 * time.Millisecond)
	select {
	case <-result:
		timer.Stop()
		t.Fatal("response published API completion while original Write still owned work")
	case <-timer.C:
	}
	release()
	if e := <-result; e != nil {
		t.Fatal(e)
	}
	cancel() // An already returned operation must no longer own a cancel callback.
	next, stop := context.WithTimeout(context.Background(), time.Second)
	defer stop()
	if e := c.Probe(next, 12); e != nil {
		t.Fatal("cancel after successful return killed the binding", e)
	}
}

func TestV2CompletedViewCannotHideOriginalCheckpointWrite(t *testing.T) {
	releaseWrite := make(chan struct{})
	var once sync.Once
	release := func() { once.Do(func() { close(releaseWrite) }) }
	defer release()
	replied := make(chan struct{})
	c, v := openSyntheticV2(t, func(conn net.Conn) net.Conn { return &delayedCheckpointReturn{Conn: conn, release: releaseWrite} }, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		ack, e := readSyntheticV2(d, r)
		if e != nil || ack.Type != "view_ack" {
			return fmt.Errorf("synthetic ack missing")
		}
		req, e := readSyntheticV2(d, r)
		if e != nil || req.Type != "checkpoint" {
			return fmt.Errorf("synthetic checkpoint missing")
		}
		data := []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint_result","request_id":%d,"binding":"%x","view_epoch":1,"seq":2}`, req.Request, syntheticV2Scope.Binding))
		if e = writeSyntheticV2(peer, wirev2.Control, 3, data); e != nil {
			return e
		}
		if e = writeSyntheticV2(peer, wirev2.View, 4, syntheticV2View(2, "z")); e != nil {
			return e
		}
		close(replied)
		return untilSyntheticClose(d, r)
	})
	h := v.Header()
	if e := c.Acknowledge(context.Background(), h.Epoch, h.Seq); e != nil {
		t.Fatal(e)
	}
	result := make(chan error, 1)
	go func() {
		next, e := c.Checkpoint(context.Background())
		if next != nil {
			next.Release()
		}
		result <- e
	}()
	select {
	case <-replied:
	case <-time.After(time.Second):
		t.Fatal("peer did not finish early view")
	}
	select {
	case e := <-result:
		if e == nil || !strings.Contains(e.Error(), "finalize-timeout") {
			t.Fatal("view replaced write clock", e)
		}
	case <-time.After(6 * time.Second):
		t.Fatal("completed view hid an unfinished original checkpoint write")
	}
	release()
}
