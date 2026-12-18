package ui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func (m *Model) renderWorkspaceNotice(frame string, g workspaceGeometry) string {
	if g.bodyY == 0 {
		return frame
	}
	w := m.workspace
	var notice string
	switch {
	case w.err != nil:
		if w.screen.Width > 0 {
			notice = "Read-only last observed screen · disconnected: " + label(terminal.FailureSummary(w.err))
		} else {
			notice = "Terminal disconnected: " + label(terminal.FailureSummary(w.err))
		}
	case m.listErr != nil:
		notice = "Backend state unknown: " + label(m.listErr.Error())
	case w.busy && w.screen.Width > 0:
		notice = "Read-only last observed screen"
	case w.busy || w.transition == workspaceSwitch:
		return frame
	case m.status == "" && w.focused && w.screen.CopyMode && w.screen.CopyPrompt == nil && w.screen.Status != "":
		notice = "History · " + label(w.screen.Status)
	case !w.focused || w.screen.CopyMode || (!copySuccessNotice(m.status) && !selectionQuoteSuccessNotice(m.status)):
		notice = label(m.status)
	}
	if notice == "" {
		return frame
	}
	x, y, width := g.bodyX, g.bodyY-1, g.bodyWidth
	if reminder, _, _ := m.attentionHeader(); reminder != "" || (w.busy && g.headerRows > 0) {
		switch {
		case g.headerRows > 0:
			x, y, width = g.x, g.y-1, g.width
		case g.height > 0 && (w.err != nil || (w.busy && w.screen.Width > 0)):
			// In a short window the reminder owns the top row. The
			// retained terminal has no input and must say so in its pane.
			x, y, width = g.x, g.y, g.width
		default:
			return frame
		}
	}
	lines := strings.Split(frame, "\n")
	line := lines[y]
	notice = ensureExactWidth(cellTruncate(notice, width, ""), width)
	lines[y] = ansi.Cut(line, 0, x) + m.styles.workspaceHeadingMuted.Render(notice) + ansi.Cut(line, x+width, m.width)
	return strings.Join(lines, "\n")
}

func copySuccessNotice(status string) bool {
	return status == "Copy request sent to the terminal" || strings.HasPrefix(status, "Copy request sent (")
}
