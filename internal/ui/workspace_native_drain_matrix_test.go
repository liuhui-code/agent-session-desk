package ui

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// Explicit model/worker test capabilities only; these do not claim native copy,
// mouse, scroll or resize was implemented or delivered to a PTY by this fixture.
func (c *workspaceDrainingConnection) Pointer(ctx context.Context, action string, x, y int) error {
	return c.Connection.SendText(ctx, fmt.Sprintf("fixture-pointer:%s:%d:%d", action, x, y))
}
func (c *workspaceDrainingConnection) Mouse(ctx context.Context, action, button string, mods uint8, x, y int) error {
	return c.Connection.SendText(ctx, "fixture-program-mouse")
}
func (c *workspaceDrainingConnection) EnterCopyMode(ctx context.Context) error {
	return c.Connection.SendText(ctx, "fixture-copy-mode")
}
func (c *workspaceDrainingConnection) BeginCopyDrag(ctx context.Context, ax, ay, x, y int) error {
	return c.Connection.SendText(ctx, "fixture-copy-drag")
}

func TestWorkspaceNativeDrainAllSuccessfulActionClassesHoldNavigation(t *testing.T) {
	cases := []workspaceInput{
		{kind: "text", text: "public"}, {kind: "key", text: "Tab"}, {kind: "key-event", key: terminal.KeyEvent{Identity: terminal.IdentityTab}},
		{kind: "paste", text: "public"}, {kind: "clipboard-paste", clipboard: func(context.Context) (string, error) { return "public", nil }},
		{kind: "resize", width: 80, height: 24}, {kind: "refresh"}, {kind: "scroll", x: 0, y: 0, up: true},
		{kind: "pointer", text: "down", x: 1, y: 1}, {kind: "program-mouse", text: "down", button: "left", x: 1, y: 1},
		{kind: "copy-drag", x: 1, y: 1}, {kind: "copy-mode"},
	}
	for _, action := range cases {
		t.Run(action.kind, func(t *testing.T) {
			h, s := newWorkspaceDrainHarness(t, nil, false)
			h.run(h.m.workspaceWrite(action))
			awaitWorkspaceDrain(t, h, s.probe)
			h.run(h.m.navigateWorkspace(workspaceHelp))
			if h.m.help || h.m.workspace.conn == nil || h.m.workspace.pending != 1 {
				t.Fatal("UI transitioned before original action drain")
			}
			s.probe.unblock()
			h.until(func() bool { return h.m.help && h.m.workspace.conn == nil })
		})
	}
}

func TestWorkspaceNativeDrainCloseAndQuitAwaitOriginalReceipt(t *testing.T) {
	for _, route := range []string{"close-view", "quit"} {
		t.Run(route, func(t *testing.T) {
			h, s := newWorkspaceDrainHarness(t, nil, false)
			h.send(tea.KeyPressMsg{Code: 'x', Text: "x"})
			awaitWorkspaceDrain(t, h, s.probe)
			if route == "close-view" {
				h.run(h.m.closeWorkspaceTab())
			} else {
				h.m.workspace.focused = false
				h.send(tea.KeyPressMsg{Code: 'q', Text: "q"})
			}
			if h.m.closed || len(h.m.workspace.tabs) != 2 || h.m.workspace.conn == nil {
				t.Fatal("close/quit bypassed pending native drain")
			}
			s.probe.unblock()
			if route == "quit" {
				h.until(func() bool { return h.m.closed })
			} else {
				h.until(func() bool { return len(h.m.workspace.tabs) == 1 && h.m.workspace.conn != nil && !h.m.workspace.busy })
				if len(h.m.sessions) != 2 || h.m.workspace.tabs[0].session.ID != "second" {
					t.Fatal("closing a view removed a Session or chose wrong target")
				}
			}
		})
	}
}

func TestWorkspaceNativeDrainLateResultCannotReviveDeletedSource(t *testing.T) {
	h, s := newWorkspaceDrainHarness(t, nil, true)
	h.send(tea.KeyPressMsg{Code: 'x', Text: "x"})
	awaitWorkspaceDrain(t, h, s.probe)
	old := h.m.workspace.generation
	h.m.forgetDeletedSession("first") // observed committed deletion; store itself is tested separately
	h.run(h.m.connectLiveWorkspace())
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.pending == 0 })
	w := h.m.workspace
	generation := w.generation
	if w.streamSource.ID != "second" || len(w.tabs) != 1 {
		t.Fatal("fixture failed to replace deleted source")
	}
	s.probe.unblock()
	// A callback may already be queued when its old context is cancelled.
	h.send(workspaceInputDone{generation: old})
	h.send(workspaceInputDone{generation: old, err: &workspaceNativeDrainFailure{cause: fmt.Errorf("old synthetic failure")}})
	if w.generation != generation || w.conn == nil || w.err != nil || w.pending != 0 || w.tabs[0].session.ID != "second" {
		t.Fatal("late drain changed new Session/Run authority")
	}
	if strings.Contains(directDragWrites(s.workspaceFixture, "second"), "text:x") {
		t.Fatal("old input transferred to surviving session")
	}
}

func TestWorkspaceNativeDrainPreservesPreNavigationBufferOnOriginalOpen(t *testing.T) {
	open := make(chan struct{})
	var releaseOnce sync.Once
	releaseOpen := func() { releaseOnce.Do(func() { close(open) }) }
	defer releaseOpen()
	p := &workspaceDrainProbe{release: make(chan struct{}), entered: make(chan struct{})}
	s := &workspaceDrainingFixture{workspaceFixture: &workspaceFixture{openGate: open, fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}, probe: p}
	h := newWorkspaceHarness(t, s)
	t.Cleanup(p.unblock)
	h.until(func() bool { return h.m.workspace.busy })
	p.armed.Store(true)
	h.send(tea.KeyPressMsg{Code: 'a', Text: "a"})
	if len(h.m.workspace.buffered) != 1 {
		t.Fatal("fixture did not accept original connecting input")
	}
	h.run(h.m.navigateWorkspace(workspaceHelp))
	h.send(tea.PasteMsg{Content: "rejected after navigation"})
	if len(h.m.workspace.buffered) != 1 {
		t.Fatal("navigation accepted new input into the original buffer")
	}
	releaseOpen()
	awaitWorkspaceDrain(t, h, p)
	if h.m.help || h.m.workspace.pending != 1 {
		t.Fatal("navigation dropped original buffer or skipped its native completion")
	}
	p.unblock()
	h.until(func() bool { return h.m.help && h.m.workspace.conn == nil })
	text := directDragWrites(s.workspaceFixture, "first")
	if !strings.Contains(text, "text:a") || strings.Contains(text, "paste:") {
		t.Fatal("pre-navigation input lost, retargeted or duplicated", text)
	}
}
