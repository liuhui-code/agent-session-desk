package ui

import (
	"sync"

	tea "charm.land/bubbletea/v2"
)

// Only an interior native-copy endpoint is replaceable. Program mouse paths,
// edge scrolling, the initial anchor and every other FIFO operation are barriers.
// The writer seals a slot before taking its position: a sent move is immutable.
type copyMotionSlot struct {
	mu      sync.Mutex
	gesture *workspaceCopyPointer
	x, y    int
	sealed  bool
}

func (s *copyMotionSlot) replace(gesture *workspaceCopyPointer, x, y int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sealed || s.gesture != gesture {
		return false
	}
	s.x, s.y = x, y
	return true
}

func (s *copyMotionSlot) take() (int, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sealed = true
	return s.x, s.y
}

func (w *workspaceState) sealCopyMotion() {
	if w.copyMotion != nil {
		w.copyMotion.take()
		w.copyMotion = nil
	}
}

func (m *Model) writeCopyMotion(action workspaceInput) (tea.Cmd, bool, bool) {
	w := m.workspace
	op := w.copyPointer
	if m.pauseSynchronizingInput(action) {
		return nil, false, op != nil && (!op.direct || op.begun)
	}
	// Pinned psmux scrolls on the first/last visible row too, not just outside.
	interior := op != nil && action.kind == "pointer" && action.text == "drag" && action.x > 0 && action.x < min(op.geometry.width, op.width)-1 && action.y > 0 && action.y < min(op.geometry.height, op.height)-1
	if interior {
		if w.copyMotion != nil && w.copyMotion.replace(op, action.x, action.y) {
			return nil, true, false
		}
		action.motion = &copyMotionSlot{gesture: op, x: action.x, y: action.y}
	}
	before := w.pending
	cmd, reserved := m.queueWorkspaceInput(action)
	accepted := w.pending > before
	if accepted {
		w.copyMotion = action.motion
	}
	return cmd, accepted, reserved
}
