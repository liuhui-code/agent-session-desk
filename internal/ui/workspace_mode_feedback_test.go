package ui

import (
	"context"
	"strings"
	"testing"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestWorkspaceModeUsesLastRowAndLeavesTopToContent(t *testing.T) {
	for _, theme := range []string{"dark", "light"} {
		t.Run(theme, func(t *testing.T) {
			m := NewWithOptions(context.Background(), &workspaceFixture{}, Options{Theme: theme})
			t.Cleanup(m.Close)
			m.colorProfile = colorprofile.TrueColor
			m.restyleUI()
			m.sessions = sampleSessions()
			m.sidebarMode, m.sidebarDensity = "grouped", "compact"
			w := m.workspace
			w.tabs = []workspaceTab{{session: m.sessions[0]}}
			w.active = 0
			w.conn = &workspaceStream{closed: make(chan struct{})}
			for _, tc := range []struct {
				width, height int
				focused       bool
				mode          string
			}{{120, 40, true, "Terminal"}, {120, 40, false, "Navigation"}, {63, 20, false, "Navigation"}} {
				m.width, m.height, w.focused = tc.width, tc.height, tc.focused
				g := m.workspaceGeometry()
				w.screen = terminal.Screen{
					Width: g.width, Height: g.height,
					Rows: []terminal.Row{{Runs: []terminal.Run{{Text: "native first row", Width: 16}}}},
				}
				lines := strings.Split(m.View().Content, "\n")
				plain := ansi.Strip(strings.Join(lines, "\n"))
				if strings.Contains(plain, "Sessions") || !strings.Contains(ansi.Strip(lines[g.bodyY]), "WORKSPACE") ||
					!strings.Contains(ansi.Strip(lines[g.y]), "native first row") || g.listY != g.bodyY ||
					(g.left > 0 && g.y != g.bodyY) {
					t.Errorf("%dx%d still begins with workspace title chrome", tc.width, tc.height)
				}
				bottom := lines[len(lines)-1]
				if g.noticeY != tc.height-1 || strings.TrimSpace(ansi.Strip(bottom)) != tc.mode {
					t.Errorf("%dx%d: bottom row %q does not indicate %s", tc.width, tc.height, bottom, tc.mode)
				}
				if !tc.focused && testBackgroundAt(bottom, g.bodyX+1) == testBackgroundAt(bottom, g.bodyX+20) {
					t.Errorf("%dx%d: navigation needs a visible badge", tc.width, tc.height)
				}
			}
		})
	}
}

func TestWorkspaceCachedScreenKeepsReadOnlyLabelOutsideNativeRows(t *testing.T) {
	for _, tc := range []struct {
		width      int
		note, mode string
	}{{22, "Read-only", "Term"}, {120, "Read-only last observed screen", "Terminal"}} {
		m := New(context.Background(), &workspaceFixture{})
		t.Cleanup(m.Close)
		m.width, m.height = tc.width, 20
		m.sessions = sampleSessions()
		w := m.workspace
		w.tabs = []workspaceTab{{session: m.sessions[0]}}
		w.active, w.focused = 0, true
		ready := m.workspaceGeometry()
		w.busy = true
		rows := make([]terminal.Row, ready.height)
		rows[0] = terminal.Row{Runs: []terminal.Run{{Text: "cached first", Width: 12}}}
		rows[len(rows)-1] = terminal.Row{Runs: []terminal.Run{{Text: "cached last", Width: 11}}}
		w.screen = terminal.Screen{Width: ready.width, Height: ready.height, Rows: rows}
		g := m.workspaceGeometry()
		view := m.View()
		lines := strings.Split(ansi.Strip(view.Content), "\n")
		if g != ready || strings.TrimSpace(lines[g.y-1]) != tc.note ||
			!strings.Contains(lines[g.y], "cached first") || !strings.Contains(lines[g.y+g.height-1], "cached last") ||
			strings.TrimSpace(lines[g.noticeY]) != tc.mode || view.Cursor != nil {
			t.Errorf("%d columns: unstable or unlabeled cached view", tc.width)
		}
	}
}
