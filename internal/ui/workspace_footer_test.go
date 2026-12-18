package ui

import (
	"context"
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func TestWorkspaceLongActiveTitlesStayInsideViewport(t *testing.T) {
	service := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}
	h := newWorkspaceHarness(t, service)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	h.m.workspace.tabs[0].session.Title = strings.Repeat("中文👩🏽‍💻é", 40)
	for _, width := range []int{1, 10, 22, 27, 49, 50, 63, 69, 70, 80, 100, 101, 120, 160} {
		for _, focused := range []bool{false, true} {
			h.m.width, h.m.height = width, 32
			h.m.workspace.focused = focused
			view := h.m.View()
			lines := strings.Split(view.Content, "\n")
			if len(lines) != 32 || !utf8.ValidString(view.Content) {
				t.Fatalf("%d focused=%t invalid frame", width, focused)
			}
			for _, line := range lines {
				if lipgloss.Width(line) != width {
					t.Fatalf("%d focused=%t row overflow", width, focused)
				}
			}
		}
	}
}

func TestWorkspaceTerminalHeadingShowsTheActiveSession(t *testing.T) {
	h := newWorkspaceHarness(t, directDragFixture())
	h.until(func() bool { return strings.Contains(h.m.View().Content, "shell marker first") })
	check := func(title string) {
		g := h.m.workspaceGeometry()
		lines := strings.Split(ansi.Strip(h.m.View().Content), "\n")
		bottom := lines[len(lines)-1]
		if strings.Contains(bottom, title) || strings.Contains(bottom, "Alt+J/K") ||
			!strings.Contains(ansi.Cut(lines[g.bodyY], g.x, h.m.width), title) {
			t.Fatal("terminal title or shortcut is in the wrong region")
		}
	}
	check("开发")
	h.send(tea.KeyPressMsg{Code: tea.KeyPgDown, Mod: tea.ModCtrl})
	h.until(func() bool { return strings.Contains(h.m.View().Content, "shell marker second") })
	check("评审")
}
