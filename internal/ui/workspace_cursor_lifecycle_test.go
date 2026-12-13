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

func TestWorkspaceHistoryCursorRemainsHiddenAfterFreshTabConnection(t *testing.T) {
	var historical atomic.Bool
	service := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}, frame: func(v session.Session, width, height int) terminal.Screen {
		s := terminal.Screen{Width: width, Height: height, Cursor: terminal.Cursor{X: 14, Y: 8, Visible: true}, Rows: []terminal.Row{{Runs: []terminal.Run{{Text: "shell marker " + v.ID, Width: len("shell marker " + v.ID)}}}}}
		if v.ID == "first" && historical.Load() {
			s.CopyMode = true
			s.ScrollbackOffset = 9
			s.Cursor.Visible = false
			s.CopyCursor = &terminal.Cursor{X: 14, Y: 8, Visible: true}
		}
		return s
	}}
	h := newWorkspaceHarness(t, service)
	h.until(func() bool { return strings.Contains(h.m.View().Content, "shell marker first") && !h.m.workspace.busy })
	g := h.m.workspaceGeometry()
	historical.Store(true)
	h.send(tea.MouseWheelMsg{X: g.x + 3, Y: g.y + 2, Button: tea.MouseWheelUp})
	s := service.frame(sampleSessions()[0], g.width, g.height)
	h.send(workspaceFrame{generation: h.m.workspace.generation, screen: s})
	if h.m.View().Cursor != nil {
		t.Fatal("initial history cursor must be hidden")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyPgDown, Mod: tea.ModCtrl})
	h.until(func() bool {
		return !h.m.workspace.busy && h.m.workspace.conn != nil && strings.Contains(h.m.View().Content, "shell marker second")
	})
	if h.m.View().Cursor == nil {
		t.Fatal("A history policy hid B live cursor")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyPgUp, Mod: tea.ModCtrl})
	h.until(func() bool {
		return !h.m.workspace.busy && h.m.workspace.conn != nil && h.m.workspace.screen.ScrollbackOffset == 9 && strings.Contains(h.m.View().Content, "shell marker first")
	})
	if c := h.m.View().Cursor; c != nil {
		t.Fatalf("fresh A history frame invented old input caret after A-B-A: %+v", c)
	}
	service.mu.Lock()
	defer service.mu.Unlock()
	if strings.Join(service.opened, ",") != "first,second,first" {
		t.Fatalf("test did not reconnect original A: %v", service.opened)
	}
}

func TestWorkspaceCopyRoleFollowsViewAcrossReorderAndReconnect(t *testing.T) {
	service := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}, frame: func(v session.Session, width, height int) terminal.Screen {
		s := terminal.Screen{Width: width, Height: height, Cursor: terminal.Cursor{X: 7, Y: 4, Visible: true}, Rows: []terminal.Row{{Runs: []terminal.Run{{Text: "shell marker " + v.ID, Width: len("shell marker " + v.ID)}}}}}
		if v.ID == "first" {
			s.CopyMode = true
			s.ScrollbackOffset = 9
			s.Cursor.Visible = false
			s.CopyCursor = &terminal.Cursor{X: 14, Y: 8, Visible: true}
		}
		return s
	}}
	h := newWorkspaceHarness(t, service)
	h.until(func() bool { return !h.m.workspace.busy && h.m.workspace.screen.CopyMode })
	if h.m.View().Cursor != nil {
		t.Fatal("history frame alone entered copy navigation")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyUp})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	if h.m.View().Cursor == nil {
		t.Fatal("explicit copy navigation did not show its cursor")
	}
	aView := h.m.workspace.tabs[0].viewID
	h.send(tea.KeyPressMsg{Code: tea.KeyPgDown, Mod: tea.ModCtrl})
	h.until(func() bool {
		return !h.m.workspace.busy && h.m.workspace.conn != nil && strings.Contains(h.m.View().Content, "shell marker second")
	})
	h.m.moveWorkspaceTab(aView, 1)
	gate := make(chan struct{})
	defer func() {
		select {
		case <-gate:
		default:
			close(gate)
		}
	}()
	service.mu.Lock()
	service.openGate = gate
	service.mu.Unlock()
	h.send(tea.KeyPressMsg{Code: tea.KeyPgDown, Mod: tea.ModCtrl})
	if !h.m.workspace.busy || h.m.View().Cursor != nil {
		t.Fatal("connecting view used stale cursor authority")
	}
	close(gate)
	h.until(func() bool {
		return !h.m.workspace.busy && h.m.workspace.conn != nil && strings.Contains(h.m.View().Content, "shell marker first")
	})
	c := h.m.View().Cursor
	g := h.m.workspaceGeometry()
	if c == nil || c.X != g.x+14 || c.Y != g.y+8 {
		t.Fatalf("view-owned explicit copy role lost after reorder/reconnect: %+v", c)
	}
	// A new Run cannot inherit the old view's explicit navigation role.
	h.m.workspace.tabs[h.m.workspace.active].session.RunID = "replacement-run"
	if h.m.View().Cursor != nil {
		t.Fatal("copy role transferred to a different Run")
	}
}

func TestWorkspaceFreshHistoryAndLiveCursorAreDerivedFromFrame(t *testing.T) {
	h := scrollCursorHarness(t)
	g := h.m.workspaceGeometry()
	scrollCursorFrame(h, 9, false)
	h.m.workspace.screen.Cursor.Visible = true // An inconsistent legacy visible flag must not win over the viewport.
	if h.m.View().Cursor != nil {
		t.Fatal("terminal input cursor appeared outside live viewport")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyUp})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	if h.m.View().Cursor == nil {
		t.Fatal("explicit copy cursor was hidden by the terminal cursor rule")
	}
	live := terminal.Screen{Width: g.width, Height: g.height, Cursor: terminal.Cursor{X: 3, Y: 5, Visible: true}}
	h.send(workspaceFrame{generation: h.m.workspace.generation, screen: live})
	if c := h.m.View().Cursor; c == nil || c.X != g.x+3 || c.Y != g.y+5 {
		t.Fatalf("fresh live cursor not restored: %+v", c)
	}
	scrollCursorFrame(h, 9, false)
	if h.m.View().Cursor != nil {
		t.Fatal("ended copy role reappeared after live mode")
	}
}

func TestWorkspaceReopenedViewUsesFreshHistoryWithoutOldCopyRole(t *testing.T) {
	service := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}, frame: func(v session.Session, width, height int) terminal.Screen {
		s := terminal.Screen{Width: width, Height: height, Cursor: terminal.Cursor{X: 7, Y: 4, Visible: true}, Rows: []terminal.Row{{Runs: []terminal.Run{{Text: "shell marker " + v.ID, Width: len("shell marker " + v.ID)}}}}}
		if v.ID == "first" {
			s.CopyMode = true
			s.ScrollbackOffset = 9
			s.Cursor.Visible = false
			s.CopyCursor = &terminal.Cursor{X: 14, Y: 8, Visible: true}
		}
		return s
	}}
	h := newWorkspaceHarness(t, service)
	h.until(func() bool { return !h.m.workspace.busy && h.m.workspace.screen.CopyMode })
	oldView := h.m.workspace.tabs[h.m.workspace.active].viewID
	h.send(tea.KeyPressMsg{Code: tea.KeyUp})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	if h.m.View().Cursor == nil {
		t.Fatal("copy navigation did not become visible")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.send(tea.KeyPressMsg{Code: 'x', Text: "x"})
	h.until(func() bool { return len(h.m.workspace.tabs) == 1 && !h.m.workspace.busy && h.m.workspace.conn != nil })
	h.send(tea.KeyPressMsg{Code: tea.KeyUp})
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	h.until(func() bool {
		return !h.m.workspace.busy && h.m.workspace.conn != nil && h.m.workspace.screen.ScrollbackOffset == 9 && strings.Contains(h.m.View().Content, "shell marker first")
	})
	if !h.m.workspace.focused {
		h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	}
	tab := h.m.workspace.tabs[h.m.workspace.active]
	if tab.viewID == oldView || tab.session.RunID != sampleSessions()[0].RunID || h.m.View().Cursor != nil {
		t.Fatal("new view inherited old copy navigation or changed original Run")
	}
	service.mu.Lock()
	defer service.mu.Unlock()
	if len(service.starts) != 0 {
		t.Fatal("reopening a view started another Run")
	}
}
