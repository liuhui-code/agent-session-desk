package ui

import (
	"context"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestWorkspaceDividerSpansOnlyTheBody(t *testing.T) {
	for _, height := range []int{1, 2, 3, 4, 5, 12, 32} {
		m := New(context.Background(), &workspaceFixture{})
		m.width, m.height = 120, height
		g := m.workspaceGeometry()
		lines := strings.Split(m.View().Content, "\n")
		if len(lines) != height || g.y+g.height != height-g.footerRows {
			t.Fatalf("viewport exceeded chrome boundary at %d: %+v", height, g)
		}
		for y := g.bodyY; y < g.bodyY+g.bodyHeight; y++ {
			x := g.bodyX + g.left
			if cell := ansi.Strip(ansi.Cut(lines[y], x, x+1)); cell != "│" {
				t.Errorf("height %d row %d: separator %q", height, y, cell)
			}
		}
		m.Close()
	}
}
