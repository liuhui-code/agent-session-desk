package ui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/document"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestMarkdownSnapshotOwnsAndChargesLinkMetadata(t *testing.T) {
	h, _, _ := documentHarness(t, nil)
	link := "file:///synthetic/plan.md"
	s := h.m.workspace.screen
	before := screenRetentionBytes(s)
	s.Rows[0].Runs[0].Link = &link
	if screenRetentionBytes(s) < before+2*len(link) {
		t.Fatal("snapshot budget ignores retained target")
	}
	h.m.workspace.screen = s
	h.m.workspace.rememberScreen()
	cached := h.m.workspace.lastScreen()
	link = "file:///synthetic/other.md"
	if cached.Rows[0].Runs[0].Link == nil || *cached.Rows[0].Runs[0].Link != "file:///synthetic/plan.md" {
		t.Fatal("snapshot retained mutable target storage")
	}
}

func TestMarkdownCopyProjectionRejectsUnrepresentableNativeRunWidths(t *testing.T) {
	h, _, opened := documentHarness(t, nil)
	g := h.m.workspaceGeometry()
	link := "file:///synthetic/plan.md"
	row := terminal.Row{Runs: []terminal.Run{{Text: "X", Width: g.width}, {Text: "visible.md", Width: 10, Link: &link}}}
	s := terminal.Screen{Width: g.width + 10, Height: 1, CopyMode: true, Rows: []terminal.Row{row}}
	if strings.Contains(s.RenderWithCopyStyles(g.width, 1, terminal.CopyStyles{}), "visible.md") {
		t.Fatal("bad fixture: native copy renderer actually painted the target")
	}
	h.m.workspace.screen = s
	h.send(tea.MouseClickMsg{X: g.x + 2, Y: g.y, Button: tea.MouseLeft, Mod: tea.ModCtrl})
	if h.m.workspace.document != nil || opened.Load() != 0 {
		t.Fatal("copy projection hit text omitted by native-width copy rendering")
	}
}

func TestMarkdownLateResolutionDoesNotOpenAfterCopyPageChanges(t *testing.T) {
	gate := make(chan struct{})
	h, _, opened := documentHarness(t, gate)
	h.m.workspace.screen.CopyMode = true
	h.m.workspace.screen.ScrollbackOffset = 20
	g := h.m.workspaceGeometry()
	h.send(tea.MouseClickMsg{X: g.x + 6, Y: g.y, Button: tea.MouseLeft, Mod: tea.ModCtrl})
	if h.m.workspace.document == nil {
		close(gate)
		t.Fatal("no initial document intent")
	}
	h.m.workspace.screen.ScrollbackOffset = 40
	close(gate)
	h.until(func() bool { return h.m.workspace.document == nil })
	if opened.Load() != 0 {
		t.Fatal("old copy page opened after viewport changed")
	}
}

type validatedDocumentFixture struct{ *documentFixture }

func (s validatedDocumentFixture) ResolveMarkdown(ctx context.Context, target session.Session, ref string) (string, error) {
	if _, err := document.NeedsDirectory(ref); err != nil {
		return "", err
	}
	return s.documentFixture.ResolveMarkdown(ctx, target, ref)
}

func TestMarkdownExplicitInvalidTargetNeverFallsBackToVisibleFilename(t *testing.T) {
	for _, link := range []string{"", "https://example.invalid/plan.md", "file://server/share/plan.md", "file:///synthetic/program.exe"} {
		t.Run(link, func(t *testing.T) {
			h, s, opened := documentHarness(t, nil)
			h.m.service = validatedDocumentFixture{s}
			h.m.workspace.screen.Rows = []terminal.Row{{Runs: []terminal.Run{{Text: "visible.md", Width: 10, Link: &link}}}}
			g := h.m.workspaceGeometry()
			h.send(tea.MouseClickMsg{X: g.x + 2, Y: g.y, Button: tea.MouseLeft, Mod: tea.ModCtrl})
			if h.m.workspace.document != nil {
				h.until(func() bool { return h.m.workspace.document == nil })
			}
			if opened.Load() != 0 || !strings.Contains(h.m.status, "Could not open Markdown") {
				t.Fatal(opened.Load(), h.m.status)
			}
			s.docMu.Lock()
			defer s.docMu.Unlock()
			if len(s.refs) != 0 {
				t.Fatal("visible label used", s.refs)
			}
		})
	}
}
