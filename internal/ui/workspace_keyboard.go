package ui

import (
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

	e.SourceCode = key.Code
	e.Identity, e.Location = hostKeyIdentity(key.Code)
	if e.Identity == terminal.IdentityCharacter {
		if char, ok := keypadCharacters[key.Code]; ok {
			e.Key = string(char)
		} else {
			e.Key = string(key.Code)
		}
	}
	return e
}

type hostKeyAlias struct {
	id       terminal.KeyIdentity
	location terminal.KeyLocation
}

var hostKeyAliases = map[rune]hostKeyAlias{
	tea.KeyEnter:      {id: terminal.IdentityEnter},
	tea.KeyTab:        {id: terminal.IdentityTab},
	tea.KeySpace:      {id: terminal.IdentitySpace},
	tea.KeyBackspace:  {id: terminal.IdentityBackspace},
	tea.KeyEscape:     {id: terminal.IdentityEscape},
	tea.KeyLeft:       {id: terminal.IdentityLeft},
	tea.KeyRight:      {id: terminal.IdentityRight},
	tea.KeyUp:         {id: terminal.IdentityUp},
	tea.KeyDown:       {id: terminal.IdentityDown},
	tea.KeyHome:       {id: terminal.IdentityHome},
	tea.KeyEnd:        {id: terminal.IdentityEnd},
	tea.KeyPgUp:       {id: terminal.IdentityPageUp},
	tea.KeyPgDown:     {id: terminal.IdentityPageDown},
	tea.KeyDelete:     {id: terminal.IdentityDelete},
	tea.KeyInsert:     {id: terminal.IdentityInsert},
	tea.KeyBegin:      {id: terminal.IdentityBegin},
	tea.KeyFind:       {id: terminal.IdentityFind},
	tea.KeySelect:     {id: terminal.IdentitySelect},
	tea.KeyCapsLock:   {id: terminal.IdentityCapsLock},
	tea.KeyNumLock:    {id: terminal.IdentityNumLock},
	tea.KeyScrollLock: {id: terminal.IdentityScrollLock},
	tea.KeyKpEnter:    {terminal.IdentityEnter, terminal.LocationKeypad},
	tea.KeyKpUp:       {terminal.IdentityUp, terminal.LocationKeypad},
	tea.KeyKpDown:     {terminal.IdentityDown, terminal.LocationKeypad},
	tea.KeyKpLeft:     {terminal.IdentityLeft, terminal.LocationKeypad},
	tea.KeyKpRight:    {terminal.IdentityRight, terminal.LocationKeypad},
	tea.KeyKpHome:     {terminal.IdentityHome, terminal.LocationKeypad},
	tea.KeyKpEnd:      {terminal.IdentityEnd, terminal.LocationKeypad},
	tea.KeyKpPgUp:     {terminal.IdentityPageUp, terminal.LocationKeypad},
	tea.KeyKpPgDown:   {terminal.IdentityPageDown, terminal.LocationKeypad},
	tea.KeyKpInsert:   {terminal.IdentityInsert, terminal.LocationKeypad},
	tea.KeyKpDelete:   {terminal.IdentityDelete, terminal.LocationKeypad},
	tea.KeyKpBegin:    {terminal.IdentityBegin, terminal.LocationKeypad},
	tea.KeyLeftCtrl:   {terminal.IdentityControl, terminal.LocationLeft},
	tea.KeyLeftShift:  {terminal.IdentityShift, terminal.LocationLeft},
	tea.KeyLeftAlt:    {terminal.IdentityAlt, terminal.LocationLeft},
	tea.KeyLeftSuper:  {terminal.IdentitySuper, terminal.LocationLeft},
	tea.KeyLeftHyper:  {terminal.IdentityHyper, terminal.LocationLeft},
	tea.KeyLeftMeta:   {terminal.IdentityMeta, terminal.LocationLeft},
	tea.KeyRightCtrl:  {terminal.IdentityControl, terminal.LocationRight},
	tea.KeyRightShift: {terminal.IdentityShift, terminal.LocationRight},
	tea.KeyRightAlt:   {terminal.IdentityAlt, terminal.LocationRight},
	tea.KeyRightSuper: {terminal.IdentitySuper, terminal.LocationRight},
	tea.KeyRightHyper: {terminal.IdentityHyper, terminal.LocationRight},
	tea.KeyRightMeta:  {terminal.IdentityMeta, terminal.LocationRight},
}

var keypadCharacters = map[rune]rune{
	tea.KeyKpEqual:    '=',
	tea.KeyKpMultiply: '*',
	tea.KeyKpPlus:     '+',
	tea.KeyKpComma:    ',',
	tea.KeyKpMinus:    '-',
	tea.KeyKpDecimal:  '.',
	tea.KeyKpDivide:   '/',
	tea.KeyKpSep:      ',',
	tea.KeyKp0:        '0',
	tea.KeyKp1:        '1',
	tea.KeyKp2:        '2',
	tea.KeyKp3:        '3',
	tea.KeyKp4:        '4',
	tea.KeyKp5:        '5',
	tea.KeyKp6:        '6',
	tea.KeyKp7:        '7',
	tea.KeyKp8:        '8',
	tea.KeyKp9:        '9',
}

func hostKeyIdentity(code rune) (terminal.KeyIdentity, terminal.KeyLocation) {
	if _, ok := keypadCharacters[code]; ok {
		return terminal.IdentityCharacter, terminal.LocationKeypad
	}
	if a, ok := hostKeyAliases[code]; ok {
		return a.id, a.location
	}
	if code >= tea.KeyF1 && code <= tea.KeyF63 {
		return terminal.IdentityF1 + terminal.KeyIdentity(code-tea.KeyF1), terminal.LocationStandard
	}
	if code == tea.KeyExtended {
		return terminal.IdentityText, terminal.LocationStandard
	}
	if unicode.IsPrint(code) {
		return terminal.IdentityCharacter, terminal.LocationStandard
	}
	return terminal.IdentityUnknown, terminal.LocationStandard
}
