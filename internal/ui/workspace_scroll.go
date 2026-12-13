// Portions adapted from Agent Deck, Copyright (c) 2025 Ashesh Goplani.
// SPDX-License-Identifier: MIT
// Source: internal/ui/home.go, mouse wheel routing, at
// 80494e527393b7ead00da30018e6ee7e60e9d7a0. Modified: v2 messages and
// native psmux scrollback, shared product list/terminal geometry, FIFO writes.
// See third_party/agent-deck/LICENSE and THIRD_PARTY_NOTICES.md.
package ui

import tea "charm.land/bubbletea/v2"

func (m *Model) workspaceWheel(msg tea.MouseWheelMsg) tea.Cmd {
	return tea.Batch(m.finishProgramPointer(), m.finishCopyPointer(), m.finishWorkspaceSplit(), m.workspaceWheelNow(msg))
}

func (m *Model) workspaceWheelNow(msg tea.MouseWheelMsg) tea.Cmd {
	w := m.workspace
	w.selectionShortcut = workspaceSelectionShortcut{}
	w.copyPointer = nil
	if w.transition != workspaceIdle {
		return nil
	}
	w.split.dragging = false
	w.split.hovered = false
	w.listClick = workspaceListClick{}
	delta := 1
	switch msg.Button {
	case tea.MouseWheelUp:
		delta = -1
	case tea.MouseWheelDown:
	default:
		return nil
	}
	g := m.workspaceGeometry()
	listTop := g.listY
	listHeight := g.listHeight
	if msg.X >= g.listX && msg.X < g.listX+g.listWidth && msg.Y >= listTop && msg.Y < listTop+listHeight {
		w.focused = false
		m.status = ""
		return tea.Batch(m.move(delta), m.workspaceSize())
	}
	width, height := min(g.width, w.screen.Width), min(g.height, w.screen.Height)
	if w.conn == nil || w.busy || w.err != nil || msg.X < g.x || msg.X >= g.x+width || msg.Y < g.y || msg.Y >= g.y+height {
		return nil
	}
	modifiers, valid := programMouseModifiers(msg.Mod)
	if !valid {
		m.status = "Wheel modifiers unsupported; not sent"
		return nil
	}
	return m.workspaceWrite(workspaceInput{kind: "scroll", modifiers: modifiers, x: msg.X - g.x, y: msg.Y - g.y, up: delta < 0})
}
