// Layout portions adapted from Agent Deck, Copyright (c) 2025 Ashesh Goplani.
// SPDX-License-Identifier: MIT
// Sources: internal/ui/home_view_frame.go and split_config.go at
// 80494e527393b7ead00da30018e6ee7e60e9d7a0. Modified: product Tabs, one native
// psmux screen, v2 size/cursor handling and token-only geometry.
// See third_party/agent-deck/LICENSE and THIRD_PARTY_NOTICES.md.
package ui

import (
	"strings"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m *Model) renderWorkspace() string {
	if m.width <= 0 || m.height <= 0 {
		return ""
	}
	w, g := m.workspace, m.workspaceGeometry()
	cached := m.workspaceCachedLabel(g)
	var content string
	switch {
	case len(w.tabs) == 0 && m.listErr != nil:
		if g.noticeY < 0 {
			content = m.styles.error.Render(m.discoveryNotice())
		} else {
			content = m.styles.dim.Render("Waiting to load the session list…")
		}
	case len(w.tabs) == 0 && m.listBusy && !m.diagnostic.discoveryObserved:
		content = m.styles.dim.Render("Checking for existing sessions…")
	case len(w.tabs) == 0:
		content = m.styles.dim.Render("No open views · Create a terminal or reopen one from the sidebar")
	case w.busy && cached == "":
		content = m.styles.dim.Render("Connecting to the original terminal…")
	case w.err != nil:
		if w.screen.Width > 0 && w.screen.Height > 0 && g.noticeY >= 0 {
			content = w.screen.RenderWithCopyStyles(g.width, g.height, m.styles.copy)
		} else {
			content = m.styles.error.Render("Terminal not interactive: " + label(terminal.FailureSummary(w.err)))
		}
	case w.conn == nil && !w.busy && w.screen.Width == 0 && (!w.tabs[w.active].live || w.tabs[w.active].session.TerminalState == session.TerminalUnknown):
		content = m.styles.dim.Render("Waiting to verify the original terminal…")
	default:
		content = w.screen.RenderWithCopyStyles(g.width, g.height, m.styles.copy)
	}
	content = fitFrame(content, g.width, g.height)
	content = m.renderDocumentUnderline(content)
	right := m.renderWorkspaceTerminal(g, content)
	body := right
	if g.left > 0 {
		left := m.renderWorkspaceSidebarPane(g)
		body = lipgloss.JoinHorizontal(lipgloss.Top, left, m.renderWorkspaceDivider(g.bodyHeight), right)
	}
	if g.above > 0 {
		body = m.renderWorkspaceSidebarPane(g)
		if g.height > 0 {
			body += strings.Repeat("\n", m.tokens.layout.stackedGap+1) + right
		}
	}
	frame := m.padWorkspaceBody(body, g)
	if cached != "" {
		// The margin above the pane is already outside the native viewport.
		lines := strings.Split(frame, "\n")
		line := strings.Repeat(" ", g.x) + m.styles.workspaceMuted.Render(cached)
		lines[g.y-1] = ensureExactWidth(line, m.width)
		frame = strings.Join(lines, "\n")
	}
	frame = m.renderWorkspaceNotice(frame, g)
	return m.renderWorkspaceCopyPrompt(frame, g)
}

func (m *Model) renderWorkspaceDivider(height int) string {
	w := m.workspace
	grabbing := w.split.hovered || w.split.dragging
	style := m.styles.workspaceDivider
	if grabbing || w.terminalInputFocused() {
		style = m.styles.workspaceDividerAccent
	}
	glyph := m.tokens.workspaceDivider(grabbing)
	line := style.Render(glyph)
	return strings.TrimSuffix(strings.Repeat(line+"\n", height), "\n")
}

func (m *Model) workspaceCursor() *tea.Cursor {
	w := m.workspace
	if terminal.SynchronizationPending(w.conn) {
		return nil
	}
	if _, cursor := m.workspaceCopyPrompt(); cursor != nil {
		return cursor
	}
	if !w.focused || w.conn == nil || w.err != nil {
		return nil
	}
	g := m.workspaceGeometry()
	native := w.viewportCursor()
	if !native.Visible {
		return nil
	}
	if native.X < 0 || native.X >= g.width || native.Y < 0 || native.Y >= g.height {
		return nil
	}
	cursor := tea.NewCursor(g.x+native.X, g.y+native.Y)
	switch native.Shape {
	case 3, 4:
		cursor.Shape = tea.CursorUnderline
	case 5, 6:
		cursor.Shape = tea.CursorBar
	}
	cursor.Blink = native.Shape == 0 || native.Shape%2 == 1
	if w.screen.CopyMode {
		cursor.Shape, cursor.Blink = m.tokens.copy.cursorShape, m.tokens.copy.cursorBlink
	}
	return cursor
}
