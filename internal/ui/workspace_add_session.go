package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func (m *Model) beginSessionCreation() tea.Cmd {
	if m.project.busy || m.quickCreate != nil {
		return nil
	}
	m.workspace.focused = false
	return m.navigateWorkspace(workspaceSessionLaunch)
}
func (m *Model) acceptListedSession(s session.Session) tea.Cmd {
	found := false
	for i, v := range m.sessions {
		if sameRun(v, s) {
			m.sessions[i] = s
			found = true
			break
		}
	}
	if !found {
		m.sessions = append(m.sessions, s)
	}
	m.workspace.initialized = true
	m.workspace.focused = false
	m.selectWorkspaceSession(s)
	m.invalidatePreview()
	if m.status == "" {
		m.status = "Session created; Enter to open from the list"
	}
	return m.connectWorkspace()
}
