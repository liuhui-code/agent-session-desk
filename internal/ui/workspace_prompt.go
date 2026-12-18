package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func (m *Model) workspaceCopyPrompt() (string, *tea.Cursor) {
	w := m.workspace
	prompt := w.screen.CopyPrompt
	if !w.focused || w.conn == nil || w.err != nil || !w.screen.CopyMode || prompt == nil || m.width < 1 || m.height < 1 {
		return "", nil
	}
	if prompt.LabelBytes < 0 || prompt.CursorBytes < prompt.LabelBytes || prompt.CursorBytes > len(prompt.Text) {
		return "", nil
	}
	g := m.workspaceGeometry()
	if g.width < 1 || g.height < 1 {
		return "", nil
	}
	prefix := cellTruncate(prompt.Text[:prompt.LabelBytes], g.width-1, "")
	input := prompt.Text[prompt.LabelBytes:]
	prefixWidth := lipgloss.Width(prefix)
	available := g.width - prefixWidth
	at := ansi.StringWidth(input[:prompt.CursorBytes-prompt.LabelBytes])
	start := max(0, at-available+1)
	text := prefix + ansi.Cut(input, start, start+available)
	cursor := tea.NewCursor(g.x+prefixWidth+at-start, g.y+g.height-1)
	cursor.Shape, cursor.Blink = m.tokens.dialog.cursorShape, m.tokens.dialog.cursorBlink
	return text, cursor
}

func (m *Model) workspaceCopyPromptHit(x, y int) bool {
	if m.workspace.screen.CopyPrompt == nil || y != m.height-1 {
		return false
	}
	_, cursor := m.workspaceCopyPrompt()
	g := m.workspaceGeometry()
	return cursor != nil && y == cursor.Y && x >= g.x && x < g.x+g.width
}

func (m *Model) renderWorkspaceCopyPrompt(frame string, g workspaceGeometry) string {
	prompt, cursor := m.workspaceCopyPrompt()
	if cursor == nil {
		return frame
	}
	lines := strings.Split(frame, "\n")
	line := lines[cursor.Y]
	lines[cursor.Y] = ansi.Cut(line, 0, g.x) + m.styles.workspaceHeadingMuted.Render(ensureExactWidth(prompt, g.width)) + ansi.Cut(line, g.x+g.width, m.width)
	return strings.Join(lines, "\n")
}
