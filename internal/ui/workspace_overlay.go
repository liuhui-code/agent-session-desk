package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func (m *Model) workspaceNotice() string {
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
		notice = m.discoveryNotice()
	case w.busy || w.transition == workspaceSwitch:
		return ""
	case m.status == "" && w.focused && w.screen.CopyMode && w.screen.CopyPrompt == nil && w.screen.Status != "":
		notice = "History · " + label(w.screen.Status)
	case !w.focused || w.screen.CopyMode || (!copySuccessNotice(m.status) && !selectionQuoteSuccessNotice(m.status)):
		notice = label(m.status)
	}
	return notice
}

type workspaceFooter struct {
	mode, status, reminder string
	statusX, reminderX     int
}

func (m *Model) workspaceFooter(g workspaceGeometry) workspaceFooter {
	if g.noticeY < 0 || g.bodyWidth == 0 {
		return workspaceFooter{}
	}
	t := m.tokens.workspace
	footer := workspaceFooter{status: m.workspaceNotice(), statusX: g.bodyX}
	if g.bodyWidth >= t.minPane {
		label, compact := "Navigation", "Nav"
		w := m.workspace
		switch {
		case w.terminalInputFocused() && w.transition == workspaceIdle && w.screen.CopyMode:
			label, compact = "Copy mode", "Copy"
		case w.focused:
			label, compact = "Terminal", "Term"
		}
		if g.bodyWidth < t.modeCompactBelow {
			label = compact
		}
		padding := strings.Repeat(" ", t.modePadding)
		modeWidth := lipgloss.Width(label) + 2*t.modePadding
		if g.bodyWidth-modeWidth-t.noticeGap >= t.minPane || (footer.status == "" && len(m.attention.items) == 0) {
			footer.mode = padding + label + padding
			footer.statusX += modeWidth + t.noticeGap
		}
	}
	right := g.bodyX + g.bodyWidth
	width := max(0, right-footer.statusX)
	reminderWidth := width
	if footer.status != "" && width > 0 {
		reminderWidth = max(1, (width-t.noticeGap)/2)
	}
	footer.reminder = m.attentionNotice(reminderWidth)
	footer.reminderX = right - lipgloss.Width(footer.reminder)
	if footer.reminder != "" {
		width = max(0, footer.reminderX-footer.statusX-t.noticeGap)
	}
	footer.status = cellTruncate(footer.status, width, m.tokens.marks.ellipsis)
	return footer
}

func (m *Model) renderWorkspaceNotice(frame string, g workspaceGeometry) string {
	footer := m.workspaceFooter(g)
	if footer.mode == "" && footer.status == "" && footer.reminder == "" {
		return frame
	}
	modeStyle := m.styles.workspaceNavigationMode
	if m.workspace.focused {
		modeStyle = m.styles.workspaceMuted
	}
	line := strings.Repeat(" ", g.bodyX) + modeStyle.Render(footer.mode)
	if footer.status != "" {
		line += strings.Repeat(" ", footer.statusX-lipgloss.Width(line)) + m.styles.workspaceMuted.Render(footer.status)
	}
	if footer.reminder != "" {
		line += strings.Repeat(" ", footer.reminderX-lipgloss.Width(line)) + m.styles.workspaceAlert.Render(footer.reminder)
	}
	lines := strings.Split(frame, "\n")
	lines[g.noticeY] = ensureExactWidth(line, m.width)
	return strings.Join(lines, "\n")
}

func (m *Model) workspaceReminderAt() (text string, x, y int) {
	g := m.workspaceGeometry()
	footer := m.workspaceFooter(g)
	return footer.reminder, footer.reminderX, g.noticeY
}

func (m *Model) workspaceReminderHit(x, y int) bool {
	text, left, row := m.workspaceReminderAt()
	return text != "" && y == row && x >= left && x < left+lipgloss.Width(text)
}

func copySuccessNotice(status string) bool {
	return status == "Copy request sent to the terminal" || strings.HasPrefix(status, "Copy request sent (")
}
