package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"strings"
)

// The list owns this control in its existing top inset; no Tab bar or host
// window action is involved. Render and hit testing use the same rectangle.
func (m *Model) workspaceAddButton() (x, y, width int) {
	if m.workspace == nil || m.workspace.sidebarHidden {
		return 0, 0, 0
	}
	if _, ok := m.service.(launchService); !ok {
		return 0, 0, 0
	}
	g := m.workspaceGeometry()
	width = lipgloss.Width(m.tokens.workspace.addSession)
	if g.listWidth < width || g.listHeight < 1 || g.listY < 1 {
		return 0, 0, 0
	}
	return g.listX, g.listY - 1, width
}
func (m *Model) renderWorkspaceAddButton(frame string) string {
	x, y, width := m.workspaceAddButton()
	if width == 0 {
		return frame
	}
	lines := strings.Split(frame, "\n")
	// This row is already reserved above the list/terminal; overlays following
	// this one keep their own non-overlapping header/footer rectangles.
	lines[y] = strings.Repeat(" ", x) + m.styles.searchHint.Render(m.tokens.workspace.addSession) + strings.Repeat(" ", max(0, m.width-x-width))
	return strings.Join(lines, "\n")
}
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
