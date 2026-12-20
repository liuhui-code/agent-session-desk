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

func TestWorkspaceCopyPointerDoesNotShowEditableCaret(t *testing.T) {
	for _, history := range []bool{false, true} {
		name := "drag on live page"
		if history {
			name = "click in history"
		}
		t.Run(name, func(t *testing.T) {
			h, s := newDirectDragHarness(t)
			w, g := h.m.workspace, h.m.workspaceGeometry()
			live := w.screen
			live.Cursor = terminal.Cursor{X: 5, Y: 0, Visible: true}
			h.send(workspaceFrame{generation: w.generation, screen: live})
			if history {
				scrollCursorFrame(h, 6, false)
				h.send(tea.KeyPressMsg{Code: tea.KeyUp}) // Start with explicit keyboard copy navigation.
			}
			h.send(tea.MouseClickMsg{X: g.x + 3, Y: g.y, Button: tea.MouseLeft})
			if !history {
				h.send(tea.MouseMotionMsg{X: g.x + 8, Y: g.y, Button: tea.MouseLeft})
			}
			selected := live
			selected.CopyMode = true
			selected.CopyCursor = &terminal.Cursor{X: 8, Y: 0, Visible: true}
			if !history {
				selected.Selection = &terminal.Selection{StartCol: 3, EndCol: 8}
			} else {
				selected.ScrollbackOffset = 6
				selected.CopyCursor.X = 3
			}
			h.send(workspaceFrame{generation: w.generation, screen: selected})
			h.send(tea.MouseReleaseMsg{X: g.x + selected.CopyCursor.X, Y: g.y, Button: tea.MouseLeft})
			h.until(func() bool { return w.pending == 0 })
			if got := directDragWrites(s, "first"); !strings.Contains(got, "pointer:up") {
				t.Fatalf("selection gesture did not reach the terminal: %q", got)
			}
			view, footer := h.m.View(), h.m.workspaceFooter(g)
			if view.Cursor != nil || strings.TrimSpace(footer.mode) != "Copy mode" {
				t.Fatalf("pointer selection appeared editable: cursor=%+v mode=%q", view.Cursor, footer.mode)
			}
			h.send(tea.KeyPressMsg{Code: 'z', Text: "z"})
			if h.m.View().Cursor != nil {
				t.Fatal("ordinary text turned a selection endpoint into an input caret")
			}
			h.send(tea.KeyPressMsg{Code: tea.KeyEscape})
			h.until(func() bool { return w.pending == 0 })
			h.send(workspaceFrame{generation: w.generation, screen: live})
			if c := h.m.View().Cursor; c == nil || c.X != g.x+5 || c.Y != g.y || strings.TrimSpace(h.m.workspaceFooter(g).mode) != "Terminal" {
				t.Fatalf("live frame did not restore the original caret and mode: %+v", c)
			}
		})
	}
}
func TestWorkspaceExplicitHistoryInteractionRetainsNativeCopyCaret(t *testing.T) {
	for _, kind := range []string{"key-event", "copy-mode"} {
		t.Run(kind, func(t *testing.T) {
			h := scrollCursorHarness(t)
			g := h.m.workspaceGeometry()
			h.send(tea.MouseWheelMsg{X: g.x + 3, Y: g.y + 2, Button: tea.MouseWheelUp})
			scrollCursorFrame(h, 6, true)
			h.run(h.m.workspaceWrite(workspaceInput{kind: kind, key: terminal.KeyEvent{Identity: terminal.IdentityUp}}))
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
