package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestWorkspaceAddButtonUsesReservedSidebarHeader(t *testing.T) {
	h, _ := attentionUIFixture(t)
	for _, size := range [][2]int{{120, 32}, {63, 20}, {49, 12}, {12, 4}, {2, 1}} {
		h.send(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		h.m.workspace.focused = false
		before := h.m.workspaceGeometry()
		x, y, width := h.m.workspaceAddButton()
		if before.listWidth >= 3 && before.listY > 0 {
			if width == 0 || x < before.listX || x+width > before.listX+before.listWidth || y != before.listY-1 {
				t.Fatalf("missing or misplaced + at %v: %d,%d,%d", size, x, y, width)
			}
			rows := strings.Split(ansi.Strip(h.m.View().Content), "\n")
			if !strings.Contains(rows[y], "[+]") {
				t.Fatalf("button not rendered in reserved row: %q", rows[y])
			}
		}
		if h.m.workspaceGeometry() != before {
			t.Fatal("+ resized terminal/list")
		}
		for _, line := range strings.Split(h.m.View().Content, "\n") {
			if ansi.StringWidth(line) > size[0] {
				t.Fatal("row overflow")
			}
		}
	}
	h.m.workspace.sidebarHidden = true
	if _, _, w := h.m.workspaceAddButton(); w != 0 {
		t.Fatal("hidden sidebar exposes +")
	}
}
