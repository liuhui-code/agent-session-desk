package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestMarkdownSingleRowBoundariesWithoutInventingWrapMetadata(t *testing.T) {
	for _, tc := range []struct {
		name, text               string
		x                        int
		previousFull, fill, want bool
	}{
		{"interior after full previous", "  docs/plan.md done", 7, true, false, true},
		{"quoted left after full previous", "\"docs/plan.md\" done", 7, true, false, true},
		{"Markdown after full previous", "[notes](docs/plan.md) done", 2, true, false, true},
		{"bare continuation unknown", "docs/plan.md done", 7, true, false, false},
		{"bare right edge unknown", "docs/plan.md", 7, false, true, false},
		{"quoted right edge complete", "\"docs/plan.md\"", 7, false, true, true},
		{"Markdown right edge complete", "[notes](docs/plan.md)", 2, false, true, true},
		{"missing quote at right", "\"docs/plan.md", 7, false, true, false},
		{"missing closing quote inside row", "\"docs/plan.md more text", 7, false, false, false},
		{"missing opening quote inside row", "docs/plan.md\" more text", 7, false, false, false},
		{"token suffix not separate", "prefixdocs/plan.md.more", 12, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, _, opened := documentHarness(t, nil)
			g := h.m.workspaceGeometry()
			width := g.width
			text := tc.text
			x := tc.x
			if tc.fill {
				n := width - len(text)
				text = strings.Repeat(" ", n) + text
				x += n
			}
			rows := []terminal.Row{{Runs: []terminal.Run{{Text: text, Width: ansi.StringWidth(text)}}}}
			y := 0
			if tc.previousFull {
				rows = append([]terminal.Row{{Runs: []terminal.Run{{Text: strings.Repeat("X", width), Width: width}}}}, rows...)
				y = 1
			}
			h.m.workspace.screen.Width = width
			h.m.workspace.screen.Rows = rows
			h.send(tea.MouseClickMsg{X: g.x + x, Y: g.y + y, Button: tea.MouseLeft, Mod: tea.ModCtrl})
			if tc.want {
				if h.m.workspace.document == nil {
					t.Fatal("complete bounded reference rejected")
				}
				h.until(func() bool { return opened.Load() == 1 && h.m.workspace.document == nil })
			} else if h.m.workspace.document != nil || opened.Load() != 0 {
				t.Fatal("ambiguous/truncated reference accepted")
			}
		})
	}
}

func TestMarkdownDisplayedUnicodeCellsAndRunBoundaries(t *testing.T) {
	// Prefix cells: 中[0,1], e+combining[2], space[3], emoji[4,5], space[6].
	// Path starts at 7; 设 occupies 12,13. Both halves must target one file.
	for _, col := range []int{7, 12, 13, 14, 15, 18} {
		t.Run(string(rune('A'+col)), func(t *testing.T) {
			h, s, opened := documentHarness(t, nil)
			g := h.m.workspaceGeometry()
			row := terminal.Row{Runs: []terminal.Run{{Text: "中e\u0301 👩‍💻 ", Width: 7, Flags: 2}, {Text: "docs/设计.md", Width: 12, Flags: 4}, {Text: " done", Width: 5}}}
			plain := ansi.Strip((terminal.Screen{Rows: []terminal.Row{row}}).Render(40, 1))
			if !strings.HasPrefix(plain, "中e\u0301 👩‍💻 docs/设计.md done") {
				t.Fatal("render fixture changed", plain)
			}
			h.m.workspace.screen.Rows = []terminal.Row{row}
			h.send(tea.MouseClickMsg{X: g.x + col, Y: g.y, Button: tea.MouseLeft, Mod: tea.ModCtrl})
			if h.m.workspace.document == nil {
				t.Fatal("displayed grapheme cell missed", col)
			}
			h.until(func() bool { return opened.Load() == 1 && h.m.workspace.document == nil })
			s.docMu.Lock()
			defer s.docMu.Unlock()
			if len(s.refs) != 1 || s.refs[0] != "docs/设计.md" {
				t.Fatal(s.refs)
			}
		})
	}
}

func TestMarkdownFixedFramesRespectRenderedCellsAndUnknownPreviousWrap(t *testing.T) {
	for _, tc := range []struct {
		frame string
		x, y  int
		want  string
	}{
		{"osc8-path", 1, 0, "file:///C:/synthetic/real.md"},
		{"prefix-zwj", 4, 0, "C:/synthetic/docs/plan.md"},
		{"prefix-zwj", 2, 0, ""},
		{"full-previous-hard-newline", 8, 1, ""},
	} {
		t.Run(tc.frame+string(rune('A'+tc.x)), func(t *testing.T) {
			h, s, opened := documentHarness(t, nil)
			h.m.workspace.screen = markdownFrame(t, tc.frame)
			g := h.m.workspaceGeometry()
			h.send(tea.MouseClickMsg{X: g.x + tc.x, Y: g.y + tc.y, Button: tea.MouseLeft, Mod: tea.ModCtrl})
			if tc.want != "" {
				if h.m.workspace.document == nil {
					t.Fatal("reference missed")
				}
				h.until(func() bool { return opened.Load() == 1 && h.m.workspace.document == nil })
				s.docMu.Lock()
				defer s.docMu.Unlock()
				if len(s.refs) != 1 || s.refs[0] != tc.want {
					t.Fatal(s.refs)
				}
			} else if h.m.workspace.document != nil || opened.Load() != 0 {
				t.Fatal("ambiguous native/view cell accepted")
			}
		})
	}
}
