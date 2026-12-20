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

func TestWorkspaceLongSessionNamesStayInsideViewport(t *testing.T) {
	service := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}
	h := newWorkspaceHarness(t, service)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	name := strings.Repeat("中文👩🏽‍💻é", 40)
	h.m.sessions[0].Title = name
	h.m.workspace.tabs[0].session.Title = name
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

func TestWorkspaceSwitchChangesContentWithoutRepeatingSessionName(t *testing.T) {
	h := newWorkspaceHarness(t, directDragFixture())
	h.until(func() bool { return strings.Contains(h.m.View().Content, "shell marker first") })
	check := func(title, marker string) {
		t.Helper()
		g := h.m.workspaceGeometry()
		lines := strings.Split(ansi.Strip(h.m.View().Content), "\n")
		if strings.TrimSpace(lines[g.noticeY]) != "Terminal" ||
			!strings.Contains(ansi.Cut(lines[g.y], g.x, h.m.width), marker) ||
			strings.Count(strings.Join(lines, "\n"), title) != 1 {
			t.Fatal("the session name belongs in the sidebar, with native content beside it")
		}
	}
	check("开发", "shell marker first")
	h.send(tea.KeyPressMsg{Code: tea.KeyPgDown, Mod: tea.ModCtrl})
	h.until(func() bool { return strings.Contains(h.m.View().Content, "shell marker second") })
	check("评审", "shell marker second")
}
