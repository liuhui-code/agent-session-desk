package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestMarkdownExplicitWideCellChoosesOriginalTarget(t *testing.T) {
	a, b := "file:///synthetic/a.md", "file:///synthetic/b.md"
	for col, want := range []string{a, a, b, b} {
		t.Run(string(rune('0'+col)), func(t *testing.T) {
			h, s, opened := documentHarness(t, nil)
			g := h.m.workspaceGeometry()
			h.m.workspace.screen.Rows = []terminal.Row{{Runs: []terminal.Run{{Text: "中", Width: 2, Link: &a}, {Text: "文", Width: 2, Link: &b}}}}
			h.send(markdownClick(t, g.x+col, g.y))
			if h.m.workspace.document == nil {
				t.Fatal("wide caption not linked")
			}
			h.until(func() bool { return opened.Load() == 1 && h.m.workspace.document == nil })
			s.docMu.Lock()
			defer s.docMu.Unlock()
			if len(s.refs) != 1 || s.refs[0] != want {
				t.Fatal(s.refs, want)
			}
		})
	}
}

func TestMarkdownExplicitLinkPreservesInputAndFocusBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*workspaceState)
		mod    tea.KeyMod
		want   bool
	}{
		{"program mouse", func(w *workspaceState) { w.screen.WantsMouse = true }, tea.ModCtrl, true},
		{"copy browsing", func(w *workspaceState) { w.screen.CopyMode = true }, tea.ModCtrl, true},
		{"management", func(w *workspaceState) { w.focused = false }, tea.ModCtrl, false},
		{"copy search", func(w *workspaceState) {
			w.screen.CopyMode = true
			w.screen.CopyPrompt = &terminal.CopyPrompt{Text: "Search:"}
		}, tea.ModCtrl, false},
		{"hidden", func(w *workspaceState) { w.screen.Rows[0].Runs[0].Flags = 64 }, tea.ModCtrl, false},
		{"plain click", func(w *workspaceState) {}, 0, false},
		{"Ctrl Alt", func(w *workspaceState) {}, tea.ModCtrl | tea.ModAlt, false},
		{"active gesture", func(w *workspaceState) { w.programPointer = &workspaceProgramPointer{} }, tea.ModCtrl, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, s, opened := documentHarness(t, nil)
			h.m.workspace.screen = markdownFrame(t, "osc8-label")
			tc.change(h.m.workspace)
			g := h.m.workspaceGeometry()
			h.send(tea.MouseClickMsg{X: g.x + 1, Y: g.y, Button: tea.MouseLeft, Mod: tc.mod})
			if tc.want {
				if h.m.workspace.document == nil {
					t.Fatal("valid explicit target preempted")
				}
				h.until(func() bool { return opened.Load() == 1 && h.m.workspace.document == nil })
				h.send(tea.MouseMotionMsg{X: g.x + 2, Y: g.y, Button: tea.MouseLeft, Mod: tc.mod})
				h.send(tea.MouseReleaseMsg{X: g.x + 2, Y: g.y, Button: tea.MouseLeft, Mod: tc.mod})
				if got := directDragWrites(&s.workspaceFixture, "first"); got != "" {
					t.Fatal("document gesture leaked to terminal", got)
				}
			} else if opened.Load() != 0 || h.m.workspace.document != nil {
				t.Fatal("input guard bypassed")
			}
		})
	}
}

func TestMarkdownOnePendingOpenDoesNotSendOrDuplicateInput(t *testing.T) {
	gate := make(chan struct{})
	h, s, opened := documentHarness(t, gate)
	h.m.workspace.screen = markdownFrame(t, "osc8-label")
	g := h.m.workspaceGeometry()
	h.send(markdownClick(t, g.x+1, g.y))
	h.send(markdownClick(t, g.x+1, g.y))
	if !strings.Contains(h.m.status, "already in progress") {
		close(gate)
		t.Fatal(h.m.status)
	}
	close(gate)
	h.until(func() bool { return opened.Load() == 1 && h.m.workspace.document == nil })
	s.docMu.Lock()
	defer s.docMu.Unlock()
	if len(s.refs) != 1 {
		t.Fatal("duplicate resolution", s.refs)
	}
	if got := directDragWrites(&s.workspaceFixture, "first"); got != "" {
		t.Fatal(got)
	}
}
