package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func (m *Model) activateWorkspaceNow(index int) tea.Cmd {
	w := m.workspace
	if len(w.tabs) == 0 {
		return nil
	}
	index = (index + len(w.tabs)) % len(w.tabs)
	if index == w.active && w.conn != nil {
		return nil
	}
	// Take the incoming original before the outgoing screen can evict it.
	warm := w.takeWarm(index)
	screen := w.takeScreen(index)
	if !m.parkWorkspace() {
		w.rememberScreen()
		w.disconnect()
		w.replaceScreen(terminal.Screen{})
	}
	w.active = index
	w.err = nil
	m.status = ""
	m.selectWorkspaceSession(w.tabs[index].session)
	if warm != nil {
		screen.Release()
		return m.restoreWorkspace(warm)
	}
	cmd := m.connectWorkspace()
	if w.busy && screen.Width > 0 {
		w.replaceScreen(screen)
	} else {
		screen.Release()
	}
	if !w.busy {
		w.buffered = nil
		w.transition = workspaceIdle
	}
	return cmd
}

func (m *Model) activateWorkspace(index int) tea.Cmd {
	w := m.workspace
	if len(w.tabs) == 0 || w.transition != workspaceIdle {
		return nil
	}
	if w.busy {
		m.status = "Tab is connecting; wait before switching"
		return nil
	}
	index = (index + len(w.tabs)) % len(w.tabs)
	if index == w.active && w.conn != nil {
		return nil
	}
	w.transition = workspaceSwitch
	w.switchTarget = w.tabs[index].viewID
	w.switchSource = activityKey(w.tabs[index].session)
	m.selectWorkspaceSession(w.tabs[index].session)
	if w.pending > 0 {
		m.status = "Finishing input before switching tabs…"
		return nil
	}
	return m.activateWorkspaceNow(index)
}
