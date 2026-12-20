package ui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestWorkspaceOuterInsetsRemainWhenSidebarIsHidden(t *testing.T) {
	h := newWorkspaceHarness(t, directDragFixture())
	h.until(func() bool { return h.m.workspace.conn != nil })
	for _, width := range []int{120, 63, 49, 12} {
		h.send(tea.WindowSizeMsg{Width: width, Height: 12})
		h.m.workspace.sidebarHidden = true
		g := h.m.workspaceGeometry()
		if g.x != 2 || g.y != g.bodyY || g.width != width-4 || g.y+g.height != g.noticeY || g.noticeY != h.m.height-1 {
			t.Errorf("hidden insets %d: %+v", width, g)
		}
		lines := strings.Split(ansi.Strip(h.m.View().Content), "\n")
		if strings.TrimSpace(lines[0]) != "" || !strings.HasPrefix(strings.TrimSpace(lines[g.noticeY]), "Term") {
			t.Fatal("the top margin or terminal mode row is missing")
		}
		for _, line := range lines {
			if ansi.StringWidth(line) != width {
				t.Fatal("frame exceeds width")
			}
		}
	}
}

func TestNavigationShortcutsStayInHelp(t *testing.T) {
	h := newWorkspaceHarness(t, directDragFixture())
	h.until(func() bool { return h.m.workspace.conn != nil })
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	g := h.m.workspaceGeometry()
	if g.y+g.height != g.noticeY || g.noticeY != h.m.height-1 {
		t.Fatalf("navigation changed the space for a transient notice: %+v", g)
	}
	last := strings.Split(ansi.Strip(h.m.View().Content), "\n")[g.noticeY]
	if !strings.HasPrefix(strings.TrimSpace(last), "Navigation") || strings.Contains(last, "F6") ||
		strings.Contains(last, "Alt+J/K") || strings.Contains(last, "? Help") {
		t.Fatal("navigation shows shortcuts at the bottom")
	}
	h.send(tea.KeyPressMsg{Code: '?', Text: "?"})
	h.until(func() bool { return strings.Contains(h.m.View().Content, "Quick start") })
	h.send(tea.KeyPressMsg{Code: tea.KeyTab})
	if !strings.Contains(ansi.Strip(h.m.View().Content), "Toggle navigation/terminal focus") {
		t.Fatal("full help lacks the focus shortcut")
	}
}

func TestF2RenamesActiveTerminalInsteadOfUnfocusedSelection(t *testing.T) {
	s := newRenameFixture()
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil })
	h.m.cursor = 1
	h.send(tea.KeyPressMsg{Code: tea.KeyF2})
	h.until(func() bool { return h.m.rename != nil })
	if h.m.rename.target.ID != "first" {
		t.Fatal("F2 renamed an inactive selection")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyEscape})
}

func TestAltJKSwitchesSessionsWhileTypingWithoutLeakingKeys(t *testing.T) {
	s := directDragFixture()
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return strings.Contains(h.m.View().Content, "shell marker first") })
	s.mu.Lock()
	first := s.streams["first"]
	s.mu.Unlock()
	h.send(tea.KeyPressMsg{Code: 'd', Text: "draft-A"})
	h.send(tea.KeyPressMsg{Code: 'j', Mod: tea.ModAlt})
	h.until(func() bool { return strings.Contains(h.m.View().Content, "shell marker second") })
	s.mu.Lock()
	second := s.streams["second"]
	s.mu.Unlock()
	h.send(tea.KeyPressMsg{Code: 'd', Text: "draft-B"})
	h.send(tea.KeyPressMsg{Code: 'k', Mod: tea.ModAlt})
	h.until(func() bool { return strings.Contains(h.m.View().Content, "shell marker first") })
	for index, stream := range []*workspaceStream{first, second} {
		stream.mu.Lock()
		got := strings.Join(stream.writes, ";")
		stream.mu.Unlock()
		want := []string{"text:draft-A", "text:draft-B"}[index]
		if strings.Contains(got, "alt+") || strings.Count(got, want) != 1 {
			t.Fatalf("original input owner changed: %q", got)
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.starts) != 0 {
		t.Fatal("session switching created a process")
	}
}

func TestInsetListFirstRowClickUsesRenderedCoordinates(t *testing.T) {
	m := New(context.Background(), &workspaceFixture{})
	defer m.Close()
	m.width, m.height = 120, 24
	m.sessions, m.cursor = sampleSessions(), 1
	m.sidebarMode = "flat"
	m.workspace.focused = false
	g := m.workspaceGeometry()
	m.workspaceClick(tea.MouseClickMsg{X: g.listX, Y: g.listY - 1, Button: tea.MouseLeft})
	if m.cursor != 1 {
		t.Fatal("top margin selected a hidden row")
	}
	if m.launch != nil {
		t.Fatal("top margin opened creation")
	}
	m.workspaceClick(tea.MouseClickMsg{X: g.listX + 1, Y: g.listY, Button: tea.MouseLeft})
	if m.cursor != 0 {
		t.Fatal("inset first row did not select first session")
	}
}

func TestF2RenamesSelectedGroupWithoutTerminalInput(t *testing.T) {
	s := &groupRenameFixture{groupedFixture: newGroupedFixture()}
	h := newWorkspaceHarness(t, s, Options{})
	h.until(func() bool { return h.m.workspace.conn != nil })
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.send(tea.KeyPressMsg{Code: tea.KeyUp})
	h.send(tea.KeyPressMsg{Code: tea.KeyF2})
	h.until(func() bool { return h.m.groupDialog != nil })
	h.send(tea.KeyPressMsg{Code: tea.KeyEscape})
	if s.renameCalls != 0 {
		t.Fatal("cancelled F2 editor changed group")
	}
}

func TestF2FromHiddenSidebarRestoresHiddenTerminal(t *testing.T) {
	h := newWorkspaceHarness(t, newRenameFixture())
	h.until(func() bool { return h.m.workspace.conn != nil })
	h.send(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	h.send(tea.KeyPressMsg{Code: tea.KeyF2})
	h.until(func() bool { return h.m.rename != nil })
	h.send(tea.KeyPressMsg{Code: tea.KeyEscape})
	h.until(func() bool { return h.m.workspace.conn != nil })
	if !h.m.workspace.sidebarHidden || !h.m.workspace.focused {
		t.Fatal("F2 did not restore the hidden terminal origin")
	}
}
