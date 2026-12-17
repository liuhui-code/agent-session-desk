// Footer roles and fitting adapted from Agent Deck, Copyright (c) 2025
// Ashesh Goplani. SPDX-License-Identifier: MIT
// Source: home_view_frame.go and insert_mode.go at
// 80494e527393b7ead00da30018e6ee7e60e9d7a0. Modified: actual supported product
// actions, Tab/F6 ownership, stable v2 tokens and cell-bounded localized hints.
package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/liuhui-code/agent-session-desk/internal/config"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

type footerHint struct{ key, label string }

func (m *Model) managementFooterHints() (primary, secondary []footerHint) {
	if len(m.workspace.bindings.Overrides) > 0 {
		return []footerHint{{m.keyLabel("management", "help"), "Help"}, {m.keyLabel("workspace", "toggle_focus"), "Focus"}}, nil
	}
	group := m.sidebarGroupSelected()
	if selected, ok := m.selected(); !group && ok && selected.TerminalState == session.TerminalAvailable {
		primary = append(primary, footerHint{"Enter", "Open"})
	}
	primary = append(primary, footerHint{"n", "New"})
	if m.profiles.path != "" {
		primary = append(primary, footerHint{"P", "Profiles"})
	}
	if _, ok := m.service.(sessionDeletionService); ok && !group {
		primary = append(primary, footerHint{m.keyLabel("management", "delete"), "Delete session"})
	}
	name := "Rename"
	if m.workspace.err != nil {
		name = "Retry"
	}
	if group {
		if _, ok := m.service.(groupService); ok {
			primary = append(primary, footerHint{"g", "Groups"})
		}
		key := "F2"
		if m.workspace.err != nil {
			key = "r"
		}
		secondary = append(secondary, footerHint{key, name})
		if m.selectedGroup().ID != session.DefaultGroupID {
			secondary = append(secondary, footerHint{"d", "Delete group"})
		}
	} else if _, ok := m.selected(); ok {
		key := "F2"
		if m.workspace.err != nil {
			key = "r"
		}
		secondary = append(secondary, footerHint{key, name})
		if _, ok := m.service.(sessionStopService); ok {
			secondary = append(secondary, footerHint{m.keyLabel("management", "stop"), "Stop"})
		}
		if _, ok := m.service.(visiblePaneService); ok {
			secondary = append(secondary, footerHint{"V", "Copy screen"})
		}
		if _, ok := m.service.(groupService); ok {
			secondary = append(secondary, footerHint{"M", "Move"})
		}
	}
	return
}

func (m *Model) renderManagementFooter() string {
	t := m.tokens.footer
	space := strings.Repeat(" ", t.labelGap)
	if m.width < m.tokens.layout.singleBelow {
		choices := []string{"Navigation" + strings.Repeat(" ", t.blockGap) + strings.Join([]string{"F6", "?", "q"}, t.inlineSeparator), "F6 ? q", "? q", "?"}
		for _, text := range choices {
			if lipgloss.Width(text) <= m.width {
				return strings.Repeat(" ", max(0, (m.width-lipgloss.Width(text))/2)) + m.styles.dim.Render(text)
			}
		}
		return ""
	}
	mode := config.NormalizeFooter(m.preferences.saved.Footer)
	if mode == "curated" {
		return m.renderCuratedFooter()
	}
	minimal := mode == "minimal" || (mode == "full" && m.width < t.compactBelow)
	keyStyle := m.styles.footerKey
	rightGutter := t.compactRightGutter
	if mode == "full" && m.width > t.fullAbove {
		keyStyle = m.styles.footerFullKey
		rightGutter = t.fullRightGutter
	}
	render := func(h footerHint) string {
		key := keyStyle.Render(h.key)
		if minimal {
			return key
		}
		return key + space + m.styles.footerDescription.Render(h.label)
	}
	primary, secondary := m.managementFooterHints()
	hints := append(append([]footerHint(nil), primary...), secondary...)
	context := m.styles.footerContext.Render("Navigation" + t.contextSuffix)
	sep := m.styles.footerSeparator.Render(t.separator)
	joinHints := func(n int) string {
		parts := make([]string, 0, n)
		for _, h := range hints[:n] {
			parts = append(parts, render(h))
		}
		left := context
		if n > 0 {
			left += space + strings.Join(parts, strings.Repeat(" ", t.hintGap))
		}
		if n < len(hints) {
			left += space + m.styles.dim.Render(m.tokens.marks.ellipsis)
		}
		return left
	}
	pinned := []footerHint{{"↑↓", "Select"}, {"Alt+J/K", "Sessions"}, {"F6", "Terminal"}, {"?", "Help"}, {"q", "Quit"}}
	optional := []footerHint{{"/", "Search"}, {"S", "Settings"}, {"Alt+V", "Grouped/Flat"}}
	if len(m.workspace.bindings.Overrides) > 0 {
		pinned = []footerHint{{m.keyLabel("workspace", "toggle_focus"), "Focus"}, {m.keyLabel("management", "help"), "Help"}, {m.keyLabel("management", "quit"), "Quit"}}
		optional = nil
	}
	right := func(n int) string {
		parts := make([]string, 0, len(pinned)+n)
		ordered := append(append([]footerHint(nil), pinned[:len(pinned)-1]...), optional[:n]...)
		ordered = append(ordered, pinned[len(pinned)-1])
		for _, h := range ordered {
			text := h.key
			if !minimal {
				text += space + h.label
			}
			parts = append(parts, m.styles.dim.Render(text))
		}
		return strings.Join(parts, sep)
	}
	assemble := func(left, right string) (string, bool) {
		if lipgloss.Width(left)+t.blockGap+lipgloss.Width(right) > m.width {
			return "", false
		}
		gap := max(t.blockGap, m.width-lipgloss.Width(left)-lipgloss.Width(right)-rightGutter)
		return left + strings.Repeat(" ", gap) + right, true
	}
	for n := len(optional); n >= 0; n-- {
		if line, ok := assemble(joinHints(len(hints)), right(n)); ok {
			return line
		}
	}
	for n := len(hints) - 1; n >= 0; n-- {
		if line, ok := assemble(joinHints(n), right(0)); ok {
			return line
		}
	}
	return fitFrame(right(0), m.width, 1)
}

func (m *Model) renderTerminalFooter() string {
	focus := m.keyLabel("workspace", "toggle_focus")
	if focus == "f6" {
		focus = "F6"
	}
	switchKey := "Alt+J/K"
	shortSwitch := switchKey
	help := m.keyLabel("management", "help")
	if len(m.workspace.bindings.Overrides) > 0 {
		shortSwitch = m.keyLabel("workspace", "next")
		switchKey = shortSwitch + " Next"
	} else {
		switchKey += " Switch sessions"
	}
	gap := strings.Repeat(" ", m.tokens.workspace.shortcutGap)
	width := m.workspaceGeometry().bodyWidth
	for _, hints := range [][]string{
		{focus + " Navigate", switchKey, help + " Help"},
		{focus + " Navigate", shortSwitch, help + " Help"},
		{focus + " Navigate", help + " Help"},
		{focus},
	} {
		line := strings.Join(hints, gap)
		if cells := lipgloss.Width(line); cells <= width {
			return strings.Repeat(" ", max(0, width-cells-m.tokens.workspace.contentInset)) + line
		}
	}
	return ""
}
