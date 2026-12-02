package ui

import (
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/release"
	"strings"
)

func (m *Model) updateBody() ([]string, string) {
	d := &m.releaseUI
	t := m.tokens.diagnostic
	body := []string{"Current: " + release.Build()}
	if !d.confirm && d.info.Tag != "" {
		body = append(body, "Published: "+label(d.info.Tag), "Release: "+label(d.info.URL))
	}
	if d.review.PlanID != "" {
		body = append(body, "Verified candidate: "+label(d.review.Tag), "Commit: "+label(d.review.Revision))
	}
	hint := "R Check · D Download · X Discard · Enter Restart update · Esc Back"
	if d.confirm {
		checked := t.unchecked
		if d.declared {
			checked = t.checked
		}
		choice := t.actionOpen + "Cancel" + t.actionClose + t.actionSeparator + "Restart and update"
		if d.selected {
			choice = "Cancel" + t.actionSeparator + t.actionOpen + "Restart and update" + t.actionClose
		}
		body = append(body, "This workbench will close; a new Terminal window will open.", "Background Runs and current data remain; no Agent input is replayed.", checked+" Other workbenches using this installation are closed", choice)
		hint = "Space Confirm closed · Tab Select · Enter · Esc Cancel"
	}
	body = append(body, d.message)
	return strings.Split(ansi.Hardwrap(strings.Join(body, "\n"), max(1, m.diagnosticContentWidth()), true), "\n"), hint
}
func (m *Model) updateConsentVisible() bool {
	lines, _ := m.updateBody()
	height := min(m.tokens.diagnostic.rows, max(0, m.height-m.styles.searchBox.GetVerticalFrameSize()))
	return len(lines) <= max(0, height-2)
}
func (m *Model) renderUpdates() string {
	t := m.tokens.diagnostic
	outer := min(m.width, t.width)
	if m.width < t.width {
		outer = max(0, m.width-t.gutter)
	}
	width := m.diagnosticContentWidth()
	height := min(t.rows, max(0, m.height-m.styles.searchBox.GetVerticalFrameSize()))
	body, hint := m.updateBody()
	if m.releaseUI.busy {
		hint = "Esc Back · C Cancel operation"
		if m.releaseUI.operation == "download" {
			hint = "Esc Back (download continues) · C Cancel operation"
		}
	}
	if m.releaseUI.confirm && !m.updateConsentVisible() {
		hint = "Enlarge window to review · Esc Cancel"
	}
	lines := []string{m.styles.searchTitle.Render(cellTruncate("Updates", width, m.tokens.marks.ellipsis))}
	lines = append(lines, m.styles.text.Render(strings.Join(body[:min(len(body), max(0, height-2))], "\n")), m.styles.searchHint.Render(cellTruncate(hint, width, m.tokens.marks.ellipsis)))
	box := m.styles.searchBox.Width(outer).Render(fitFrame(strings.Join(lines, "\n"), width, height))
	if lipgloss.Width(box) > m.width || lipgloss.Height(box) > m.height {
		box = fitFrame(box, m.width, m.height)
	}
	return overlayLaunchDialog(fitFrame("", m.width, m.height), box, max(0, (m.width-lipgloss.Width(box))/2), max(0, (m.height-lipgloss.Height(box))/2), m.width, m.height)
}
