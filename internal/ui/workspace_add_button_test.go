package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestWorkspaceDoesNotAddSidebarPlus(t *testing.T) {
	h, s := attentionUIFixture(t)
	for _, size := range [][2]int{{120, 32}, {63, 20}, {49, 12}, {12, 4}, {2, 1}} {
		h.send(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		h.m.workspace.focused = false
		if strings.Contains(ansi.Strip(h.m.View().Content), "[+]") {
			t.Fatalf("unexpected extra sidebar + at %v", size)
		}
		g := h.m.workspaceGeometry()
		if g.listY > 0 {
			h.send(tea.MouseClickMsg{X: g.listX, Y: g.listY - 1, Button: tea.MouseLeft})
			if h.m.launch != nil || profileStartCount(s) != 0 {
				t.Fatal("former sidebar + still opens creation")
			}
		}
	}
}
