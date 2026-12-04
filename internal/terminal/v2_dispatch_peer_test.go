package terminal_test

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestV2AutomaticProbeUsesTwoResponseMissesWithoutScreenTimeout(t *testing.T) {
	var pings atomic.Uint32
	c, v := openSyntheticV2(t, nil, func(_ net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		for {
			q, e := readSyntheticV2(d, r)
			if e != nil {
				return untilEOF(e)
			}
			if q.Type == "ping" {
				pings.Add(1)
			}
		}
	})
	h := v.Header()
	if e := c.Acknowledge(context.Background(), h.Epoch, h.Seq); e != nil {
		t.Fatal(e)
	}
	start := time.Now()
	sawSuspect := false
	timer := time.NewTimer(24 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-timer.C:
			t.Fatal("control silence did not terminate after two real probe misses")
		case <-c.HealthChanges():
			s := c.ControlHealth()
			if s.State == "suspect" {
				sawSuspect = true
				if s.Failures != 1 {
					t.Fatal("first miss had wrong state")
				}
			}
			if s.State == "failed" {
				if !sawSuspect || s.Failures != 2 || pings.Load() != 2 || time.Since(start) < 19*time.Second {
					t.Fatal("miss count, ping count or response clocks incorrect")
				}
				if s.Failure == nil || !strings.Contains(s.Failure.Error(), "probe-timeout") {
					t.Fatal("probe loss confused with screen idle")
				}
				if len(v.Rows()) != 1 {
					t.Fatal("terminal failure invalidated old read-only owner")
				}
				t.Logf("two correlated pings, first suspect then failed after %s; immutable baseline retained", time.Since(start))
				return
			}
		}
	}
}

func TestV2ControlPassesIncompleteViewWithoutResettingDecoder(t *testing.T) {
	exerciseV2PartialView(t, false)
}
func TestV2EarlyResultDoesNotRearmCompletedControlDeadline(t *testing.T) {
	exerciseV2PartialView(t, true)
}

type delayedCheckpointReturn struct {
	net.Conn
	release <-chan struct{}
}

func (c *delayedCheckpointReturn) Write(p []byte) (int, error) {
	n, e := c.Conn.Write(p)
	if n == len(p) && bytes.Contains(p, []byte(`"type":"checkpoint"`)) {
		<-c.release
	}
	return n, e
}
func exerciseV2PartialView(t *testing.T, delayed bool) {
	firstPart := make(chan struct{})
	finishView := make(chan struct{})
	releaseWrite := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseWrite) }) }
	defer release()
	var wrap func(net.Conn) net.Conn
	if delayed {
		wrap = func(conn net.Conn) net.Conn { return &delayedCheckpointReturn{Conn: conn, release: releaseWrite} }
	}
	c, v := openSyntheticV2(t, wrap, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		ack, e := readSyntheticV2(d, r)
		if e != nil || ack.Type != "view_ack" {
			return fmt.Errorf("synthetic ack missing")
		}
		req, e := readSyntheticV2(d, r)
		if e != nil || req.Type != "checkpoint" {
			return fmt.Errorf("synthetic checkpoint missing")
		}
		result := []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint_result","request_id":%d,"binding":"%x","view_epoch":1,"seq":2}`, req.Request, syntheticV2Scope.Binding))
		if e = writeSyntheticV2(peer, wirev2.Control, 3, result); e != nil {
			return e
		}
		payload := syntheticV2View(2, "z"+strings.Repeat("\u0301", 40000))
		parts, e := wirev2.NewFragments(wirev2.Message{Kind: wirev2.View, ID: 4, Data: payload})
		if e != nil {
			return e
		}
		part, ok := parts.Next()
		if !ok || part.Flags&wirev2.Last != 0 {
			return fmt.Errorf("synthetic view not fragmented")
		}
		if e = wirev2.WriteRecord(peer, part); e != nil {
			return e
		}
		close(firstPart)
		ping, e := readSyntheticV2(d, r)
		if e != nil || ping.Type != "ping" {
			return fmt.Errorf("synthetic probe missing")
		}
		pong := []byte(fmt.Sprintf(`{"schema":1,"type":"pong","request_id":%d,"binding":"%x","nonce":%d}`, ping.Request, syntheticV2Scope.Binding, ping.Nonce))
		if e = writeSyntheticV2(peer, wirev2.Control, 5, pong); e != nil {
			return e
		}
		<-finishView
		for {
			part, ok = parts.Next()
			if !ok {
				break
			}
			if e = wirev2.WriteRecord(peer, part); e != nil {
				return e
			}
		}
		return untilSyntheticClose(d, r)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	h := v.Header()
	if e := c.Acknowledge(ctx, h.Epoch, h.Seq); e != nil {
		t.Fatal(e)
	}
	completed := make(chan error, 1)
	go func() {
		next, e := c.Checkpoint(ctx)
		if next != nil {
			if next.Header().Seq != 2 {
				e = fmt.Errorf("synthetic view seq changed")
			}
			next.Release()
		}
		completed <- e
	}()
	select {
	case <-firstPart:
	case <-ctx.Done():
		close(finishView)
		t.Fatal("first fragment missing")
	}
	release()
	e := c.Probe(ctx, 700)
	if delayed {
		timer := time.NewTimer(6 * time.Second)
		<-timer.C
		timer.Stop()
	}
	close(finishView)
	if checkpointErr := <-completed; checkpointErr != nil {
		t.Fatal(checkpointErr)
	}
	if e != nil {
		t.Fatal("control was blocked or displaced by partial view", e)
	}
	t.Log("control completed between physical fragments; original decoder resumed same view")
}

func untilEOF(e error) error {
	if errors.Is(e, io.EOF) {
		return nil
	}
	return e
}
