package ui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type quoteWorkspaceFixture struct {
	workspaceFixture
	syncReady *bool
}
type quoteWorkspaceStream struct {
	*workspaceStream
	syncReady *bool
}

func (s *quoteWorkspaceFixture) OpenTerminal(ctx context.Context, target session.Session, width, height int) (terminal.Connection, error) {
	c, e := s.workspaceFixture.OpenTerminal(ctx, target, width, height)
	if e != nil {
		return nil, e
	}
	return &quoteWorkspaceStream{c.(*workspaceStream), s.syncReady}, nil
}
func (s *quoteWorkspaceStream) FrameSynchronized(terminal.FrameIdentity) bool {
	return s.syncReady == nil || *s.syncReady
}
func (s *quoteWorkspaceStream) SelectionQuoteAvailable() bool { return true }
func (s *quoteWorkspaceStream) RequestSelectionQuote(ctx context.Context, _ terminal.FrameIdentity) (uint64, error) {
	return 7, s.record(ctx, "selection-request")
}
func selectionQuoteHarness(t *testing.T) (*workspaceHarness, *quoteWorkspaceFixture) {
	s := &quoteWorkspaceFixture{workspaceFixture: workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}}
	s.frame = func(v session.Session, w, h int) terminal.Screen {
		return terminal.Screen{Width: w, Height: h, CopyMode: true, Selection: &terminal.Selection{StartRow: 0, EndRow: 0, StartCol: 0, EndCol: 3, Mode: "char"}, Rows: []terminal.Row{{Runs: []terminal.Run{{Text: "public selected " + v.ID, Width: 24}}}}}
	}
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.pending == 0 })
	return h, s
}
func TestSelectionQuoteRightClickOpensMenuAndCancelConsumesInput(t *testing.T) {
	h, s := selectionQuoteHarness(t)
	g := h.m.workspaceGeometry()
	h.send(tea.MouseClickMsg{Button: tea.MouseRight, X: g.x + 2, Y: g.y})
	if !strings.Contains(h.m.View().Content, "Add to chat") {
		t.Fatal("right-click selection did not open Add to chat")
	}
	h.send(tea.PasteMsg{Content: "must not reach terminal"})
	h.send(tea.KeyPressMsg{Code: tea.KeyEscape})
	if strings.Contains(h.m.View().Content, "Add to chat") {
		t.Fatal("Esc left context menu open")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.streams {
		c.mu.Lock()
		if len(c.writes) != 0 {
			t.Error("menu leaked input", c.writes)
		}
		c.mu.Unlock()
	}
}

func TestSelectionQuoteMenuAppearsDuringFrameSyncButCannotWriteYet(t *testing.T) {
	h, s := selectionQuoteHarness(t)
	ready := false
	h.m.workspace.conn.(*quoteWorkspaceStream).syncReady = &ready
	g := h.m.workspaceGeometry()
	h.send(tea.MouseClickMsg{Button: tea.MouseRight, X: g.x + 2, Y: g.y})
	if h.m.workspace.quote == nil {
		t.Fatal("right-click during frame sync silently lost the menu")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	if len(quoteWrites(s)) != 0 || h.m.workspace.quote.busy {
		t.Fatal("unsynchronized menu wrote terminal input")
	}
	ready = true
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	h.until(func() bool { return h.m.workspace.quote.requestID == 7 })
	if got := quoteWrites(s); len(got) != 1 || got[0] != "selection-request" {
		t.Fatal("ready menu did not use original writer", got)
	}
}
