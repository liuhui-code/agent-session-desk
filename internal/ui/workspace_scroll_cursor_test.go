package ui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func scrollCursorHarness(t *testing.T) *workspaceHarness {
	t.Helper()
	service := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}
	h := newWorkspaceHarness(t, service)
	h.until(func() bool { return strings.Contains(h.m.View().Content, "shell marker first") })
	return h
}
func scrollCursorFrame(h *workspaceHarness, offset uint64, selection bool) {
	w := h.m.workspace
	g := h.m.workspaceGeometry()
	s := terminal.Screen{Width: g.width, Height: g.height, CopyMode: true, ScrollbackOffset: offset, Cursor: terminal.Cursor{X: 14, Y: g.height - 1, Visible: false}, CopyCursor: &terminal.Cursor{X: 14, Y: g.height - 1, Visible: true}}
	if selection {
		s.Selection = &terminal.Selection{StartRow: 1, StartCol: 1, EndRow: 2, EndCol: 2}
	}
	h.send(workspaceFrame{generation: w.generation, screen: s})
}
func TestWorkspaceWheelHistoryDoesNotLeaveInputCaretOnOldRow(t *testing.T) {
	h := scrollCursorHarness(t)
	g := h.m.workspaceGeometry()
	h.send(tea.MouseWheelMsg{X: g.x + 3, Y: g.y + 2, Button: tea.MouseWheelUp})
	for _, offset := range []uint64{3, 6, 9, 6, 3} {
		scrollCursorFrame(h, offset, false)
		if c := h.m.View().Cursor; c != nil {
			t.Fatalf("history offset %d left old input caret at %+v", offset, c)
		}
	}
	live := terminal.Screen{Width: g.width, Height: g.height, Cursor: terminal.Cursor{X: 24, Y: g.height - 1, Visible: true}}
	h.send(workspaceFrame{generation: h.m.workspace.generation, screen: live})
	if c := h.m.View().Cursor; c == nil || c.X != g.x+24 || c.Y != g.y+g.height-1 {
		t.Fatalf("live input caret not restored: %+v", c)
	}
}
func TestWorkspaceExplicitHistoryInteractionRetainsNativeCopyCaret(t *testing.T) {
	for _, kind := range []string{"key-event", "copy-mode", "pointer", "selection"} {
		t.Run(kind, func(t *testing.T) {
			h := scrollCursorHarness(t)
			g := h.m.workspaceGeometry()
			h.send(tea.MouseWheelMsg{X: g.x + 3, Y: g.y + 2, Button: tea.MouseWheelUp})
			scrollCursorFrame(h, 6, kind == "selection")
			if kind != "selection" {
				h.run(h.m.workspaceWrite(workspaceInput{kind: kind, key: terminal.KeyEvent{Key: "Up"}, text: "down", x: 2, y: 2}))
			}
			if c := h.m.View().Cursor; c == nil || c.X != g.x+14 || c.Y != g.y+g.height-1 {
				t.Fatalf("explicit copy caret hidden: %+v", c)
			}
		})
	}
}
func TestWorkspaceFreshHistoryConnectionDoesNotInventCopyNavigation(t *testing.T) {
	h := scrollCursorHarness(t)
	g := h.m.workspaceGeometry()
	h.send(tea.MouseWheelMsg{X: g.x + 3, Y: g.y + 2, Button: tea.MouseWheelUp})
	scrollCursorFrame(h, 3, false)
	h.m.workspace.disconnect()
	// A new connection uses its fresh terminal frame. A native copy cursor
	// alone is not a request to enter explicit copy navigation. No input replays.
	h.m.workspace.conn = &workspaceStream{closed: make(chan struct{})}
	scrollCursorFrame(h, 3, false)
	if h.m.View().Cursor != nil {
		t.Fatal("fresh history connection invented copy navigation")
	}
}

func TestWorkspaceRefusedWheelDoesNotChangeHistoryCursor(t *testing.T) {
	h := scrollCursorHarness(t)
	g := h.m.workspaceGeometry()
	scrollCursorFrame(h, 6, false)
	h.send(tea.KeyPressMsg{Code: tea.KeyUp})
	// Keep this assertion above the queue-error footer; footer occlusion has its
	// own cursor contract and must not be mistaken for changing wheel intent.
	h.m.workspace.screen.CopyCursor.Y = 2
	if h.m.View().Cursor == nil {
		t.Fatal("test cursor was not visible before refusal")
	}
	original := h.m.workspace.inputs
	h.m.workspace.inputs = make(chan workspaceInput)
	h.send(tea.MouseWheelMsg{X: g.x + 3, Y: g.y + 2, Button: tea.MouseWheelUp})
	h.m.workspace.inputs = original
	if h.m.View().Cursor == nil {
		t.Fatal("refused wheel changed history cursor policy")
	}
}

func TestWorkspaceResizeAndRefreshKeepWheelBrowseCursorHidden(t *testing.T) {
	h := scrollCursorHarness(t)
	g := h.m.workspaceGeometry()
	h.send(tea.MouseWheelMsg{X: g.x + 3, Y: g.y + 2, Button: tea.MouseWheelUp})
	scrollCursorFrame(h, 6, false)
	for _, kind := range []string{"resize", "refresh"} {
		h.run(h.m.workspaceWrite(workspaceInput{kind: kind, width: g.width, height: g.height}))
		if h.m.View().Cursor != nil {
			t.Fatalf("%s restored old history caret", kind)
		}
	}
}

func TestWorkspaceWheelBrowseKeepsNativeSearchPromptCursor(t *testing.T) {
	h := scrollCursorHarness(t)
	g := h.m.workspaceGeometry()
	h.send(tea.MouseWheelMsg{X: g.x + 3, Y: g.y + 2, Button: tea.MouseWheelUp})
	scrollCursorFrame(h, 6, false)
	screen := h.m.workspace.screen
	screen.Status = "(search) fixture"
	screen.CopyPrompt = &terminal.CopyPrompt{Text: screen.Status, LabelBytes: len("(search) "), CursorBytes: len(screen.Status)}
	h.send(workspaceFrame{generation: h.m.workspace.generation, screen: screen})
	if h.m.View().Cursor == nil {
		t.Fatal("wheel browse policy hid the active search prompt")
	}
}
