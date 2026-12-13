package ui

import "sync"

// Consecutive sizes may replace only a queued, not-yet-dispatched resize.
// Every other FIFO action seals the slot; an in-flight resize is immutable.
type workspaceResizeSlot struct {
	mu            sync.Mutex
	width, height int
	sealed        bool
}

func (s *workspaceResizeSlot) replace(width, height int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sealed {
		return false
	}
	s.width, s.height = width, height
	return true
}

func (s *workspaceResizeSlot) take() (int, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sealed = true
	return s.width, s.height
}

func (w *workspaceState) sealWorkspaceResize() {
	if w.resize != nil {
		w.resize.take()
		w.resize = nil
	}
}
