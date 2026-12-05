package terminal

import (
	"context"
	"errors"
	"runtime"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestConnectionRejectsUnopenedOrReleasedOwnersWithoutPanic(t *testing.T) {
	for _, first := range []*wirev2.DecodedView{new(wirev2.DecodedView), nil} {
		if _, err := NewPSMuxV2Connection(new(PSMuxV2View), first, "s", "r"); err == nil {
			t.Fatal("unopened connection accepted")
		}
	}
}
func TestNextCancelledBeforeGateDoesNotLoseInitialFrame(t *testing.T) {
	v, budget := projectionFixture(t)
	// This cancellation-only model has no socket writer. Supply an already
	// custodied baseline; actual ACK ordering uses the public peer regression.
	h := v.Header()
	core := &PSMuxV2View{done: make(chan struct{}), scope: h.Scope, epoch: h.Epoch, seq: h.Seq, acked: true, budget: budget}
	c := &PSMuxV2Connection{core: core, first: v, session: "s", run: "r", gate: make(chan struct{}, 1), wake: make(chan struct{}, 1), changed: make(chan struct{})}
	defer c.Close()
	if err := c.BindViewTarget(ViewTarget{SessionID: "s", RunID: "r", Generation: 1}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ended := make(chan error, 1)
	go func() { s, e := c.Next(ctx); s.Release(); ended <- e }()
	until := time.Now().Add(time.Second)
	for {
		c.mu.Lock()
		reading := c.reading
		c.mu.Unlock()
		if reading {
			break
		}
		if time.Now().After(until) {
			t.Fatal("reader not started")
		}
		runtime.Gosched()
	}
	cancel()
	if err := <-ended; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	c.gate <- struct{}{}
	nextCtx, end := context.WithTimeout(context.Background(), time.Second)
	defer end()
	s, err := c.Next(nextCtx)
	if err != nil {
		t.Fatal("unconsumed initial frame lost after cancellation", err)
	}
	defer s.Release()
	if s.RowAt(0).RunAt(0).Text != "界x" {
		t.Fatal("different initial frame")
	}
}
