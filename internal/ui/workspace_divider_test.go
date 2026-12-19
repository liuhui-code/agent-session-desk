package ui

import (
	"context"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestWorkspaceDividerConnectsTheEdgesOfTheWorkspace(t *testing.T) {
	for _, height := range []int{1, 2, 3, 4, 5, 12, 32} {
		m := New(context.Background(), &workspaceFixture{})
		m.width, m.height = 120, height
		g := m.workspaceGeometry()
		lines := strings.Split(m.View().Content, "\n")
		if len(lines) != height || g.y+g.height != g.bodyY+g.bodyHeight || (g.noticeY >= 0 && g.noticeY != g.y+g.height) {
			t.Fatalf("viewport exceeded chrome boundary at %d: %+v", height, g)
		}
		x := g.bodyX + g.left
		for y := range lines {
			want := " "
			if y >= g.bodyY && y < g.bodyY+g.bodyHeight {
				want = "┃"
			}
			if cell := ansi.Strip(ansi.Cut(lines[y], x, x+1)); cell != want {
				t.Errorf("height %d row %d: separator %q, want %q", height, y, cell, want)
			}
		}
		m.Close()
	}
}
