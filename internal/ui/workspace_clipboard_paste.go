package ui

import (
	"context"
	"errors"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

var errClipboardPaste = errors.New("Clipboard paste unavailable or exceeds text limit; not sent")

func clipboardShortcut(msg tea.KeyPressMsg) bool {
	locks := tea.ModCapsLock | tea.ModNumLock | tea.ModScrollLock
	return (msg.Code == 'v' || msg.Code == 'V') && msg.Mod & ^locks == tea.ModCtrl
}

// The existing writer reserves ordering before reading the clipboard. Enter,
// a switch, or later accepted input cannot overtake the paste. No fallback key
// or retry is sent after a failed read or uncertain transport operation.
func writeClipboardPaste(ctx context.Context, conn terminal.Connection, read func(context.Context) (string, error)) error {
	if read == nil {
		return errClipboardPaste
	}
	text, err := read(ctx)
	if err != nil || !utf8.ValidString(text) || len(text) > terminal.MaxInputBytes {
		return errClipboardPaste
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return conn.Paste(ctx, text)
}
func (m *Model) failWorkspaceInput(err error) bool {
	if errors.Is(err, errClipboardPaste) {
		m.status = errClipboardPaste.Error()
		return false
	}
	m.failWorkspace(err)
	return true
}

func pureModifier(msg tea.KeyPressMsg) bool {
	if msg.Text != "" {
		return false
	}
	switch msg.Code {
	case tea.KeyLeftCtrl, tea.KeyRightCtrl, tea.KeyLeftShift, tea.KeyRightShift,
		tea.KeyLeftAlt, tea.KeyRightAlt, tea.KeyLeftSuper, tea.KeyRightSuper,
		tea.KeyLeftMeta, tea.KeyRightMeta, tea.KeyLeftHyper, tea.KeyRightHyper,
		tea.KeyCapsLock, tea.KeyNumLock, tea.KeyScrollLock:
		return true
	}
	return false
}
