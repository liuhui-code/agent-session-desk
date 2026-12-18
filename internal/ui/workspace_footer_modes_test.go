package ui

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/config"
)

func TestLegacyFooterPreferenceSurvivesOtherSettingsAndLeavesTerminalInputLiteral(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ui.toml")
	s := directDragFixture()
	h := newWorkspaceHarness(t, s, Options{Footer: "curated", SidebarMode: "flat", SaveUISettings: func(_ context.Context, v config.UISettings) error { return config.SaveUI(path, v) }})
	h.until(func() bool { return h.m.workspace.conn != nil })
	s.mu.Lock()
	original := s.streams["first"]
	s.mu.Unlock()
	before := h.m.workspace.tabs[h.m.workspace.active].session
	h.send(tea.KeyPressMsg{Code: 'S', Text: "S"})
	openThemeSettings(t, h)
	h.send(tea.KeyPressMsg{Code: tea.KeyRight})
	h.until(func() bool { return !h.m.preferences.busy })
	h.send(tea.KeyPressMsg{Code: tea.KeyDown})
	h.send(tea.KeyPressMsg{Code: tea.KeyRight})
	h.send(tea.KeyPressMsg{Code: tea.KeyEscape})
	h.until(func() bool { return h.m.densitySettings == nil && h.m.workspace.conn != nil })
	saved, err := config.LoadUI(path)
	if err != nil || saved.Footer != "curated" || saved.Theme != "light" || saved.SidebarDensity != "minimal" {
		t.Fatalf("combined save lost footer or other choices: %+v %v", saved, err)
	}
	if !sameRun(before, h.m.workspace.tabs[h.m.workspace.active].session) {
		t.Fatal("footer setting changed original Session/Run")
	}
	original.mu.Lock()
	defer original.mu.Unlock()
	count := 0
	for _, v := range original.writes {
		if v == "text:S" {
			count++
		} else if strings.HasPrefix(v, "text:") || strings.HasPrefix(v, "key:") {
			t.Errorf("settings leaked input: %s", v)
		}
	}
	if count != 1 {
		t.Fatalf("terminal-focus S was not delivered exactly once: %d", count)
	}
}
