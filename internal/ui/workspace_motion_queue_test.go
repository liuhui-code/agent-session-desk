package ui

import (
	"strings"
	"sync"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestCopyMotionBacklogKeepsEndpointsAndInputBarriers(t *testing.T) {
	h, s := newCopyPointerHarness(t)
	h.until(func() bool { return h.m.workspace.pending == 0 })
	s.mu.Lock()
	first := s.streams["first"]
	s.mu.Unlock()
	gate := make(chan struct{})
	var once sync.Once
	release := func() { once.Do(func() { close(gate) }) }
	t.Cleanup(release)
	first.mu.Lock()
	first.gate = gate
	first.mu.Unlock()
	g := h.m.workspaceGeometry()
	for gesture := 0; gesture < 2; gesture++ {
		y := g.y + 2 + gesture
		h.send(tea.MouseClickMsg{X: g.x + 3, Y: y, Button: tea.MouseLeft})
		for i := 0; i < 200; i++ {
			h.send(tea.MouseMotionMsg{X: g.x + 4 + i%8, Y: y, Button: tea.MouseLeft})
		}
		h.send(tea.MouseReleaseMsg{X: g.x + 12, Y: y, Button: tea.MouseLeft})
		if gesture == 0 {
			h.send(tea.KeyPressMsg{Code: 'z', Text: "z"})
		}
	}
	if h.m.workspace.pending > 7 || h.m.workspace.copyPointer != nil {
		t.Fatalf("replaceable copy positions exhausted the queue: pending=%d status=%q", h.m.workspace.pending, h.m.status)
	}
	release()
	h.until(func() bool { return h.m.workspace.pending == 0 })
	first.mu.Lock()
	got := strings.Join(first.writes, ";")
	first.mu.Unlock()
	want := "pointer:down,3,2;pointer:drag,11,2;pointer:up,12,2;text:z;pointer:down,3,3;pointer:drag,11,3;pointer:up,12,3"
	if got != want {
		t.Fatalf("copy endpoints crossed a release/key/new-gesture barrier:\ngot  %s\nwant %s", got, want)
	}
}

func TestCopyEdgePressureKeepsOneFinalRelease(t *testing.T) {
	h, s := newCopyPointerHarness(t)
	h.until(func() bool { return h.m.workspace.pending == 0 })
	s.mu.Lock()
	first := s.streams["first"]
	s.mu.Unlock()
	gate := make(chan struct{})
	var once sync.Once
	release := func() { once.Do(func() { close(gate) }) }
	t.Cleanup(release)
	first.mu.Lock()
	first.gate = gate
	first.mu.Unlock()
	g := h.m.workspaceGeometry()
	h.send(tea.MouseClickMsg{X: g.x + 3, Y: g.y + 2, Button: tea.MouseLeft})
	h.until(func() bool { return len(h.m.workspace.inputs) == 0 })
	for i := 0; i < 200; i++ {
		h.send(tea.MouseMotionMsg{X: g.x + 3, Y: g.y - 1, Button: tea.MouseLeft})
	}
	if len(h.m.workspace.inputs) != workspaceInputCapacity-1 || h.m.workspace.copyPointer == nil {
		t.Fatalf("edge pressure lost the release reservation: queued=%d", len(h.m.workspace.inputs))
	}
	h.send(tea.MouseReleaseMsg{X: g.x + 9, Y: g.y + 2, Button: tea.MouseLeft})
	h.send(tea.MouseReleaseMsg{X: g.x + 9, Y: g.y + 2, Button: tea.MouseLeft})
	release()
	h.until(func() bool { return h.m.workspace.pending == 0 })
	got := pointerWrites(s, "first")
	if strings.Count(got, "pointer:drag") != workspaceInputCapacity-1 || !strings.HasSuffix(got, "pointer:up,9,2") || strings.Count(got, "pointer:up") != 1 {
		t.Fatalf("edge events silently merged or final release lost: %s", got)
	}
}

func TestCopyFirstAndLastVisibleRowAreScrollBarriers(t *testing.T) {
	h, s := newCopyPointerHarness(t)
	h.until(func() bool { return h.m.workspace.pending == 0 })
	s.mu.Lock()
	first := s.streams["first"]
	s.mu.Unlock()
	gate := make(chan struct{})
	var once sync.Once
	release := func() { once.Do(func() { close(gate) }) }
	t.Cleanup(release)
	first.mu.Lock()
	first.gate = gate
	first.mu.Unlock()
	g := h.m.workspaceGeometry()
	h.send(tea.MouseClickMsg{X: g.x + 3, Y: g.y + 2, Button: tea.MouseLeft})
	for _, row := range []int{0, 0, g.height - 1, g.height - 1} {
		h.send(tea.MouseMotionMsg{X: g.x + 4, Y: g.y + row, Button: tea.MouseLeft})
	}
	h.send(tea.MouseReleaseMsg{X: g.x + 4, Y: g.y + 2, Button: tea.MouseLeft})
	release()
	h.until(func() bool { return h.m.workspace.pending == 0 })
	if got := pointerWrites(s, "first"); strings.Count(got, "pointer:drag") != 4 {
		t.Fatalf("visible first/last row autoscroll events were merged: %s", got)
	}
}
