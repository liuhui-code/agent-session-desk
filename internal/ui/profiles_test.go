package ui

import (
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/profiles"
)

func TestProfilesManagementPOpensWithoutLaunching(t *testing.T) {
	h, s := attentionUIFixture(t)
	path := filepath.Join(t.TempDir(), "terminal-profiles.toml")
	lib := profiles.Library{Version: 1, Profiles: []profiles.Profile{{ID: "one", Name: "Project one", Command: "public-command"}}}
	if err := profiles.Save(path, lib); err != nil {
		t.Fatal(err)
	}
	h.m.profiles.path = path
	h.m.workspace.focused = false
	h.send(tea.KeyPressMsg{Code: 'P', Text: "P"})
	if h.m.profiles.dialog == nil {
		t.Fatal("P did not open preset picker")
	}
	h.until(func() bool { return h.m.profiles.dialog.ready })
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.starts) != 0 {
		t.Fatal("opening profiles ran a command")
	}
}
