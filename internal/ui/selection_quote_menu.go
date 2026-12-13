package ui

import "strings"

type selectionQuoteMenuGeometry struct {
	x, y, width, height, actionX, actionY, actionWidth int
}

func (g selectionQuoteMenuGeometry) actionHit(x, y int) bool {
	return g.width > 0 && y == g.actionY && x >= g.actionX && x < g.actionX+g.actionWidth
}
func quoteMenuGeometry(t designTokens, s styles, screenW, screenH, x, y int, notice string) selectionQuoteMenuGeometry {
	if screenW < t.quoteMenu.minWidth || screenH < t.quoteMenu.minHeight {
		return selectionQuoteMenuGeometry{}
	}
	rows := 2
	if notice != "" {
		rows++
	}
	w := min(t.quoteMenu.width, screenW)
	h := s.searchBox.GetVerticalFrameSize() + rows
	if h > screenH || w <= s.searchBox.GetHorizontalFrameSize() {
		return selectionQuoteMenuGeometry{}
	}
	x, y = max(0, min(x, screenW-w)), max(0, min(y, screenH-h))
	return selectionQuoteMenuGeometry{x: x, y: y, width: w, height: h, actionX: x + s.searchBox.GetBorderLeftSize() + t.search.paddingX, actionY: y + s.searchBox.GetBorderTopSize() + t.search.paddingY, actionWidth: w - s.searchBox.GetHorizontalFrameSize()}
}
func renderQuoteMenu(body string, t designTokens, s styles, screenW, screenH, x, y int, busy bool, notice string) string {
	g := quoteMenuGeometry(t, s, screenW, screenH, x, y, notice)
	base := fitFrame(body, screenW, screenH)
	if g.width == 0 {
		return base
	}
	text := "Add to chat"
	style := s.searchSelected
	if busy {
		text = "Please wait…"
		style = s.searchResult
	}
	content := g.actionWidth
	action := style.Width(content).Render(cellTruncate(text, max(0, content-style.GetHorizontalFrameSize()), t.marks.ellipsis))
	lines := []string{action, s.searchHint.Render(cellTruncate("Paste only · Esc Cancel", content, t.marks.ellipsis))}
	if notice != "" {
		lines = append(lines, s.error.Render(cellTruncate(label(notice), content, t.marks.ellipsis)))
	}
	box := s.searchBox.Width(g.width).Render(fitFrame(strings.Join(lines, "\n"), content, len(lines)))
	return overlayLaunchDialog(base, box, g.x, g.y, screenW, screenH)
}
