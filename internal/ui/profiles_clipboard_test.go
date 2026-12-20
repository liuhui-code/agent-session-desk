package ui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/profiles"
)

func TestProfileEditorClipboardShortcutInsertsAtCursor(t *testing.T) {
	h, s := profileFixture(t, profiles.Profile{ID: "one", Name: "Shell", Command: "echo end"})
	h.m.readClipboard = func(context.Context) (string, error) { return "开发 ", nil }
	h.send(tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl})
	h.send(tea.KeyPressMsg{Code: tea.KeyTab})
	h.send(tea.KeyPressMsg{Code: tea.KeyTab})
	for range 3 {
		h.send(tea.KeyPressMsg{Code: tea.KeyLeft})
	}
	_, cmd := h.m.Update(tea.KeyPressMsg{Code: 'v', Mod: tea.ModCtrl})
	if cmd == nil {
		t.Fatal("Profile editor dropped Ctrl+V")
	}
	h.send(cmd())
	d := h.m.profiles.dialog
	if d.editor == nil || d.editor.fields[2].Value() != "echo 开发 end" || d.editor.focus != 2 {
		t.Fatal("Ctrl+V did not insert Unicode at the command cursor")
	}
	lib, err := profiles.Load(h.m.profiles.path)
	if err != nil || len(lib.Profiles) != 1 || lib.Profiles[0].Command != "echo end" || profileStartCount(s) != 0 {
		t.Fatal("pasting changed the preset file or started a Run")
	}
}

func TestProfileEditorClipboardSharesPasteValidation(t *testing.T) {
	for _, tc := range []struct {
		name, text, notice string
		err                error
	}{
		{name: "multiline", text: "first\r\nsecond", notice: "one line"},
		{name: "oversized", text: strings.Repeat("界", launchFieldLimit), notice: "byte limit"},
		{name: "clipboard unavailable", notice: "Clipboard text unavailable", err: context.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, _ := profileFixture(t)
			h.m.readClipboard = func(context.Context) (string, error) { return tc.text, tc.err }
			h.send(tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl})
			h.send(tea.PasteMsg{Content: "draft"})
			_, cmd := h.m.Update(tea.KeyPressMsg{Code: 'v', Mod: tea.ModCtrl})
			if cmd == nil {
				t.Fatal("clipboard read was not scheduled")
			}
			h.send(cmd())
			d := h.m.profiles.dialog
			if d.editor.fields[0].Value() != "draft" || !strings.Contains(d.notice, tc.notice) {
				t.Fatal("invalid clipboard changed the draft or gave no feedback")
			}
		})
	}
}

func TestProfileEditorClipboardResultStaysWithOriginalField(t *testing.T) {
	for _, action := range []struct {
		name string
		msgs []tea.Msg
		want string
	}{
		{name: "change field and return", msgs: []tea.Msg{tea.KeyPressMsg{Code: tea.KeyTab}, tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}}},
		{name: "reopen editor", msgs: []tea.Msg{tea.KeyPressMsg{Code: tea.KeyEsc}, tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl}}},
		{name: "shrink and return", msgs: []tea.Msg{tea.WindowSizeMsg{Width: 12, Height: 4}, tea.WindowSizeMsg{Width: 120, Height: 32}}},
		{name: "direct paste", msgs: []tea.Msg{tea.PasteMsg{Content: "host text"}}, want: "host text"},
	} {
		t.Run(action.name, func(t *testing.T) {
			h, _ := profileFixture(t)
			h.m.readClipboard = func(context.Context) (string, error) { return "stale", nil }
			h.send(tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl})
			_, cmd := h.m.Update(tea.KeyPressMsg{Code: 'v', Mod: tea.ModCtrl})
			if cmd == nil {
				t.Fatal("clipboard read was not scheduled")
			}
			result := cmd()
			for _, msg := range action.msgs {
				h.send(msg)
			}
			h.send(result)
			d := h.m.profiles.dialog
			if d.editor.fields[0].Value() != action.want || d.editor.fields[1].Value() != "" || d.notice != "" {
				t.Fatal("stale clipboard inserted text or changed feedback")
			}
		})
	}
}

func TestProfileEditorClipboardReadsOnlyForEditableField(t *testing.T) {
	h, _ := profileFixture(t)
	h.m.readClipboard = func(context.Context) (string, error) { return "wrong", nil }
	ctrlV := tea.KeyPressMsg{Code: 'v', Mod: tea.ModCtrl}
	if _, cmd := h.m.Update(ctrlV); cmd != nil {
		t.Fatal("Profiles list requested clipboard access")
	}
	h.send(tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl})
	repeat := ctrlV
	repeat.IsRepeat = true
	if _, cmd := h.m.Update(repeat); cmd != nil {
		t.Fatal("held Ctrl+V requested clipboard access")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	if _, cmd := h.m.Update(ctrlV); cmd != nil {
		t.Fatal("Save requested clipboard access")
	}
}
