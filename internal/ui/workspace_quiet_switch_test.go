package ui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestWorkspaceSessionSwitchKeepsNativeLastRowAndBottomGapQuiet(t *testing.T) {
	h := newWorkspaceHarness(t, directDragFixture())
	h.until(func() bool { return strings.Contains(h.m.View().Content, "shell marker first") })
	assertNoBottomStatus := func() {
		t.Helper()
		lines := strings.Split(ansi.Strip(h.m.View().Content), "\n")
		g := h.m.workspaceGeometry()
		if strings.TrimSpace(lines[len(lines)-1]) != "" {
			t.Fatal("session switch occupied the bottom gap")
		}
		last := lines[g.noticeY]
		for _, text := range []string{"F6 Navigate", "? Help", "switching", "Reconnecting", "last observed"} {
			if strings.Contains(last, text) {
				t.Fatalf("bottom row contains workspace status or shortcuts: %q", last)
			}
		}
	}
	assertNoBottomStatus()
	h.send(tea.KeyPressMsg{Code: 'j', Mod: tea.ModAlt})
	if !h.m.workspace.busy {
		t.Fatal("fixture did not enter a connecting state")
	}
	assertNoBottomStatus()
	h.until(func() bool { return strings.Contains(h.m.View().Content, "shell marker second") })
	assertNoBottomStatus()

	g, w := h.m.workspaceGeometry(), h.m.workspace
	screen := terminal.Screen{
		Width: g.width, Height: g.height, Rows: make([]terminal.Row, g.height),
		Cursor: terminal.Cursor{X: 2, Y: g.height - 1, Visible: true},
	}
	screen.Rows[g.height-1] = terminal.Row{Runs: []terminal.Run{{Text: "original draft", Width: 14}}}
	h.send(workspaceFrame{generation: w.generation, screen: screen})
	view := h.m.View()
	lines := strings.Split(ansi.Strip(view.Content), "\n")
	lastNative := g.y + g.height - 1
	if !strings.Contains(lines[lastNative], "original draft") || view.Cursor == nil || view.Cursor.Y != lastNative {
		t.Fatal("last terminal row does not show the active draft and cursor")
	}
	h.send(tea.KeyPressMsg{Code: 'k', Mod: tea.ModAlt})
	assertNoBottomStatus()
	h.until(func() bool { return !h.m.workspace.busy && strings.Contains(h.m.View().Content, "shell marker first") })
	assertNoBottomStatus()
}

func TestShortWorkspaceShowsRetainedDisconnectBesideAttention(t *testing.T) {
	h, s := attentionUIFixture(t)
	h.send(tea.WindowSizeMsg{Width: 120, Height: 8})
	h.send(sessionsMsg{sessions: sampleSessions(), attention: []session.AttentionItem{s.item}})
	g := h.m.workspaceGeometry()
	if g.headerRows != 0 || g.height < 2 {
		t.Fatal("fixture did not show a short workspace without a header")
	}
	w := h.m.workspace
	rows := make([]terminal.Row, g.height)
	rows[1] = terminal.Row{Runs: []terminal.Run{{Text: "retained output", Width: 15}}}
	h.send(workspaceFrame{generation: w.generation, screen: terminal.Screen{Width: g.width, Height: g.height, Rows: rows}})
	h.send(workspaceFrame{generation: w.generation, err: errors.New("stream closed")})
	view := h.m.View()
	plain := ansi.Strip(view.Content)
	if view.Cursor != nil || !strings.Contains(plain, "need attention") || !strings.Contains(plain, "Read-only last observed screen") || !strings.Contains(plain, "retained output") {
		t.Fatalf("short disconnected workspace lost notice or retained content: %q, cursor=%v", plain, view.Cursor)
	}
}

func TestOneRowWorkspaceDoesNotShowAnUnlabeledReconnectSnapshot(t *testing.T) {
	h := newWorkspaceHarness(t, directDragFixture())
	h.until(func() bool { return strings.Contains(h.m.View().Content, "shell marker first") })
	h.send(tea.WindowSizeMsg{Width: 120, Height: 1})
	w := h.m.workspace
	w.disconnect()
	w.busy = true
	w.replaceScreen(terminal.Screen{
		Width: 20, Height: 1,
		Rows: []terminal.Row{{Runs: []terminal.Run{{Text: "old shell draft", Width: 15}}}},
	})
	view := h.m.View()
	plain := ansi.Strip(view.Content)
	if strings.Contains(plain, "old shell draft") || !strings.Contains(plain, "Connecting to the original terminal") || view.Cursor != nil {
		t.Fatalf("single-row reconnect displays an unmarked snapshot: %q, cursor=%v", plain, view.Cursor)
	}
}
