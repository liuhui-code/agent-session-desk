package ui

import (
	"context"
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestMarkdownCtrlHoverUnderlinesOnlyResolvedLinkAndClears(t *testing.T) {
	h, s, opened := documentHarness(t, nil)
	g := h.m.workspaceGeometry()
	x := g.x + ansi.StringWidth("中文 docs/")
	before := h.m.View().Content
	var decoder uv.EventDecoder
	raw := fmt.Sprintf("\x1b[<51;%d;%dM", x+1, g.y+1)
	n, event := decoder.Decode([]byte(raw))
	decoded, ok := event.(uv.MouseMotionEvent)
	if !ok || n != len(raw) || decoded.Mod != uv.ModCtrl || decoded.Button != uv.MouseNone {
		t.Fatalf("SGR Ctrl hover decoded as %T %+v", event, event)
	}
	motion := tea.MouseMotionMsg(decoded)
	_, cmd := h.m.Update(motion)
	if cmd == nil {
		t.Fatal("Ctrl hover did not resolve the visible Markdown link")
	}
	h.send(cmd())
	view := h.m.View().Content
	if view == before || ansi.Strip(view) != ansi.Strip(before) || !strings.Contains(view, "\x1b[4mdocs/plan.md") {
		t.Fatalf("Ctrl hover did not underline only the rendered link: %q", strings.Split(view, "\n")[g.y])
	}
	if opened.Load() != 0 || directDragWrites(&s.workspaceFixture, "first") != "" {
		t.Fatal("hover opened an editor or sent terminal input")
	}
	_, cmd = h.m.Update(motion)
	if cmd != nil || h.m.View().Content != view {
		t.Fatal("movement inside the same link re-resolved it or changed the view")
	}
	motion.Mod = 0
	h.send(motion)
	if h.m.View().Content != before {
		t.Fatal("releasing Ctrl while moving retained the link decoration")
	}
}

type relocatingDocumentFixture struct {
	*documentFixture
	path string
}

func (s *relocatingDocumentFixture) ResolveMarkdown(ctx context.Context, target session.Session, ref string) (string, error) {
	if _, err := s.documentFixture.ResolveMarkdown(ctx, target, ref); err != nil {
		return "", err
	}
	return s.path, nil
}

func TestMarkdownCtrlClickResolvesAgainAfterHover(t *testing.T) {
	h, s, _ := documentHarness(t, nil)
	relocating := &relocatingDocumentFixture{s, "/original/plan.md"}
	h.m.service = relocating
	opened := make(chan string, 1)
	h.m.openDocument = func(_ context.Context, path string) error { opened <- path; return nil }
	g := h.m.workspaceGeometry()
	x := g.x + ansi.StringWidth("中文 docs/")
	_, cmd := h.m.Update(tea.MouseMotionMsg{X: x, Y: g.y, Button: tea.MouseNone, Mod: tea.ModCtrl})
	if cmd == nil {
		t.Fatal("missing hover resolution")
	}
	h.send(cmd())
	relocating.path = "/after-cd/plan.md"
	h.send(tea.MouseClickMsg{X: x, Y: g.y, Button: tea.MouseLeft, Mod: tea.ModCtrl})
	h.until(func() bool { return len(opened) == 1 && h.m.workspace.document == nil })
	if path := <-opened; path != relocating.path {
		t.Fatalf("opened stale hover path %q", path)
	}
	s.docMu.Lock()
	defer s.docMu.Unlock()
	if len(s.refs) != 2 || s.refs[0] != "docs/plan.md" || s.refs[1] != s.refs[0] || !sameStopTarget(s.targets[0], s.targets[1]) {
		t.Fatalf("hover and click resolved different references: %v", s.refs)
	}
}

func TestMarkdownCtrlHoverSurvivesOnlyTheSameVisibleTarget(t *testing.T) {
	h, _, _ := documentHarness(t, nil)
	w, g := h.m.workspace, h.m.workspaceGeometry()
	ref := "file:///C:/fixture/plan.md"
	screen := terminal.Screen{Width: g.width, Height: g.height, Rows: []terminal.Row{{Runs: []terminal.Run{
		{Text: "前文 ", Width: 5},
		{Text: "链", Width: 2, Foreground: "idx:2", Link: &ref},
		{Text: "接", Width: 2, Background: "idx:4", Link: &ref},
		{Text: " 后文", Width: 5},
	}}}}
	h.send(workspaceFrame{generation: w.generation, screen: screen})
	x := g.x + 6 // The second display cell of the linked wide grapheme.
	_, cmd := h.m.Update(tea.MouseMotionMsg{X: x, Y: g.y, Button: tea.MouseNone, Mod: tea.ModCtrl})
	if cmd == nil {
		t.Fatal("explicit wide-cell hover not recognized")
	}
	h.send(cmd())
	if span := h.m.documentUnderline(); span != (documentRange{row: 0, start: 5, end: 9}) {
		t.Fatalf("wrong link cells: %+v", span)
	}
	before := ansi.Strip(h.m.View().Content)
	h.send(tea.KeyReleaseMsg{Code: tea.KeyLeftCtrl})
	if h.m.documentUnderline() != (documentRange{}) || ansi.Strip(h.m.View().Content) != before {
		t.Fatal("modifier release changed the underlying row")
	}
	_, cmd = h.m.Update(tea.KeyPressMsg{Code: tea.KeyLeftCtrl})
	if cmd == nil {
		t.Fatal("explicit Ctrl press did not recheck the stationary pointer")
	}
	h.send(cmd())
	if h.m.documentUnderline() == (documentRange{}) {
		t.Fatal("explicit Ctrl press did not restore underline")
	}
	changed := terminal.Screen{Width: g.width, Height: g.height, Rows: []terminal.Row{{Runs: []terminal.Run{{Text: "unrelated output", Width: 16}}}}}
	h.send(workspaceFrame{generation: w.generation, screen: changed})
	if h.m.documentUnderline() != (documentRange{}) {
		t.Fatal("new content inherited old hyperlink decoration")
	}
}

func TestMarkdownCtrlHoverCannotFollowLateResolutionAcrossViews(t *testing.T) {
	h, _, _ := documentHarness(t, nil)
	g := h.m.workspaceGeometry()
	_, cmd := h.m.Update(tea.MouseMotionMsg{X: g.x + 6, Y: g.y, Button: tea.MouseNone, Mod: tea.ModCtrl})
	if cmd == nil {
		t.Fatal("Ctrl hover did not schedule a resolution")
	}
	result := cmd()
	h.run(h.m.activateWorkspace(1))
	h.until(func() bool { return h.m.workspace.active == 1 && h.m.workspace.conn != nil && !h.m.workspace.busy })
	before := h.m.View().Content
	h.send(result)
	if h.m.View().Content != before {
		t.Fatal("stale hover decorated the new terminal view")
	}
}
