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

func (m *Model) workspaceBottomNotices(g workspaceGeometry) (status, reminder string, reminderX int) {
	if g.noticeY < 0 || g.bodyWidth == 0 {
		return "", "", 0
	}
	status = m.workspaceNotice()
	width := g.bodyWidth
	gap := m.tokens.workspace.noticeGap
	if status != "" {
		width = max(0, (width-gap)/2)
	}
	reminder = m.attentionNotice(width)
	reminderX = g.bodyX
	if status != "" && reminder != "" {
		reminderX = g.bodyX + g.bodyWidth - lipgloss.Width(reminder)
		width = max(0, reminderX-g.bodyX-gap)
	} else {
		width = g.bodyWidth
	}
	status = cellTruncate(status, width, m.tokens.marks.ellipsis)
	return status, reminder, reminderX
}

func (m *Model) renderWorkspaceNotice(frame string, g workspaceGeometry) string {
	status, reminder, x := m.workspaceBottomNotices(g)
	if status == "" && reminder == "" {
		return frame
	}
	line := strings.Repeat(" ", g.bodyX) + m.styles.workspaceHeadingMuted.Render(status)
	if reminder != "" {
		line += strings.Repeat(" ", x-g.bodyX-lipgloss.Width(status)) + m.styles.workspaceAlert.Render(reminder)
	}
	lines := strings.Split(frame, "\n")
	lines[g.noticeY] = ensureExactWidth(line, m.width)
	return strings.Join(lines, "\n")
}

func (m *Model) workspaceReminderAt() (text string, x, y int) {
	g := m.workspaceGeometry()
	_, text, x = m.workspaceBottomNotices(g)
	return text, x, g.noticeY
}

func (m *Model) workspaceReminderHit(x, y int) bool {
	text, left, row := m.workspaceReminderAt()
	return text != "" && y == row && x >= left && x < left+lipgloss.Width(text)
}

func copySuccessNotice(status string) bool {
	return status == "Copy request sent to the terminal" || strings.HasPrefix(status, "Copy request sent (")
}
