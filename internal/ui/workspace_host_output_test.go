package ui

import (
	"context"
	"io"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func TestWorkbenchClipboardReceiptWaitsForOutputAndDoesNotHoldUpdate(t *testing.T) {
	m := New(context.Background(), &workspaceFixture{})
	defer m.Close()
	sink := &clipboardOutput{wake: make(chan struct{}, 1)}
	writer := m.ObserveHostOutput(sink)
	cmd := m.submitHostClipboard("public output fence", 0, "sent")
	if cmd == nil {
		t.Fatal("no host operation")
	}
	req := m.clipboard.inflight
	if req == nil || req.ticket == nil {
		t.Fatal("host request lacks physical fence")
	}
	done := make(chan tea.Msg, 1)
	go func() { done <- req.finishMessage() }()
	select {
	case <-done:
		t.Fatal("premature effect consumption")
	case <-time.After(15 * time.Millisecond):
	}
	// Ordinary UI input is independent of the pending write.
	_, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 32})
	if _, e := io.WriteString(writer, req.ticket.Sequence()); e != nil {
		t.Fatal(e)
	}
	select {
	case msg := <-done:
		m.workspaceClipboardEvent(msg)
	case <-time.After(time.Second):
		t.Fatal("fence not retired")
	}
	if m.clipboard.inflight != nil {
		t.Fatal("host request remained in flight")
	}
}
func TestCloseReleasesPreparedButNeverExecutedHostCommand(t *testing.T) {
	m := New(context.Background(), &workspaceFixture{})
	m.ObserveHostOutput(io.Discard)
	_ = m.submitHostClipboard("public abandoned", 0, "sent")
	req := m.clipboard.inflight
	m.Close()
	if req.ticket.Wait() == nil {
		t.Fatal("unexecuted command called sent")
	}
	if req.finish() == nil {
		t.Fatal("lost output failure")
	}
}
