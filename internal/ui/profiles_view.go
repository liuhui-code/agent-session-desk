package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type profileHit struct {
	y, index, left, right int
	action                string
}
type profileFrame struct {
	content     string
	cursor      *tea.Cursor
	hits        []profileHit
	left, right int
}

// Every child occupies one physical row. Carets, mouse rectangles and launch
// visibility checks all consume this layout, rather than recounting strings.
type profileLayout struct {
	lines  []string
	hits   []profileHit
	cursor *tea.Cursor
}

func (m *Model) profileFits() bool {
	return m.width >= m.tokens.profiles.minWidth && m.height >= m.tokens.profiles.minHeight
}
func (m *Model) profileDimensions() (int, int, int) {
	width := max(1, min(m.width, m.tokens.profiles.preferredWidth))
	return width, max(0, width-m.styles.profileBox.GetHorizontalFrameSize()), max(0, m.height-m.styles.profileBox.GetVerticalFrameSize())
}
func (m *Model) sizeProfiles() {
	d := m.profiles.dialog
	if d == nil {
		return
	}
	_, width, _ := m.profileDimensions()
	sizeInput(&d.input, max(1, width))
	if d.editor != nil {
		for i := range d.editor.fields {
			sizeInput(&d.editor.fields[i], max(1, width))
		}
	}
}
func (m *Model) renderProfiles() (string, *tea.Cursor) {
	f := m.profilesFrame()
	return f.content, f.cursor
}
func (m *Model) profileRow(style lipgloss.Style, value string, width int) string {
	return style.Width(width).Render(cellTruncate(value, width, m.tokens.marks.ellipsis))
}
func (m *Model) profileNoticeStyle() lipgloss.Style {
	d := m.profiles.dialog
	switch {
	case d.busy:
		return m.styles.formHint
	case d.deleting:
		return m.styles.profileWarning
	case d.notice == "Preset saved" || d.notice == "Preset removed":
		return m.styles.profileAction
	default:
		return m.styles.formError
	}
}

func (m *Model) profilesFrame() profileFrame {
	if m.width < 1 || m.height < 1 || m.profiles.dialog == nil {
		return profileFrame{}
	}
	if !m.profileFits() {
		message := fmt.Sprintf("Need %d×%d", m.tokens.profiles.minWidth, m.tokens.profiles.minHeight)
		lines := []string{m.profileRow(m.styles.formTitle, "Profiles", m.width), m.profileRow(m.styles.formHint, message, m.width), m.profileRow(m.styles.formHint, "Esc Back", m.width)}
		return profileFrame{content: fitFrame(strings.Join(lines, "\n"), m.width, m.height)}
	}
	width, content, rows := m.profileDimensions()
	var layout profileLayout
	if m.profiles.dialog.editor != nil {
		layout = m.profileEditorLayout(content, rows)
	} else {
		layout = m.profileListLayout(content, rows)
	}
	box := m.styles.profileBox.Width(width).Render(strings.Join(layout.lines, "\n"))
	bw, bh := lipgloss.Size(box)
	x, y := max(0, (m.width-bw)/2), max(0, (m.height-bh)/2)
	left := x + m.styles.profileBox.GetBorderLeftSize() + m.tokens.profiles.paddingX
	top := y + m.styles.profileBox.GetBorderTopSize() + m.tokens.profiles.paddingY
	f := profileFrame{content: overlayLaunchDialog(fitFrame("", m.width, m.height), box, x, y, m.width, m.height), left: left, right: left + content}
	for _, hit := range layout.hits {
		hit.y += top
		hit.left += left
		hit.right += left
		f.hits = append(f.hits, hit)
	}
	if c := layout.cursor; c != nil && m.profiles.dialog.ready && !m.profiles.dialog.busy && !m.profiles.dialog.loading {
		c.X += left
		c.Y += top
		if c.X >= left && c.X < left+content && c.Y >= top && c.Y < top+len(layout.lines) {
			f.cursor = c
		}
	}
	return f
}

func (m *Model) profileListLayout(width, rows int) profileLayout {
	d := m.profiles.dialog
	l := profileLayout{}
	add := func(style lipgloss.Style, text string) { l.lines = append(l.lines, m.profileRow(style, text, width)) }
	add(m.styles.formTitle, "Profiles")
	l.cursor = inputCursor(d.input)
	if l.cursor != nil {
		l.cursor.Y += len(l.lines)
	}
	add(m.styles.formText, inputView(d.input))
	position := min(d.cursor+1, len(d.rows))
	status := fmt.Sprintf("%d/%d matches · %d presets", position, len(d.rows), len(d.library.Profiles))
	if lipgloss.Width(status) > width {
		status = fmt.Sprintf("%d/%d · %d presets", position, len(d.rows), len(d.library.Profiles))
	}
	statusStyle := m.styles.formHint
	if d.notice != "" {
		status, statusStyle = d.notice, m.profileNoticeStyle()
	}
	if d.loading {
		status, statusStyle = "Loading presets…", m.styles.formHint
	}
	add(statusStyle, status)
	// Three header and four footer rows stay pinned, including at 28×12.
	visible := min(m.tokens.profiles.maxResults, max(1, rows-len(l.lines)-4))
	start := max(0, d.cursor-visible+1)
	end := min(len(d.rows), start+visible)
	for i := start; i < end; i++ {
		style, prefix := m.styles.formText, strings.Repeat(" ", lipgloss.Width(m.tokens.search.selected))
		if i == d.cursor {
			style, prefix = m.styles.profileSelected, m.tokens.search.selected
		}
		l.hits = append(l.hits, profileHit{y: len(l.lines), index: i, right: width, action: "select"})
		add(style, prefix+label(d.library.Profiles[d.rows[i]].Name))
	}
	if len(d.rows) == 0 {
		empty := "No matching presets"
		if len(d.library.Profiles) == 0 {
			empty = "No presets yet"
		}
		if !d.ready {
			empty = "Presets unavailable"
		}
		if d.loading {
			empty = "Please wait…"
		}
		add(m.styles.formHint, empty)
	}
	dir, command := "Group/default directory", "Ordinary shell"
	if lipgloss.Width("cwd "+dir) > width {
		dir = "Group/default"
	}
	p, selected := m.selectedProfile()
	if selected {
		if p.Dir != "" {
			dir = p.Dir
		}
		if p.Command != "" {
			command = p.Command
		}
	} else {
		dir, command = "—", "—"
	}
	add(m.styles.formHint, "cwd "+label(dir))
	add(m.styles.formText, "cmd "+label(command))
	openLabel := "Enter Open new tab"
	action := openLabel + " · Esc Back"
	if lipgloss.Width(action) > width {
		openLabel = "Enter Open"
		action = openLabel + " · Esc Back"
	}
	if !selected || !d.ready {
		action = "Ctrl+N New · Esc Back"
	}
	if !d.ready {
		action = "Esc Back · Read only"
	}
	if d.deleting {
		action = "y Remove · Esc Cancel"
	}
	if d.busy {
		action = "Opening terminal…"
		if d.deleting {
			action = "Removing preset…"
		}
	}
	if selected && d.ready && !d.busy && !d.deleting {
		l.hits = append(l.hits, profileHit{y: len(l.lines), right: lipgloss.Width(openLabel), action: "open"})
	}
	add(m.styles.profileAction, action)
	help := "↑↓ Select · Ctrl+N New · Ctrl+E Edit · Del Remove"
	if lipgloss.Width(help) > width {
		help = "↑↓ Select · ^N New · ^E Edit · Del"
	}
	if lipgloss.Width(help) > width {
		help = "↑↓ ^N New ^E Edit Del"
	}
	if !d.ready {
		help = "Fix config; reopen"
	}
	if d.loading || d.busy {
		help = "Please wait for result"
	}
	add(m.styles.formHint, help)
	return l
}

func (m *Model) profileClick(msg tea.MouseClickMsg) tea.Cmd {
	if msg.Button != tea.MouseLeft {
		return nil
	}
	d := m.profiles.dialog
	if d.deleting {
		return nil
	}
	for _, hit := range m.profilesFrame().hits {
		if msg.Y != hit.y || msg.X < hit.left || msg.X >= hit.right {
			continue
		}
		switch hit.action {
		case "select":
			d.cursor = hit.index
		case "open":
			return m.launchProfile()
		case "field":
			return m.focusProfileField(hit.index)
		case "save":
			return m.saveProfileEditor()
		}
	}
	return nil
}
