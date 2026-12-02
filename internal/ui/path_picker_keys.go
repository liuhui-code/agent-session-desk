// Adapted from Agent Deck, Copyright (c) 2025 Ashesh Goplani.
// SPDX-License-Identifier: MIT
// Source: newdialog.go and group_dialog.go at
// 80494e527393b7ead00da30018e6ee7e60e9d7a0; generic CLI fields and v2 messages.
package ui

import (
	tea "charm.land/bubbletea/v2"
)

func (m *Model) pathPickerKey(p *pathPicker, key, text string) (tea.Cmd, bool) {
	if key == "ctrl+c" || key == "ctrl+s" || p == nil || !m.pathPopupAvailable() || p.hidden || len(p.matches) == 0 {
		return nil, false
	}
	switch key {
	case "up", "ctrl+p":
		p.navigated = true
		p.selected = (p.selected + len(p.matches) - 1) % len(p.matches)
		return nil, true
	case "down", "ctrl+n":
		p.navigated = true
		p.selected = (p.selected + 1) % len(p.matches)
		return nil, true
	case "tab", "enter":
		m.setPathValue(p, p.matches[p.selected])
		p.hidden = true
		return nil, true
	case "esc":
		p.hidden = true
		return nil, true
	}
	return nil, false
}
