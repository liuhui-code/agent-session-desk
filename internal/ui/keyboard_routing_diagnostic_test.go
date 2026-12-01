package ui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"strings"
	"testing"
)

// Characterizes only the app boundary. Injected KeyPressMsg is not evidence
// of physical Windows key delivery or of a target Agent receiving the key.
func TestKeyboardFocusRoutingCharacterization(t *testing.T) {
	s := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil && h.m.workspace.pending == 0 })
	s.mu.Lock()
	stream := s.streams["first"]
	s.mu.Unlock()
	keys := func() []string {
		stream.mu.Lock()
		defer stream.mu.Unlock()
		var out []string
		for _, v := range stream.writes {
			if strings.HasPrefix(v, "key:") {
				out = append(out, v)
			}
		}
		return out
	}
	cases := []struct {
		msg  tea.KeyPressMsg
		want string
	}{
		{tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}, "key:BTab"},
		{tea.KeyPressMsg{Code: tea.KeyTab}, "key:Tab"},
		{tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift | tea.ModCapsLock | tea.ModNumLock}, "key:BTab"},
		{tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModCtrl | tea.ModShift}, "key:C-S-Tab"},
		{tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}, "key:C-c"},
		{tea.KeyPressMsg{Code: tea.KeyLeft, Mod: tea.ModCtrl}, "key:C-Left"},
		{tea.KeyPressMsg{Code: 'b', Mod: tea.ModAlt}, "key:M-b"},
		{tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModShift}, "key:S-Enter"},
		{tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl | tea.ModShift}, "key:C-S-c"},
	}
	for i, c := range cases {
		h.send(c.msg)
		h.until(func() bool { return len(keys()) == i+1 })
		got := keys()[i]
		if got != c.want || h.m.closed {
			t.Fatal(c.msg.String(), got)
		}
		t.Logf("terminal focus: %s -> %s", c.msg.String(), got)
	}
	h.until(func() bool { return h.m.workspace.pending == 0 })
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	if h.m.workspace.focused {
		t.Fatal("focus did not switch")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	h.send(tea.KeyPressMsg{Code: tea.KeyTab})
	if len(keys()) != len(cases) || h.m.closed {
		t.Fatal("management Tab/Shift+Tab reached Agent or quit")
	}
	t.Log("management focus: tab / shift+tab -> no terminal write")
	h.send(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	h.until(func() bool { return h.m.closed })
	if len(keys()) != len(cases) {
		t.Fatal("management Ctrl+C was not isolated from terminal")
	}
	t.Log("management focus: ctrl+c -> app quit, no terminal write")
}
