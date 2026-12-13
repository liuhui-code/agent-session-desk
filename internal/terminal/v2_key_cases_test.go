package terminal_test

import "github.com/liuhui-code/agent-session-desk/internal/terminal"

type v2KeyCase struct {
	name                      string
	event                     terminal.KeyEvent
	operation, payload, bytes string
}

func v2KeyCases(application bool) []v2KeyCase {
	up, home := "\x1b[A", "\x1b[H"
	if application {
		up, home = "\x1bOA", "\x1bOH"
	}
	return []v2KeyCase{
		{"tab", terminal.KeyEvent{Identity: terminal.IdentityTab, Text: "\t"}, "keys", "Tab", "\t"},
		{"backtab", terminal.KeyEvent{Identity: terminal.IdentityTab, Mod: terminal.KeyShift}, "keys", "BTab", "\x1b[Z"},
		{"enter-associated-cr", terminal.KeyEvent{Identity: terminal.IdentityEnter, Text: "\r"}, "keys", "Enter", "\r"},
		{"enter-associated-crlf", terminal.KeyEvent{Identity: terminal.IdentityEnter, Text: "\r\n"}, "keys", "Enter", "\r"},
		{"escape", terminal.KeyEvent{Identity: terminal.IdentityEscape}, "keys", "Escape", "\x1b"},
		{"backspace", terminal.KeyEvent{Identity: terminal.IdentityBackspace}, "keys", "BSpace", "\x7f"},
		{"up", terminal.KeyEvent{Identity: terminal.IdentityUp}, "keys", "Up", up},
		{"home", terminal.KeyEvent{Identity: terminal.IdentityHome}, "keys", "Home", home},
		{"ctrl-alt-left", terminal.KeyEvent{Identity: terminal.IdentityLeft, Mod: terminal.KeyCtrl | terminal.KeyAlt}, "keys", "C-M-Left", "\x1b[1;7D"},
		{"shift-right", terminal.KeyEvent{Identity: terminal.IdentityRight, Mod: terminal.KeyShift}, "keys", "S-Right", "\x1b[1;2C"},
		{"page-up", terminal.KeyEvent{Identity: terminal.IdentityPageUp}, "keys", "PPage", "\x1b[5~"},
		{"delete", terminal.KeyEvent{Identity: terminal.IdentityDelete}, "keys", "DC", "\x1b[3~"},
		{"insert", terminal.KeyEvent{Identity: terminal.IdentityInsert}, "keys", "IC", "\x1b[2~"},
		{"f1", terminal.KeyEvent{Identity: terminal.IdentityF1}, "keys", "F1", "\x1bOP"},
		{"f12", terminal.KeyEvent{Identity: terminal.IdentityF1 + 11}, "keys", "F12", "\x1b[24~"},
		{"ctrl-f5", terminal.KeyEvent{Identity: terminal.IdentityF1 + 4, Mod: terminal.KeyCtrl}, "keys", "C-F5", "\x1b[15;5~"},
		{"ctrl-c", terminal.KeyEvent{Key: "c", Mod: terminal.KeyCtrl}, "text", "\x03", "\x03"},
		{"ctrl-v-key-not-paste", terminal.KeyEvent{Key: "v", Mod: terminal.KeyCtrl}, "keys", "C-v", "\x16"},
		{"ctrl-shift-c", terminal.KeyEvent{Key: "c", Mod: terminal.KeyCtrl | terminal.KeyShift}, "key", "C-S-c", "\x03"},
		{"ctrl-space", terminal.KeyEvent{Identity: terminal.IdentitySpace, Mod: terminal.KeyCtrl}, "key", "C-Space", "\x00"},
		{"alt-escape", terminal.KeyEvent{Identity: terminal.IdentityEscape, Mod: terminal.KeyAlt}, "key", "M-Escape", "\x1b\x1b"},
		{"alt-b", terminal.KeyEvent{Key: "b", Mod: terminal.KeyAlt}, "keys", "M-b", "\x1bb"},
		{"alt-shift-b", terminal.KeyEvent{Key: "b", Mod: terminal.KeyAlt | terminal.KeyShift}, "keys", "M-B", "\x1bB"},
		{"repeat", terminal.KeyEvent{Key: "a", Text: "a", Phase: terminal.KeyRepeat}, "text", "a", "a"},
		{"unicode", terminal.KeyEvent{Key: "界", Text: "界"}, "text", "界", "界"},
		{"ime-commit", terminal.KeyEvent{Identity: terminal.IdentityText, Text: "中文🐈"}, "text", "中文🐈", "中文🐈"},
		{"keypad-loss", terminal.KeyEvent{Identity: terminal.IdentityEnter, Location: terminal.LocationKeypad}, "keys", "Enter", "\r"},
	}
}
