package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

// Unknown absent views do not steal shortcut positions. Explicitly stopped
// read-only views keep their contract; discovery never closes a live client.
func (m *Model) workspaceShortcutTarget(index int) bool {
	w := m.workspace
	t := w.tabs[index]
	if index == w.active && w.conn != nil && w.err == nil {
		return true
	}
	if t.session.TerminalState == session.TerminalExited {
		return true // Explicit Stop retains its existing read-only navigation contract.
	}
	return t.live && t.session.TerminalState == session.TerminalAvailable && t.session.PaneExit == nil
}
func (m *Model) workspaceNumberShortcut(position int) tea.Cmd {
	for i := range m.workspace.tabs {
		if !m.workspaceShortcutTarget(i) {
			continue
		}
		if position == 0 {
			return m.activateWorkspace(i)
		}
		position--
	}
	m.status = "No interactive tab at this position"
	return nil
}
func (m *Model) workspaceCycleShortcut(direction int) tea.Cmd {
	w := m.workspace
	for step := 1; step <= len(w.tabs); step++ {
		i := (w.active + direction*step + len(w.tabs)) % len(w.tabs)
		if m.workspaceShortcutTarget(i) {
			return m.activateWorkspace(i)
		}
	}
	m.status = "No interactive tab available"
	return nil
}
