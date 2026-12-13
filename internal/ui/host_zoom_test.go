package ui

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func TestControlWheelZoomsHostWithoutNavigatingOrWritingTerminal(t *testing.T) {
	var delta atomic.Int32
	h, s := numberedWorkspace(t, Options{ZoomHostFont: func(_ context.Context, n int) error { delta.Add(int32(n)); return nil }})
	g := h.m.workspaceGeometry()
	selected := h.m.cursor
	h.send(tea.MouseWheelMsg{X: g.listX + 1, Y: g.listY + 1, Button: tea.MouseWheelUp, Mod: tea.ModCtrl})
	h.until(func() bool { return delta.Load() == 1 })
	if h.m.cursor != selected {
		t.Fatal("Ctrl+wheel navigated session list")
	}
	h.send(tea.MouseWheelMsg{X: g.x + 2, Y: g.y + 1, Button: tea.MouseWheelDown, Mod: tea.ModCtrl})
	h.until(func() bool { return delta.Load() == 0 && !h.m.hostZoom.busy })
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, stream := range s.streams {
		stream.mu.Lock()
		for _, write := range stream.writes {
			if len(write) < 5 || write[:5] != "size:" {
				t.Errorf("zoom wrote to original terminal: %q", write)
			}
		}
		stream.mu.Unlock()
	}
}

func TestControlWheelCoalescesOnlyOneHostWriterAndRejectsFailure(t *testing.T) {
	gate := make(chan struct{})
	started := make(chan int, 4)
	h, _ := numberedWorkspace(t, Options{ZoomHostFont: func(ctx context.Context, n int) error {
		started <- n
		select {
		case <-gate:
			return context.Canceled
		case <-ctx.Done():
			return ctx.Err()
		}
	}})
	h.send(tea.MouseWheelMsg{Button: tea.MouseWheelUp, Mod: tea.ModCtrl})
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("font writer did not start")
	}
	for i := 0; i < 100; i++ {
		h.send(tea.MouseWheelMsg{Button: tea.MouseWheelUp, Mod: tea.ModCtrl})
	}
	if h.m.hostZoom.pending > 32 {
		t.Fatal("pending font operations unbounded")
	}
	close(gate)
	h.until(func() bool { return !h.m.hostZoom.busy })
	if h.m.hostZoom.pending != 0 || !strings.Contains(h.m.status, "Font zoom failed") {
		t.Fatal("failed request retried or hidden")
	}
	select {
	case <-started:
		t.Fatal("concurrent or replayed font writer")
	default:
	}
}
