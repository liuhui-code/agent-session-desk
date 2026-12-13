package ui

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type cursorFenceConnection struct {
	terminal.Connection
	synchronized atomic.Bool
}

func (c *cursorFenceConnection) FrameSynchronized(terminal.FrameIdentity) bool {
	return c.synchronized.Load()
}

func TestWorkspaceCursorFenceKeepsCopyRoleUntilLiveFrameIsApplied(t *testing.T) {
	h := scrollCursorHarness(t)
	fence := &cursorFenceConnection{Connection: h.m.workspace.conn}
	h.m.workspace.conn = fence
	scrollCursorFrame(h, 9, false)
	h.send(tea.KeyPressMsg{Code: tea.KeyUp})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	if h.m.View().Cursor == nil {
		t.Fatal("explicit copy navigation was not active")
	}
	g := h.m.workspaceGeometry()
	live := terminal.Screen{Width: g.width, Height: g.height, Cursor: terminal.Cursor{X: 3, Y: 5, Visible: true}}
	h.send(workspaceFrame{generation: h.m.workspace.generation, screen: live})
	scrollCursorFrame(h, 9, false)
	if h.m.View().Cursor == nil {
		t.Fatal("unapplied live frame cleared explicit copy navigation")
	}
	fence.synchronized.Store(true)
	h.send(workspaceFrame{generation: h.m.workspace.generation, screen: live})
	if c := h.m.View().Cursor; c == nil || c.X != g.x+3 || c.Y != g.y+5 {
		t.Fatalf("applied live cursor not rendered: %+v", c)
	}
	scrollCursorFrame(h, 9, false)
	if h.m.View().Cursor != nil {
		t.Fatal("ended copy role resurrected in a later history frame")
	}
}

func TestWorkspaceCursorFenceDiscardsOldGenerationWithoutChangingOtherView(t *testing.T) {
	service := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}, frame: func(v session.Session, width, height int) terminal.Screen {
		return terminal.Screen{Width: width, Height: height, CopyMode: true, ScrollbackOffset: 9, CopyCursor: &terminal.Cursor{X: 14, Y: 8, Visible: true}, Rows: []terminal.Row{{Runs: []terminal.Run{{Text: "shell marker " + v.ID, Width: len("shell marker " + v.ID)}}}}}
	}}
	h := newWorkspaceHarness(t, service)
	h.until(func() bool {
		return !h.m.workspace.busy && h.m.workspace.conn != nil && strings.Contains(h.m.View().Content, "shell marker first")
	})
	h.send(tea.KeyPressMsg{Code: tea.KeyUp})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	oldGeneration := h.m.workspace.generation
	h.send(tea.KeyPressMsg{Code: tea.KeyPgDown, Mod: tea.ModCtrl})
	h.until(func() bool {
		return !h.m.workspace.busy && h.m.workspace.conn != nil && strings.Contains(h.m.View().Content, "shell marker second")
	})
	g := h.m.workspaceGeometry()
	stale := terminal.Screen{Width: g.width, Height: g.height, Cursor: terminal.Cursor{X: 3, Y: 5, Visible: true}}
	h.send(workspaceFrame{generation: oldGeneration, screen: stale})
	if h.m.View().Cursor != nil {
		t.Fatal("old A live frame changed B history cursor")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyUp})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	h.send(workspaceFrame{generation: oldGeneration, screen: stale})
	if h.m.View().Cursor == nil {
		t.Fatal("old A live frame cleared B explicit copy navigation")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyPgUp, Mod: tea.ModCtrl})
	h.until(func() bool {
		return !h.m.workspace.busy && h.m.workspace.conn != nil && strings.Contains(h.m.View().Content, "shell marker first")
	})
	if h.m.View().Cursor == nil {
		t.Fatal("B activity cleared A view-owned copy navigation")
	}
}
