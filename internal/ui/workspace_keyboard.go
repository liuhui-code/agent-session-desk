package ui

import (
	"fmt"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// Translate only the host event shape, after application bindings/focus.
// Retain layout hints until the adapter; they are not raw Win32 key records.
func workspaceKeyEvent(key tea.Key) terminal.KeyEvent {
	e := terminal.KeyEvent{Text: key.Text, ShiftedCode: key.ShiftedCode, BaseCode: key.BaseCode}
	if key.IsRepeat {
		e.Phase = terminal.KeyRepeat
	}
	known := tea.ModShift | tea.ModAlt | tea.ModCtrl | tea.ModCapsLock | tea.ModNumLock | tea.ModScrollLock | tea.ModSuper | tea.ModHyper | tea.ModMeta
	for _, m := range []struct {
		tea      tea.KeyMod
		terminal terminal.KeyMod
	}{{tea.ModShift, terminal.KeyShift}, {tea.ModAlt, terminal.KeyAlt}, {tea.ModCtrl, terminal.KeyCtrl},
		{tea.ModCapsLock, terminal.KeyCapsLock}, {tea.ModNumLock, terminal.KeyNumLock}, {tea.ModScrollLock, terminal.KeyScrollLock},
		{tea.ModSuper, terminal.KeySuper}, {tea.ModHyper, terminal.KeyHyper}, {tea.ModMeta, terminal.KeyMeta}} {
		if key.Mod&m.tea != 0 {
			e.Mod |= m.terminal
		}
	}
	if key.Mod & ^known != 0 {
		e.Mod |= terminal.KeyOtherModifier
	}
	names := map[rune]string{
		tea.KeyEnter: "Enter", tea.KeyKpEnter: "Enter", tea.KeyTab: "Tab", tea.KeySpace: "Space", tea.KeyBackspace: "BSpace", tea.KeyEscape: "Escape",
		tea.KeyLeft: "Left", tea.KeyRight: "Right", tea.KeyUp: "Up", tea.KeyDown: "Down",
		tea.KeyHome: "Home", tea.KeyEnd: "End", tea.KeyPgUp: "PPage", tea.KeyPgDown: "NPage",
		tea.KeyDelete: "DC", tea.KeyInsert: "IC",
	}
	e.Key = names[key.Code]
	if key.Code >= tea.KeyF1 && key.Code <= tea.KeyF12 {
		e.Key = fmt.Sprintf("F%d", key.Code-tea.KeyF1+1)
	}
	if e.Key == "" && unicode.IsPrint(key.Code) {
		e.Key = string(key.Code)
	}
	return e
}
