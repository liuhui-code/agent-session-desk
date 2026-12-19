package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func (m *Model) applyWorkspaceColors(view *tea.View) {
	if m.colorProfile == colorprofile.TrueColor {
		p := m.tokens.workspacePalette(m.colorProfile)
		view.BackgroundColor, view.ForegroundColor = p.bg, p.text
	}
}

func (m *Model) workspaceHeadingRow(content string, inset, width int) string {
	fill := m.styles.workspaceHeading
	return fill.Render(strings.Repeat(" ", inset)) + content +
		fill.Render(strings.Repeat(" ", max(0, width-inset-lipgloss.Width(content))))
}

func (m *Model) renderWorkspaceSidebarPane(g workspaceGeometry) string {
	width := g.listWidth + g.listInset
	fill := func(n int) string {
		return m.styles.workspaceSidebar.Render(strings.Repeat(" ", max(0, n)))
	}
	raw := m.renderWorkspaceSidebar(g.listWidth, g.listHeight)
	list := make([]string, 0, g.listHeight+g.listHeaderRows)
	if g.listHeaderRows > 0 {
		title := m.styles.workspaceHeading.Render("Sessions")
		list = append(list, m.workspaceHeadingRow(title, m.tokens.workspace.contentInset, width))
	}
	if g.listHeight > 0 {
		for _, line := range strings.Split(ensureExactHeight(raw, g.listHeight), "\n") {
			line = cellTruncate(line, g.listWidth, "")
			list = append(list, fill(g.listInset)+line+fill(g.listWidth-lipgloss.Width(line)))
		}
	}
	return strings.Join(list, "\n")
}

func (m *Model) renderWorkspaceTerminal(g workspaceGeometry, content string) string {
	if g.terminalHeight == 0 {
		return ""
	}
	padding := strings.Repeat(" ", g.paneInset)
	lines := strings.Split(content, "\n")
	if g.height == 0 {
		lines = nil
	}
	for i := range lines {
		lines[i] = padding + lines[i] + padding
	}
	if g.headerRows == 0 {
		return strings.Join(lines, "\n")
	}
	title := "Terminal"
	w := m.workspace
	note := ""
	titleWidth := g.width
	if w.busy && w.screen.Width > 0 {
		note = "Read-only last observed screen"
		gap := m.tokens.layout.itemGap
		if lipgloss.Width(note)+gap+lipgloss.Width(title) > g.width {
			note = "Read-only"
		}
		titleWidth -= lipgloss.Width(note) + gap
	}
	if w.active >= 0 && w.active < len(w.tabs) {
		s := w.tabs[w.active].session
		title = m.sessionTitle(s, m.titlePeers(), titleWidth)
		if program := workspaceProgram(s); program != "" && !strings.EqualFold(title, program) {
			extra := m.tokens.sidebar.separator + program
			if lipgloss.Width(title+extra) <= titleWidth {
				title += extra
			}
		}
	}
	style := m.styles.workspaceTitleMuted
	if w.terminalInputFocused() {
		style = m.styles.workspaceHeading
	}
	title = cellTruncate(title, titleWidth, m.tokens.marks.ellipsis)
	header := style.Render(title)
	if note != "" {
		gap := g.width - lipgloss.Width(title) - lipgloss.Width(note)
		header += m.styles.workspaceHeading.Render(strings.Repeat(" ", gap)) + m.styles.workspaceTitleMuted.Render(note)
	}
	return m.workspaceHeadingRow(header, g.paneInset, g.outerWidth) + "\n" + strings.Join(lines, "\n")
}

func (w *workspaceState) terminalInputFocused() bool {
	return w.focused && w.conn != nil && w.err == nil && !w.busy
}

func workspaceProgram(s session.Session) string {
	if name := session.ProgramLabel(s.CurrentProgram); name != "" {
		return name
	}
	for _, command := range []string{s.CurrentProgram, s.Command} {
		base := strings.Trim(command, "\" ")
		base = base[strings.LastIndexAny(base, "/\\")+1:]
		switch strings.TrimSuffix(strings.ToLower(base), ".exe") {
		case "powershell", "pwsh":
			return "PowerShell"
		case "cmd":
			return "cmd"
		case "bash", "zsh", "fish", "sh", "nu":
			return strings.ToLower(base)
		}
	}
	return session.ProgramLabel(s.Command)
}
