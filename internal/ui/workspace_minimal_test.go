package ui

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestWorkspaceHeadingAndFooterBoundTheNativeContent(t *testing.T) {
	h := newWorkspaceHarness(t, &workspaceFixture{fakeService: directDragFixture().fakeService})
	h.until(func() bool { return strings.Contains(h.m.View().Content, "shell marker") })
	view := ansi.Strip(h.m.View().Content)
	for _, unwanted := range []string{"Agent Session Desk", "╭", "Terminal Input", "Ctrl+PgUp"} {
		if strings.Contains(view, unwanted) {
			t.Fatalf("unrequested chrome remains: %q", unwanted)
		}
	}
	g := h.m.workspaceGeometry()
	if strings.Count(view, h.m.workspace.tabs[0].session.Title) != 2 {
		t.Fatal("active session lacks a sidebar row and a terminal heading")
	}
	if g.y != g.bodyY+g.headerRows || g.y+g.height != h.m.height-g.footerRows || g.width != g.outerWidth-2*g.paneInset {
		t.Fatalf("terminal content did not fit between reserved chrome: %+v", g)
	}
	if h.m.View().Cursor == nil || h.m.View().Cursor.Y != g.y {
		t.Fatal("native cursor did not follow borderless content")
	}
}

func TestFooterKeepsLastNativeRowAndCursorVisibleWhileShowingFeedback(t *testing.T) {
	h := newWorkspaceHarness(t, &workspaceFixture{fakeService: directDragFixture().fakeService})
	h.until(func() bool { return strings.Contains(h.m.View().Content, "shell marker") })
	w := h.m.workspace
	w.screen.Rows = make([]terminal.Row, h.m.workspaceGeometry().height)
	w.screen.Rows[h.m.workspaceGeometry().height-1] = terminal.Row{Runs: []terminal.Run{{Text: "LAST_ROW", Width: 8}}}
	w.screen.Cursor.Y = h.m.workspaceGeometry().height - 1
	h.m.status = "Save failed"
	h.send(tea.MouseMotionMsg{X: h.m.width - 1, Y: h.m.height - 1, Button: tea.MouseNone})
	if !strings.Contains(h.m.View().Content, "LAST_ROW") || h.m.View().Cursor == nil {
		t.Fatal("status footer covered last native row or cursor")
	}
	h.m.status = ""
	h.send(tea.MouseMotionMsg{X: h.m.width - 1, Y: h.m.height - 2, Button: tea.MouseNone})
	if !strings.Contains(h.m.View().Content, "LAST_ROW") || h.m.View().Cursor == nil || h.m.View().Cursor.Y != h.m.height-h.m.workspaceGeometry().footerRows-1 {
		t.Fatal("leave did not restore original output/cursor")
	}
	h.m.status = "Save failed"
	if !strings.Contains(h.m.View().Content, h.m.status) {
		t.Fatal("critical feedback was hidden with ordinary hints")
	}
}

func TestQuietFooterConsumesItsMouseSurfaceButPreservesNativeDragRelease(t *testing.T) {
	h, s := newProgramMouseHarness(t)
	g := h.m.workspaceGeometry()
	h.m.status = "Save failed"
	h.send(tea.MouseMotionMsg{X: g.x + 3, Y: h.m.height - 1, Button: tea.MouseNone})
	h.send(tea.MouseClickMsg{X: g.x + 3, Y: h.m.height - 1, Button: tea.MouseLeft})
	h.send(tea.MouseReleaseMsg{X: g.x + 3, Y: h.m.height - 1, Button: tea.MouseLeft})
	h.send(tea.MouseWheelMsg{X: g.x + 3, Y: h.m.height - 1, Button: tea.MouseWheelDown})
	if got := directDragWrites(s, "first"); got != "" {
		t.Fatalf("overlay leaked mouse events: %q", got)
	}
	last := g.y + g.height - 1
	h.send(tea.MouseClickMsg{X: g.x + 3, Y: last, Button: tea.MouseLeft})
	h.send(tea.MouseMotionMsg{X: g.x + 4, Y: h.m.height - 1, Button: tea.MouseLeft})
	h.send(tea.MouseReleaseMsg{X: g.x + 4, Y: h.m.height - 1, Button: tea.MouseLeft})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	if got := directDragWrites(s, "first"); got != fmt.Sprintf("pointer:down,3,%d;pointer:drag,4,%d;pointer:up,4,%d", g.height-1, g.height-1, g.height-1) {
		t.Fatalf("bottom edge stole a native drag/release: %q", got)
	}
}

func TestFooterHoverDoesNotResizeOrWriteAndTypingKeepsShortcuts(t *testing.T) {
	h := newWorkspaceHarness(t, &workspaceFixture{fakeService: directDragFixture().fakeService})
	h.until(func() bool { return strings.Contains(h.m.View().Content, "shell marker") && h.m.workspace.pending == 0 })
	g := h.m.workspaceGeometry()
	stream := h.m.workspace.conn.(*workspaceStream)
	readWrites := func() []string {
		stream.mu.Lock()
		defer stream.mu.Unlock()
		return append([]string(nil), stream.writes...)
	}
	before := readWrites()
	h.send(tea.MouseMotionMsg{X: g.x + 1, Y: h.m.height - 1, Button: tea.MouseNone})
	if !strings.Contains(ansi.Strip(h.m.View().Content), "F6 Navigate") {
		t.Fatal("bottom-edge hover removed shortcut help")
	}
	if h.m.workspaceGeometry() != g || !reflect.DeepEqual(readWrites(), before) {
		t.Fatal("revealing the footer resized or wrote to the terminal")
	}
	h.send(tea.MouseMotionMsg{X: g.x + 1, Y: h.m.height - 2, Button: tea.MouseNone})
	if !strings.Contains(ansi.Strip(h.m.View().Content), "F6 Navigate") {
		t.Fatal("footer vanished on leave")
	}
	h.send(tea.MouseMotionMsg{X: g.x + 1, Y: h.m.height - 1, Button: tea.MouseNone})
	h.send(tea.KeyPressMsg{Code: 'x', Text: "x"})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	if !strings.Contains(ansi.Strip(h.m.View().Content), "F6 Navigate") {
		t.Fatal("typing removed shortcut help")
	}
	if got := readWrites(); !reflect.DeepEqual(got, append(before, "text:x")) {
		t.Fatalf("hover or typing changed input ownership: %q", got)
	}
}
