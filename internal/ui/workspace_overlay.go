package ui

import (
	"strings"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"

	tea "charm.land/bubbletea/v2"
)

func (m *Model) workspaceFooterVisible() bool {
	return m.height > 0
}

func (m *Model) workspaceFooterHit(x, y int) bool {
	g := m.workspaceGeometry()
	return x >= g.bodyX && x < g.bodyX+g.bodyWidth && y >= m.height-g.footerRows && y < m.height && m.workspaceFooterVisible()
}

func (m *Model) workspaceFooterMotion(msg tea.MouseMotionMsg) bool {
	w := m.workspace
	w.footerHovered = false
	if msg.Button != tea.MouseNone || msg.Mod != 0 || w.programPointer != nil || w.copyPointer != nil || w.split.dragging {
		return false
	}
	if m.workspaceFooterHit(msg.X, msg.Y) {
		w.programHover.latest = nil
		return true
	}
	return false
}

func (m *Model) renderWorkspaceOverlay(body string) string {
	if !m.workspaceFooterVisible() || m.height < 1 {
		return body
	}
	w := m.workspace
	text := m.renderTerminalFooter()
	if !w.focused {
		view := *m
		view.width = m.workspaceGeometry().bodyWidth
		text = view.renderManagementFooter()
	} else if w.screen.CopyMode {
		text = m.tokens.workspace.copyHint
		if w.screen.Status != "" {
			text = "History · " + label(w.screen.Status)
		}
	}
	if m.status != "" && !(w.focused && !w.screen.CopyMode && (copySuccessNotice(m.status) || selectionQuoteSuccessNotice(m.status))) {
		text = label(m.status)
	}
	if w.busy && w.screen.Width > 0 {
		text = "Reconnecting · read-only last observed screen"
	}
	if m.listErr != nil {
		text = "Backend state unknown: " + label(m.listErr.Error())
	}
	if w.err != nil {
		text = "Terminal not interactive · r Retry · q Quit: " + label(terminal.FailureSummary(w.err))
		if w.screen.Width > 0 {
			text = "Read-only last observed screen; disconnected. r Retry · q Quit. " + label(terminal.FailureSummary(w.err))
		}
	}
	if prompt, cursor := m.workspaceCopyPrompt(); cursor != nil {
		text = prompt
	}
	lines := strings.Split(body, "\n")
	g := m.workspaceGeometry()
	line := strings.Repeat(" ", g.bodyX) + ensureExactWidth(cellTruncate(text, g.bodyWidth, ""), g.bodyWidth)
	lines[m.height-1] = m.styles.workspaceHeadingMuted.Render(ensureExactWidth(line, m.width))
	if g.footerRows > m.tokens.workspace.footerRevealRows {
		lines[m.height-g.footerRows] = m.styles.workspaceRule.Render(strings.Repeat(m.tokens.marks.rule, m.width))
	}
	return strings.Join(lines, "\n")
}

func copySuccessNotice(status string) bool {
	return status == "Copy request sent to the terminal" || strings.HasPrefix(status, "Copy request sent (")
}
