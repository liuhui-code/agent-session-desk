package ui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestCopyCompletionDoesNotCoverOriginalPromptOrHideCursor(t *testing.T) {
	service := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}
	h := newWorkspaceHarness(t, service)
	h.until(func() bool { return h.m.workspace.conn != nil && h.m.workspace.pending == 0 })
	w := h.m.workspace
	g := h.m.workspaceGeometry()
	screen := terminal.Screen{Width: g.width, Height: g.height, Cursor: terminal.Cursor{X: 3, Y: g.height - 1, Visible: true}, Rows: make([]terminal.Row, g.height)}
	screen.Rows[g.height-1] = terminal.Row{Runs: []terminal.Run{{Text: "P> ORIGINAL_DRAFT", Width: 17}}}
	h.send(workspaceFrame{generation: w.generation, screen: screen})
	if h.m.View().Cursor == nil {
		t.Fatal("original prompt not initially visible")
	}
	_ = h.m.submitHostClipboard("PUBLIC_COPY", w.generation, "Copy request sent to the terminal")
	h.send(workspaceClipboardSent{token: h.m.clipboard.inflight.token})
	view := h.m.View()
	if view.Cursor == nil || !strings.Contains(view.Content, "P> ORIGINAL_DRAFT") {
		t.Fatal("successful selection copy covered the live prompt or hid its cursor")
	}
}

func TestTerminalPasteClearsCompletedCopyNotice(t *testing.T) {
	service := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}
	h := newWorkspaceHarness(t, service, Options{SidebarMode: "flat", ReadClipboard: func(context.Context) (string, error) { return "PUBLIC_PASTE", nil }})
	h.until(func() bool { return h.m.workspace.conn != nil && h.m.workspace.pending == 0 })
	h.m.status = "Copy request sent to the terminal"
	h.send(tea.KeyPressMsg{Code: 'v', Mod: tea.ModCtrl})
	if h.m.status != "" {
		t.Fatal("new native paste retained a completed copy notice", h.m.status)
	}
	h.until(func() bool { return h.m.workspace.pending == 0 })
}
