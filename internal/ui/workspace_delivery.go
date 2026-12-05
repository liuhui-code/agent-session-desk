package ui

import (
	tea "charm.land/bubbletea/v2"
	"sync"
)

// A single in-flight read may have returned while Tea still owns its message.
// Keep its only owning Screen here until Update takes it, or disconnect closes
// it. No command goroutine writes Model state, and no dropped message leaks.
type workspaceDelivery struct {
	mu            sync.Mutex
	frame         workspaceFrame
	ready, closed bool
}
type workspaceDeliveredFrame struct{ slot *workspaceDelivery }

func (s *workspaceDelivery) publish(frame workspaceFrame) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.ready {
		frame.screen.Release()
		return
	}
	s.frame, s.ready = frame, true
}
func (s *workspaceDelivery) take() (workspaceFrame, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || !s.ready {
		return workspaceFrame{}, false
	}
	frame := s.frame
	s.frame, s.ready, s.closed = workspaceFrame{}, false, true
	return frame, true
}
func (s *workspaceDelivery) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	s.frame.screen.Release()
	s.frame, s.ready = workspaceFrame{}, false
}

// Unwrap before all normal observers, not just workspaceEvent. A retired
// envelope has no screen and no authority to affect a later generation.
func takeWorkspaceDelivery(msg tea.Msg) tea.Msg {
	if delivered, ok := msg.(workspaceDeliveredOpen); ok {
		if opened, live := delivered.slot.take(); live {
			return opened
		}
		return nil
	}
	if delivered, ok := msg.(workspaceDeliveredFrame); ok {
		if frame, live := delivered.slot.take(); live {
			return frame
		}
		return nil
	}
	return msg
}

// Opening also owns a connection until Update accepts it. Retirement must not
// hold a slot lock while Close performs any adapter cleanup.
type workspaceOpenDelivery struct {
	mu            sync.Mutex
	opened        workspaceOpened
	ready, closed bool
}
type workspaceDeliveredOpen struct{ slot *workspaceOpenDelivery }

func (s *workspaceOpenDelivery) publish(opened workspaceOpened) {
	s.mu.Lock()
	if s.closed || s.ready {
		s.mu.Unlock()
		discardWorkspaceOpened(opened)
		return
	}
	s.opened, s.ready = opened, true
	s.mu.Unlock()
}
func (s *workspaceOpenDelivery) take() (workspaceOpened, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || !s.ready {
		return workspaceOpened{}, false
	}
	opened := s.opened
	s.opened, s.ready, s.closed = workspaceOpened{}, false, true
	return opened, true
}
func (s *workspaceOpenDelivery) close() {
	s.mu.Lock()
	opened := s.opened
	s.opened, s.ready, s.closed = workspaceOpened{}, false, true
	s.mu.Unlock()
	discardWorkspaceOpened(opened)
}
