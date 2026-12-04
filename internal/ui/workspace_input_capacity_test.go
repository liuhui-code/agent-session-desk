package ui

import (
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"testing"
)

func TestWorkspaceAcceptedBufferAndInitialResizeFitWithPausedConsumer(t *testing.T) {
	s := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.pending == 0 })
	w := h.m.workspace
	capacity := cap(w.inputs)
	w.disconnect()
	w.ctx, w.cancel = context.WithCancel(h.ctx)
	w.busy = true
	for i := 0; i < workspaceInputCapacity; i++ {
		h.m.queueWorkspaceInput(workspaceInput{kind: "text", text: "accepted"})
	}
	if len(w.buffered) != workspaceInputCapacity {
		t.Fatal("fixture did not admit original connecting buffer")
	}
	w.busy = false
	w.conn = &workspaceStream{closed: make(chan struct{}), frames: make(chan terminal.Screen, 1)}
	w.inputs = make(chan workspaceInput, capacity)
	// No consumer: a deliberate scheduler pause before the existing writer's first receive.
	h.m.queueWorkspaceInput(workspaceInput{kind: "resize", width: 80, height: 24})
	for i, a := range w.buffered {
		cmd, _ := h.m.enqueueWorkspaceInput(a)
		if cmd == nil {
			t.Fatalf("already admitted input %d lost: queue_capacity=%d pending=%d", i, capacity, w.pending)
		}
	}
}

func TestWorkspaceProgressSlotCannotBeBorrowedByOrdinaryNewInput(t *testing.T) {
	s := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.pending == 0 })
	w := h.m.workspace
	capacity := cap(w.inputs)
	w.disconnect()
	w.ctx, w.cancel = context.WithCancel(h.ctx)
	w.conn = &workspaceStream{closed: make(chan struct{}), frames: make(chan terminal.Screen, 1)}
	w.inputs = make(chan workspaceInput, capacity)
	for i := 0; i < workspaceInputCapacity; i++ {
		cmd, _ := h.m.queueWorkspaceInput(workspaceInput{kind: "text", text: "ordinary"})
		if cmd == nil {
			t.Fatal("ordinary allowance shrank", i)
		}
	}
	if cmd, _ := h.m.queueWorkspaceInput(workspaceInput{kind: "text", text: "cannot borrow progress"}); cmd != nil || len(w.inputs) != workspaceInputCapacity {
		t.Fatal("ordinary input spent reserved Open progress")
	}
}
