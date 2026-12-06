package terminal_test

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type heldResyncWrite struct {
	net.Conn
	release <-chan struct{}
}

func (c *heldResyncWrite) Write(p []byte) (int, error) {
	n, e := c.Conn.Write(p)
	if n == len(p) && bytes.Contains(p, []byte(`"type":"view_resync"`)) {
		<-c.release
	}
	return n, e
}

// Public-peer script delivers a legal delta whose locally dropped base cannot
// be used, an old logical frame during recovery, and a fresh full image.
func recoveryOwnerPeer(ready chan<- struct{}, resume <-chan struct{}) func(net.Conn, *wirev2.Decoder, *bufio.Reader) error {
	return func(p net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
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
		if e = writeSyntheticV2(p, wirev2.View, 4, syntheticLineView(2, 1, "z")); e != nil {
			return e
		}
		q, e = readResyncCommand(d, r, "view_resync")
		if e != nil {
			return e
		}
		if e = writeSyntheticV2(p, wirev2.View, 5, syntheticLineView(2, 1, "z")); e != nil {
			return e
		}
		if e = writeSyntheticV2(p, wirev2.Control, 6, resyncResult("view_resync_result", q.Request, 2, 3)); e != nil {
			return e
		}
		close(ready)
		<-resume
		if e = writeSyntheticV2(p, wirev2.View, 7, resyncEpoch(syntheticV2View(3, "r"), 2)); e != nil {
			if errors.Is(e, io.ErrClosedPipe) {
				return nil
			}
			return untilEOF(e)
		}
		return untilSyntheticClose(d, r)
	}
}
func TestV2LostBaselineAndResyncWriteRetainOwners(t *testing.T) {
	ready, resume, release := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var once sync.Once
	unlock := func() { once.Do(func() { close(release) }) }
	defer unlock()
	c, first := openSyntheticV2Features(t, func(c net.Conn) net.Conn { return &heldResyncWrite{c, release} }, resyncFeatures, recoveryOwnerPeer(ready, resume))
	ackFirst(t, c, first)
	terminal.DropV2BaselineForTest(c)
	done := make(chan error, 1)
	go func() {
		v, e := c.Update(context.Background())
		if v != nil {
			v.Release()
		}
		done <- e
	}()
	waitInputSignal(t, ready)
	close(resume)
	select {
	case e := <-done:
		t.Fatal("early resync result retired active Write", e)
	case <-time.After(100 * time.Millisecond):
	}
	if c.ControlHealth().State != "resyncing" {
		t.Fatal("unfinished write restored authority")
	}
	_, _, owners, _ := terminal.V2OwnerStatsForTest(c)
	if owners < 2 {
		t.Fatal("parent/child ownership not retained")
	}
	unlock()
	if e := <-done; e != nil {
		t.Fatal(e)
	}
	if c.ViewTransferStats().Resyncs != 1 || c.ViewTransferStats().Ignored != 1 {
		t.Fatal(c.ViewTransferStats())
	}
	budget := first.ProjectionBudget()
	first.Release()
	c.Close()
	if budget.Used() != 0 {
		t.Fatal("owner leak", budget.Used())
	}
}

func TestV2ResyncDeletionRevokesRetainedFrameAndLateCompletion(t *testing.T) {
	ready, resume := make(chan struct{}), make(chan struct{})
	core, first := openSyntheticV2Features(t, nil, resyncFeatures, recoveryOwnerPeer(ready, resume))
	c, e := terminal.NewPSMuxV2Connection(core, first, "original-session", "original-run")
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	target := terminal.ViewTarget{SessionID: "original-session", RunID: "original-run", Generation: 9, DeletionGeneration: 4}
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
	if !terminal.FrameSynchronized(c, s) {
		t.Fatal("applied complete frame unavailable")
	}
	terminal.DropV2BaselineForTest(core)
	if e = c.Refresh(context.Background()); e != nil {
		t.Fatal(e)
	}
	done := make(chan error, 1)
	go func() { v, e := c.Next(context.Background()); v.Release(); done <- e }()
	waitInputSignal(t, ready)
	if terminal.FrameSynchronized(c, s) {
		t.Fatal("old frame active during recovery")
	}
	c.RevokeViewTarget()
	close(resume)
	if e = <-done; e == nil {
		t.Fatal("deleted generation accepted recovered view")
	}
	if e = c.BindViewTarget(target); e == nil {
		t.Fatal("deleted generation rebound")
	}
	if e = c.SendText(context.Background(), "never send"); e == nil {
		t.Fatal("deleted generation accepted input")
	}
	if s.RowAt(0).RunAt(0).Text != "x" {
		t.Fatal("retained last frame damaged")
	}
}

func TestV2RecoveryRequiresNewCompleteScreenApplyOnOriginalLocalRun(t *testing.T) {
	ready, resume := make(chan struct{}), make(chan struct{})
	core, first := openSyntheticV2Features(t, nil, resyncFeatures, recoveryOwnerPeer(ready, resume))
	c, e := terminal.NewPSMuxV2Connection(core, first, "same-session", "same-run")
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	target := terminal.ViewTarget{SessionID: "same-session", RunID: "same-run", Generation: 11, DeletionGeneration: 5}
	if e = c.BindViewTarget(target); e != nil {
		t.Fatal(e)
	}
	old, e := c.Next(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer old.Release()
	if e = c.ApplyViewTarget(old, target); e != nil {
		t.Fatal(e)
	}
	terminal.DropV2BaselineForTest(core)
	c.Refresh(context.Background())
	type answer struct {
		s terminal.Screen
		e error
	}
	done := make(chan answer, 1)
	go func() { s, e := c.Next(context.Background()); done <- answer{s, e} }()
	waitInputSignal(t, ready)
	if !c.Synchronizing() || terminal.FrameSynchronized(c, old) {
		t.Fatal("recovery lacks read-only synchronization state")
	}
	close(resume)
	result := <-done
	if result.e != nil {
		t.Fatal(result.e)
	}
	defer result.s.Release()
	if c.Synchronizing() || terminal.FrameSynchronized(c, result.s) || terminal.FrameSynchronized(c, old) {
		t.Fatal("unapplied screen gained authority")
	}
	if e = c.ApplyViewTarget(old, target); e == nil {
		t.Fatal("old screen applied after recovery")
	}
	if e = c.ApplyViewTarget(result.s, target); e != nil || !terminal.FrameSynchronized(c, result.s) {
		t.Fatal("original target not restored", e)
	}
	frame, _ := result.s.FrameIdentity()
	previous, _ := old.FrameIdentity()
	if frame.Binding != previous.Binding || frame.Epoch <= previous.Epoch || old.RowAt(0).RunAt(0).Text != "x" {
		t.Fatal("new local Run/binding or mutated last frame")
	}
}
