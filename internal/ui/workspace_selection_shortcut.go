package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// Native mouse-up already performs the yank. Keep its immediate copy shortcut
// local so Ctrl+C does not also interrupt the original foreground program.
// Any new input/navigation/click or generation change retires this context.
type workspaceSelectionShortcut struct {
	generation    uint64
	pending, held bool
}

func selectionCopyKey(msg tea.KeyPressMsg) bool {
	locks := tea.ModCapsLock | tea.ModNumLock | tea.ModScrollLock
	return (msg.Code == 'c' || msg.Code == 'C') && msg.Mod & ^locks == tea.ModCtrl
}
func selectionModifierKey(msg tea.KeyPressMsg) bool {
	id, _ := hostKeyIdentity(msg.Code)
	switch id {
	case terminal.IdentityShift, terminal.IdentityControl, terminal.IdentityAlt, terminal.IdentitySuper, terminal.IdentityHyper, terminal.IdentityMeta, terminal.IdentityCapsLock, terminal.IdentityNumLock, terminal.IdentityScrollLock:
		return true
	}
	return false
}
func (m *Model) consumeSelectionCopyKey(msg tea.KeyPressMsg) bool {
	w := m.workspace
	op := &w.selectionShortcut
	if !w.focused || w.busy || w.err != nil || w.conn == nil || op.generation != w.generation || !selectionCopyKey(msg) {
		return false
	}
	if op.pending {
		op.pending = false
		op.held = true
		if copySuccessNotice(m.status) {
			m.status = ""
		}
		return true
	}
	if op.held && msg.IsRepeat {
		return true
	}
	w.selectionShortcut = workspaceSelectionShortcut{}
	return false
}
