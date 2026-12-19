package ui

import (
	"context"
	"strings"
	"testing"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestWorkspaceTitlesShareOneBackground(t *testing.T) {
	for _, theme := range []string{"dark", "light"} {
		t.Run(theme, func(t *testing.T) {
			m := NewWithOptions(context.Background(), &workspaceFixture{}, Options{Theme: theme})
			t.Cleanup(m.Close)
			m.colorProfile = colorprofile.TrueColor
			m.restyleUI()
			m.sessions = sampleSessions()
			m.sidebarMode = "grouped"
			m.sidebarDensity = "compact"
			m.workspace.conn = &workspaceStream{closed: make(chan struct{})}
			for _, tc := range []struct {
				width, height int
				focused       bool
			}{{120, 40, true}, {120, 40, false}, {63, 20, false}, {63, 40, false}} {
				m.width, m.height, m.workspace.focused = tc.width, tc.height, tc.focused
				g := m.workspaceGeometry()
				if m.workspace.terminalInputFocused() != tc.focused {
					t.Fatalf("did not arrange terminal focus=%t", tc.focused)
				}
				lines := strings.Split(m.View().Content, "\n")
				listEnd := g.listX + g.listWidth
				group := ansi.Strip(ansi.Cut(lines[g.bodyY+1], g.bodyX, listEnd))
				if !strings.Contains(group, "Workspace") {
					t.Errorf("%dx%d: Workspace did not immediately follow Sessions: %q", tc.width, tc.height, group)
				}
				titleBackground := testBackgroundAt(lines[g.bodyY], g.listX)
				if sidebarBackground := testBackgroundAt(lines[g.listY], listEnd-1); titleBackground == sidebarBackground || titleBackground == "default" {
					t.Errorf("%dx%d: Sessions band %q blends into the sidebar %q", tc.width, tc.height, titleBackground, sidebarBackground)
				}
				if g.listHeaderRows == 0 || g.headerRows == 0 ||
					!strings.Contains(ansi.Strip(lines[g.bodyY]), "Sessions") ||
					!strings.Contains(ansi.Strip(lines[g.y-g.headerRows]), "Terminal") {
					t.Errorf("missing title in %dx%d", tc.width, tc.height)
					continue
				}
				if g.listHeaderRows != 1 || g.headerRows != 1 {
					t.Errorf("%dx%d: title heights are Sessions=%d Terminal=%d, want one each", tc.width, tc.height, g.listHeaderRows, g.headerRows)
				}
				top := g.y - g.headerRows
				edge := g.x - g.paneInset
				if testBackgroundAt(lines[g.y], edge) == titleBackground {
					t.Errorf("%dx%d: terminal title blends into its content", tc.width, tc.height)
				}
				for y := top; y < g.y; y++ {
					for x := edge; x < edge+g.outerWidth; x++ {
						if actual := testBackgroundAt(lines[y], x); actual != titleBackground {
							t.Fatalf("%d columns focused=%t at (%d,%d): terminal title background %q, Sessions background %q", tc.width, tc.focused, x, y, actual, titleBackground)
						}
					}
				}
			}
		})
	}
}

func TestWorkspaceCompactTitleKeepsCachedScreenClearlyReadOnly(t *testing.T) {
	for _, tc := range []struct {
		width int
		note  string
	}{{22, "Read-only"}, {120, "Read-only last observed screen"}} {
		m := New(context.Background(), &workspaceFixture{})
		t.Cleanup(m.Close)
		m.width, m.height = tc.width, 20
		m.sessions = sampleSessions()
		w := m.workspace
		w.tabs = []workspaceTab{{session: m.sessions[0]}}
		w.active, w.focused = 0, true
		ready := m.workspaceGeometry()
		w.busy = true
		w.screen = terminal.Screen{
			Width: ready.width, Height: ready.height,
			Rows: []terminal.Row{{Runs: []terminal.Run{{Text: "cached output", Width: 13}}}},
		}
		g := m.workspaceGeometry()
		view := m.View()
		lines := strings.Split(ansi.Strip(view.Content), "\n")
		title := lines[g.y-1]
		if g != ready || !strings.Contains(title, m.sessions[0].Title) ||
			!strings.HasSuffix(strings.TrimSpace(title), tc.note) || !strings.Contains(lines[g.y], "cached output") ||
			strings.Contains(lines[g.noticeY], tc.note) || view.Cursor != nil {
			t.Errorf("%d columns: unstable or unlabeled cached view, header %q", tc.width, title)
		}
	}
}
