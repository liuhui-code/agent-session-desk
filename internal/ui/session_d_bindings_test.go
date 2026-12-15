package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/keybindings"
	"testing"
)

func TestManagementDRemovalRespectsRemappingAndDisabling(t *testing.T) {
	for _, override := range []string{"ctrl+d", ""} {
		t.Run(override, func(t *testing.T) {
			h, _, _, _ := sessionDHarness(t, false, false)
			h.m.workspace.bindings = keybindings.Map{Overrides: map[string]string{"management.delete": override}}
			h.send(tea.KeyPressMsg{Code: tea.KeyF6})
			h.until(func() bool { return h.m.workspace.pending == 0 })
			h.send(tea.KeyPressMsg{Code: 'd', Text: "d"})
			if h.m.sessionDeletion != nil || h.m.sessionStop != nil || h.m.sessionDeletionIntent != nil {
				t.Fatal("disabled old d acted")
			}
			key := tea.KeyPressMsg{Code: tea.KeyDelete}
			if override != "" {
				key = tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl}
			}
			h.send(key)
			h.until(func() bool { return h.m.sessionDeletion != nil })
			if h.m.sessionStop != nil {
				t.Fatal("remapped deletion became stop")
			}
		})
	}
}
func TestSeparateStopShortcutCanBeRemappedAndDisabled(t *testing.T) {
	for _, override := range []string{"f8", ""} {
		t.Run(override, func(t *testing.T) {
			h, _, _, _ := sessionDHarness(t, false, false)
			h.m.workspace.bindings = keybindings.Map{Overrides: map[string]string{"management.stop": override}}
			if err := h.m.workspace.bindings.Validate(); err != nil {
				t.Fatal(err)
			}
			h.send(tea.KeyPressMsg{Code: tea.KeyF6})
			h.until(func() bool { return h.m.workspace.pending == 0 })
			h.send(tea.KeyPressMsg{Code: 's', Text: "s"})
			if h.m.sessionStop != nil || h.m.sessionStopIntent != nil || h.m.sessionDeletion != nil {
				t.Fatal("disabled old s acted")
			}
			if override != "" {
				h.send(tea.KeyPressMsg{Code: tea.KeyF8})
				h.until(func() bool { return h.m.sessionStop != nil })
				if h.m.sessionDeletion != nil {
					t.Fatal("stop became deletion")
				}
			}
		})
	}
}
