// Portions adapted from Agent Deck, Copyright (c) 2025 Ashesh Goplani.
// SPDX-License-Identifier: MIT
// Source: internal/ui/embedded_sidebar.go at
// 80494e527393b7ead00da30018e6ee7e60e9d7a0.
// Modified: flat Session/Run cards, default compact density, terminal-only
// observations and display command; no inferred agent status or branding.
// See third_party/agent-deck/LICENSE and THIRD_PARTY_NOTICES.md.
package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func (m *Model) renderWorkspaceSidebar(width, height int) string {
	var lines []string
	rowLines := m.workspaceSidebarRows(width, height)
	window := m.sidebarNavigationWindow(width, height)
	if window.leading > 0 {
		lines = append(lines, m.styles.workspaceSideHint.Render(fmt.Sprintf("%s%s %d above", m.tokens.itemGap(), m.tokens.marks.above, window.start)))
	}
	for _, hit := range window.rows {
		if hit.index < 0 {
			lines = append(lines, strings.Split(ensureExactHeight(m.renderSidebarGroupAt(hit.groupID, hit.level, width), hit.height), "\n")...)
			continue
		}
		card := m.workspaceSidebarCard(hit.index, width, m.workspaceCardRows(hit.index, rowLines), hit.level)
		for range m.tokens.sidebar.cardGap {
			card = append(card, m.styles.workspaceSidebar.Render(strings.Repeat(" ", width)))
		}
		lines = append(lines, card[:hit.height]...)
	}
	if remaining := window.remaining; remaining > 0 && height > len(lines) {
		lines = append(lines, m.styles.workspaceSideHint.Render(fmt.Sprintf("%s%s %d below", m.tokens.itemGap(), m.tokens.marks.below, remaining)))
	}
	return strings.Join(lines[:min(height, len(lines))], "\n")
}

func (m *Model) workspaceSidebarRows(width, height int) int {
	if width < m.tokens.sidebar.cardMinWidth {
		return 1
	}
	rows := m.tokens.sidebar.cardRows
	switch m.sidebarDensity {
	case "full":
		rows = m.tokens.sidebar.fullRows
	case "minimal":
		rows = 1
	case "auto":
		rows = 1
		groupRows, sessions := 0, len(m.sessions)
		if m.groupedSidebar() {
			sessions = 0
			for _, item := range m.sidebarItems() {
				if item.index < 0 {
					groupRows++
				} else {
					sessions++
				}
			}
		}
		for candidate := m.tokens.sidebar.fullRows; candidate > 1; candidate-- {
			if sessions*(candidate+m.tokens.sidebar.cardGap)+groupRows*m.tokens.sidebar.groupRows <= height {
				rows = candidate
				break
			}
		}
	}
	return max(1, min(height, rows))
}

func (m *Model) workspaceCardRows(index, densityRows int) int {
	if m.sidebarDensity == "compact" && workspaceProgram(m.sessions[index]) == "" {
		return 1
	}
	return densityRows
}

func (m *Model) workspaceSidebarCard(index, width, rowLines, level int) []string {
	s := m.sessions[index]
	prefix := strings.Repeat(" ", m.tokens.layout.rowPrefixWidth)
	selected := index == m.cursor
	if selected {
		prefix = m.tokens.sidebar.selected
	}
	w := m.workspace
	active := w.active >= 0 && w.active < len(w.tabs) && sameRun(w.tabs[w.active].session, s)
	markActive := active && !w.focused
	if markActive {
		prefix = m.tokens.sidebar.active
	}
	t := m.tokens.sidebar
	gutterWidth := t.groupGutter
	if level > 0 {
		indent := t.childIndent + (level-1)*t.indentWidth
		gutterWidth += min(indent, max(0, width-gutterWidth-t.indentContentMin))
	}
	// Indentation is part of the card surface, as in the pinned renderer.
	// Adding it after Render leaves holes in selected/active nested rows.
	gutter := strings.Repeat(" ", gutterWidth)
	prefix = gutter + prefix
	marker, status := "", ""
	if m.sessionNeedsAttention(s) {
		marker = m.tokens.sidebar.attentionSuffix
		if lipgloss.Width(prefix+marker) >= width {
			marker = m.tokens.sidebar.compactAttentionSuffix
		}
		prefix = cellTruncate(prefix, max(0, width-lipgloss.Width(marker)), "")
	} else if s.TerminalState == session.TerminalUnknown || s.TerminalState == session.TerminalExited {
		status = m.tokens.sidebar.separator + terminalLabel(s.TerminalState)
	} else {
		status = m.activityMark(s)
	}
	title := m.sessionTitle(s, m.sessions, width-lipgloss.Width(prefix+marker+status))
	fit := func(text string) string {
		text = cellTruncate(text, width, "")
		return text + strings.Repeat(" ", max(0, width-lipgloss.Width(text)))
	}
	titleStyle, metadataStyle := m.styles.workspaceSidebar, m.styles.workspaceSideHint
	if selected {
		titleStyle, metadataStyle = m.styles.sidebarSelected, m.styles.sidebarMetadataSelected
	}
	if active {
		titleStyle, metadataStyle = m.styles.sidebarActive, m.styles.sidebarMetadataActive
	}
	if selected && !w.focused {
		titleStyle, metadataStyle = m.styles.sidebarNavigationSelected, m.styles.sidebarNavigationMetadata
	}
	line := titleStyle.Render(prefix + title)
	if markActive {
		line = m.styles.workspaceFocus.Inherit(titleStyle).Render(prefix) + titleStyle.Render(title)
	}
	if marker != "" {
		line += m.styles.workspaceAlert.Inherit(titleStyle).Render(marker)
	}
	if status != "" {
		style := m.styles.activityIdle
		if !active && status == m.tokens.activityIdle {
			style = m.styles.sidebarIdleStatus
		}
		line += style.Inherit(titleStyle).Render(status)
	}
	line += titleStyle.Render(strings.Repeat(" ", max(0, width-lipgloss.Width(line))))
	lines := []string{line}
	if rowLines > 1 {
		state := s.TerminalState
		if m.listErr != nil {
			state = session.TerminalUnknown
		}
		metadata := terminalLabel(state)
		if label := m.programLabel(s); state == session.TerminalAvailable && label != "" {
			metadata = label
		}
		if command := session.ProgramLabel(s.CurrentProgram); state == session.TerminalAvailable && command != "" {
			metadata += m.tokens.sidebar.separator + command
		}
		if m.sidebarDensity == "compact" && rowLines == m.tokens.sidebar.cardRows {
			if command := workspaceProgram(s); command != "" {
				metadata = command
			} else if state == session.TerminalAvailable {
				metadata = ""
			}
		}
		count := rowLines - 1
		metadataPrefix := m.tokens.sidebar.metadata
		if m.sidebarDensity == "compact" {
			metadataPrefix = m.tokens.sidebar.metadataCompact
		}
		metadataWidth := max(1, width-lipgloss.Width(gutter+metadataPrefix))
		wrapped := strings.Split(ansi.Wrap(metadata, metadataWidth, ""), "\n")
		if len(wrapped) > count {
			wrapped[count-1] = cellTruncate(strings.Join(wrapped[count-1:], " "), metadataWidth, m.tokens.marks.ellipsis)
			wrapped = wrapped[:count]
		}
		for i := 0; i < count; i++ {
			prefix, text := m.tokens.sidebar.metadataMiddle, ""
			if i == count-1 {
				prefix = metadataPrefix
			}
			prefix = gutter + prefix
			if i < len(wrapped) {
				text = wrapped[i]
			}
			if markActive && m.sidebarDensity == "compact" && rowLines == m.tokens.sidebar.cardRows {
				prefix = gutter + m.tokens.sidebar.metadataActive
				lines = append(lines, m.styles.workspaceFocus.Inherit(metadataStyle).Render(prefix)+metadataStyle.Render(strings.TrimPrefix(fit(prefix+text), prefix)))
				continue
			}
			lines = append(lines, metadataStyle.Render(fit(prefix+text)))
		}
	}
	return lines
}
