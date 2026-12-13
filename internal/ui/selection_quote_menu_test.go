package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

func TestSelectionQuoteMenuFitsAndSharesActionHitRectangle(t *testing.T) {
	tokens := defaultDesignTokens()
	s := newStyles(tokens, colorprofile.TrueColor)
	for _, size := range [][2]int{{120, 40}, {49, 12}, {22, 6}, {20, 6}, {12, 3}, {1, 1}, {0, 0}} {
		w, h := size[0], size[1]
		for _, notice := range []string{"", "中文界👩🏽‍💻notice"} {
			g := quoteMenuGeometry(tokens, s, w, h, w-1, h-1, notice)
			view := renderQuoteMenu(fitFrame("base", w, h), tokens, s, w, h, w-1, h-1, false, notice)
			if w == 0 || h == 0 {
				continue
			}
			rows := strings.Split(view, "\n")
			if len(rows) != h {
				t.Fatal("menu changed frame height", size, len(rows))
			}
			for _, row := range rows {
				if ansi.StringWidth(row) != w {
					t.Fatal("menu escaped frame width", size, ansi.StringWidth(row))
				}
			}
			if g.width == 0 {
				if g.actionHit(0, 0) {
					t.Fatal("invisible action clickable")
				}
				continue
			}
			if g.x < 0 || g.y < 0 || g.x+g.width > w || g.y+g.height > h {
				t.Fatal("menu outside viewport", size, g)
			}
			if !g.actionHit(g.actionX, g.actionY) || g.actionHit(g.actionX-1, g.actionY) || g.actionHit(g.actionX, g.actionY+1) {
				t.Fatal("menu hit and render rows differ", g)
			}
			if !strings.Contains(ansi.Strip(rows[g.actionY]), "Add to chat") {
				t.Fatal("clickable row lacks visible action", size, ansi.Strip(rows[g.actionY]))
			}
		}
	}
}
