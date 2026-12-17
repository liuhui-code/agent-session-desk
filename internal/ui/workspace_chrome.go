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

func (m *Model) renderWorkspaceSidebarPane(g workspaceGeometry) string {
	width := g.listWidth + g.listInset
	fill := func(n int) string {
		return m.styles.workspaceSidebar.Render(strings.Repeat(" ", max(0, n)))
	}
	raw := m.renderWorkspaceSidebar(g.listWidth, g.listHeight)
	list := make([]string, 0, g.listHeight+g.listHeaderRows)
	if g.listHeaderRows > 0 {
		padding := m.tokens.workspace.contentInset
		title := fill(padding) + m.styles.workspaceSideTitle.Render("Sessions")
		hint := m.keyLabel("management", "new") + " New"
		space := width - lipgloss.Width(title) - lipgloss.Width(hint) - padding
		if space > 0 && hint != "— New" {
			title += fill(space) + m.styles.workspaceSideHint.Render(hint)
		}
		list = append(list, title+fill(width-lipgloss.Width(title)))
		for i := 1; i < g.listHeaderRows; i++ {
			list = append(list, fill(width))
		}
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
	if w.active >= 0 && w.active < len(w.tabs) {
		s := w.tabs[w.active].session
		title = m.sessionTitle(s, m.titlePeers(), g.width)
		if program := workspaceProgram(s); program != "" && !strings.EqualFold(title, program) {
			extra := m.tokens.sidebar.separator + program
			if lipgloss.Width(title+extra) <= g.width {
				title += extra
			}
		}
	}
	style := m.styles.workspaceHeadingMuted
	if w.focused && w.conn != nil && w.err == nil && !w.busy {
		style = m.styles.workspaceHeading
	}
	header := padding + style.Render(cellTruncate(title, g.width, m.tokens.marks.ellipsis)) + "\n" +
		padding + m.styles.workspaceRule.Render(strings.Repeat(m.tokens.marks.rule, g.width))
	return fitFrame(header, g.outerWidth, g.headerRows) + "\n" + strings.Join(lines, "\n")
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
