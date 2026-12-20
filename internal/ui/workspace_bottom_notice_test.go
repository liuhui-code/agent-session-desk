package ui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func TestWorkspaceStatusUsesLastRowWithoutResizingTerminal(t *testing.T) {
	h, _ := newDirectDragHarness(t)
	g := h.m.workspaceGeometry()
	for _, notice := range []string{"Save failed", ""} {
		h.m.status = notice
		lines := strings.Split(ansi.Strip(h.m.View().Content), "\n")
		bottom := h.m.height - 1
		last := strings.TrimSpace(lines[bottom])
		if strings.TrimSpace(lines[0]) != "" || !strings.HasPrefix(last, "Terminal") ||
			strings.TrimSpace(strings.TrimPrefix(last, "Terminal")) != notice {
			t.Fatalf("want terminal mode and bottom notice %q; top=%q bottom=%q", notice, lines[0], last)
		}
		if h.m.workspaceGeometry() != g || g.y+g.height != bottom {
			t.Fatal("showing or clearing a status resized the terminal into the feedback row")
		}
	}
	h.send(sessionsMsg{generation: h.m.listGeneration, err: context.DeadlineExceeded})
	lines := strings.Split(ansi.Strip(h.m.View().Content), "\n")
	if !strings.Contains(lines[h.m.height-1], "Session list timed out") || strings.Contains(lines[0], "timed out") {
		t.Fatal("session discovery status did not use the bottom row")
	}
}

func TestWorkspaceAttentionSharesBottomStatusAndUsesActualHitArea(t *testing.T) {
	h, fixture := attentionUIFixture(t)
	h.send(tea.WindowSizeMsg{Width: 120, Height: 8})
	h.send(sessionsMsg{generation: h.m.listGeneration, sessions: sampleSessions(), attention: []session.AttentionItem{fixture.item}})
	h.m.status = "Save failed"
	lines := strings.Split(ansi.Strip(h.m.View().Content), "\n")
	y := h.m.height - 1
	if strings.TrimSpace(lines[0]) != "" ||
		!strings.Contains(lines[y], "Save failed") || !strings.Contains(lines[y], "1 need attention") ||
		strings.Contains(lines[y], "Alt+") {
		t.Fatalf("short workspace did not share the final feedback row: %q", lines)
	}
	x := strings.Index(lines[y], "! 1 need attention")
	h.send(tea.MouseClickMsg{Button: tea.MouseLeft, X: x, Y: y})
	h.until(func() bool { return h.m.attention.center != nil })
}

func TestVeryNarrowWorkspaceKeepsCriticalFeedbackVisible(t *testing.T) {
	h, fixture := attentionUIFixture(t)
	h.send(tea.WindowSizeMsg{Width: 8, Height: 8})
	h.m.status = "Save failed"
	lastRow := func() string {
		lines := strings.Split(ansi.Strip(h.m.View().Content), "\n")
		return lines[h.m.height-1]
	}
	if !strings.Contains(lastRow(), "Save") {
		t.Fatalf("mode label displaced an error at eight columns: %q", lastRow())
	}
	h.m.status = ""
	h.m.attention.items = []session.AttentionItem{fixture.item}
	text, x, y := h.m.workspaceReminderAt()
	if !strings.Contains(lastRow(), "! 1") || text == "" || !h.m.workspaceReminderHit(x, y) {
		t.Fatal("mode label displaced the clickable reminder at eight columns")
	}
}
