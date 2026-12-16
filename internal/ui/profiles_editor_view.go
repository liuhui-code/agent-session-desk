package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func (m *Model) profileEditorLayout(width, rows int) profileLayout {
	d := m.profiles.dialog
	e := d.editor
	l := profileLayout{}
	add := func(style lipgloss.Style, text string) { l.lines = append(l.lines, m.profileRow(style, text, width)) }
	title := "New preset"
	if e.existing {
		title = "Edit preset"
	}
	add(m.styles.formTitle, title)
	step := []string{"Name required", "Blank uses group/default directory", "Runs once in a new shell", "Save only; does not launch"}[e.focus]
	if lipgloss.Width(step)+lipgloss.Width("1/4 · ") > width {
		step = []string{"Name required", "Directory (opt.)", "New shell; once", "Save only"}[e.focus]
	}
	status := []string{fmt.Sprintf("%d/4 · %s", e.focus+1, step)}
	statusStyle := m.styles.formHint
	if d.notice != "" {
		// Always reserve one complete label/input pair and the action/help.
		wrapped := strings.Split(ansi.Wrap(label(d.notice), width, ""), "\n")
		limit := max(1, rows-len(l.lines)-2-2)
		if len(wrapped) > limit {
			wrapped[limit-1] = cellTruncate(strings.Join(wrapped[limit-1:], " "), width, m.tokens.marks.ellipsis)
			wrapped = wrapped[:limit]
		}
		status, statusStyle = wrapped, m.profileNoticeStyle()
	}
	pairs := min(len(e.fields), max(1, (rows-len(l.lines)-len(status)-2)/2))
	focus := min(e.focus, len(e.fields)-1)
	start := max(0, focus-pairs+1)
	end := min(len(e.fields), start+pairs)
	labels := []string{"Name *", "Working directory", "First command"}
	for i := start; i < end; i++ {
		style, prefix := m.styles.formHint, strings.Repeat(" ", lipgloss.Width(m.tokens.search.selected))
		if i == e.focus {
			style, prefix = m.styles.profileAction, m.tokens.search.selected
		}
		add(style, prefix+labels[i])
		l.hits = append(l.hits, profileHit{y: len(l.lines) - 1, index: i, right: width, action: "field"}, profileHit{y: len(l.lines), index: i, right: width, action: "field"})
		if i == e.focus {
			l.cursor = inputCursor(e.fields[i])
			if l.cursor != nil {
				l.cursor.Y += len(l.lines)
			}
		}
		add(m.styles.formText, inputView(e.fields[i]))
	}
	for _, line := range status {
		add(statusStyle, line)
	}
	button, buttonStyle := "Save preset", m.styles.tab
	if e.focus == len(e.fields) {
		buttonStyle = m.styles.tabActive
	}
	if d.busy {
		button, buttonStyle = "Saving…", m.styles.formHint
	}
	buttonView := buttonStyle.Render(button)
	if !d.busy {
		l.hits = append(l.hits, profileHit{y: len(l.lines), right: lipgloss.Width(buttonView), action: "save"})
	}
	add(m.styles.formText, buttonView)
	help := "Tab / Shift+Tab Move · Enter Next / Save · Ctrl+S Save · Esc Back"
	if lipgloss.Width(help) > width {
		help = "Tab Next · Ctrl+S Save · Esc Back"
	}
	if lipgloss.Width(help) > width {
		help = "Tab Next ^S Save Esc"
	}
	add(m.styles.formHint, help)
	return l
}
