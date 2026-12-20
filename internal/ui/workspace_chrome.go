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
	if g.listHeight == 0 {
		return ""
	}
	fill := func(n int) string {
		return m.styles.workspaceSidebar.Render(strings.Repeat(" ", max(0, n)))
	}
	raw := m.renderWorkspaceSidebar(g.listWidth, g.listHeight)
	lines := strings.Split(ensureExactHeight(raw, g.listHeight), "\n")
	gutter := fill(g.listInset)
	for i, line := range lines {
		line = cellTruncate(line, g.listWidth, "")
		lines[i] = gutter + line + fill(g.listWidth-lipgloss.Width(line))
	}
	return strings.Join(lines, "\n")
}

func (m *Model) renderWorkspaceTerminal(g workspaceGeometry, content string) string {
	if g.height == 0 {
		return ""
	}
	padding := strings.Repeat(" ", g.paneInset)
	lines := strings.Split(content, "\n")
	for i := range lines {
		lines[i] = padding + lines[i] + padding
	}
	return strings.Join(lines, "\n")
}

func (m *Model) workspaceCachedLabel(g workspaceGeometry) string {
	w := m.workspace
	const compact = "Read-only"
	if !w.busy || w.err != nil || w.screen.Width <= 0 || g.y <= 0 || g.height < 2 || g.width < len(compact) {
		return ""
	}
	const full = "Read-only last observed screen"
	if g.width < len(full) {
		return compact
	}
	return full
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
