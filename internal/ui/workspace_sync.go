package ui

import "github.com/liuhui-code/agent-session-desk/internal/terminal"

// Only new admission is paused. Previously accepted FIFO work and original
// release/cancel owners keep their ordered completion/uncertainty contract.
func (m *Model) pauseSynchronizingInput(action workspaceInput) bool {
	w := m.workspace
	if !w.busy && w.transition == workspaceIdle && terminal.SynchronizationPending(w.conn) && !workspaceReleaseInput(action) {
		m.status = "Synchronizing terminal; input not sent"
		return true
	}
	return false
}
