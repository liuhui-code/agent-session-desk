package ui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func TestWorkspaceStatusUsesBottomGapWithoutResizingTerminal(t *testing.T) {
	h, _ := newDirectDragHarness(t)
	g := h.m.workspaceGeometry()
	for _, notice := range []string{"Save failed", ""} {
		h.m.status = notice
		lines := strings.Split(ansi.Strip(h.m.View().Content), "\n")
		bottom := h.m.height - 1
		if strings.TrimSpace(lines[0]) != "" || strings.TrimSpace(lines[bottom]) != "" ||
			strings.TrimSpace(lines[bottom-1]) != notice {
			t.Fatalf("want a bottom notice %q between workspace and bottom gap; top=%q bottom=%q", notice, lines[0], lines[bottom-1:])
		}
		if h.m.workspaceGeometry() != g || g.y+g.height != bottom-1 {
			t.Fatal("showing or clearing a status resized the terminal into the reserved rows")
		}
	}
	h.send(sessionsMsg{generation: h.m.listGeneration, err: context.DeadlineExceeded})
	lines := strings.Split(ansi.Strip(h.m.View().Content), "\n")
	if !strings.Contains(lines[h.m.height-2], "Session list timed out") || strings.Contains(lines[0], "timed out") {
		t.Fatal("session discovery status did not use the bottom row")
	}
}

func TestWorkspaceAttentionSharesBottomStatusAndUsesActualHitArea(t *testing.T) {
	h, fixture := attentionUIFixture(t)
	h.send(tea.WindowSizeMsg{Width: 120, Height: 8})
	h.send(sessionsMsg{generation: h.m.listGeneration, sessions: sampleSessions(), attention: []session.AttentionItem{fixture.item}})
	h.m.status = "Save failed"
	lines := strings.Split(ansi.Strip(h.m.View().Content), "\n")
	y := h.m.height - 2
	if strings.TrimSpace(lines[0]) != "" || strings.TrimSpace(lines[y+1]) != "" ||
		!strings.Contains(lines[y], "Save failed") || !strings.Contains(lines[y], "1 need attention") ||
		strings.Contains(lines[y], "Alt+") {
		t.Fatalf("short workspace did not share the bottom notice above a gap: %q", lines)
	}
	x := strings.Index(lines[y], "! 1 need attention")
	h.send(tea.MouseClickMsg{Button: tea.MouseLeft, X: x, Y: y})
	h.until(func() bool { return h.m.attention.center != nil })
}
