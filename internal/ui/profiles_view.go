package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type profileHit struct {
	y, index int
	action   string
}
type profileFrame struct {
	content     string
	cursor      *tea.Cursor
	hits        []profileHit
	left, right int
}

func (m *Model) profileDimensions() (int, int, int) {
	width := max(1, min(m.width, m.tokens.search.preferredWidth))
	content := max(0, width-m.styles.searchBox.GetHorizontalFrameSize())
	rows := max(0, m.height-m.styles.searchBox.GetVerticalFrameSize())
	return width, content, rows
}
func (m *Model) sizeProfiles() {
	d := m.profiles.dialog
	if d == nil {
		return
	}
	_, width, _ := m.profileDimensions()
	sizeInput(&d.input, max(1, width-m.styles.searchInput.GetHorizontalFrameSize()))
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

func (m *Model) profilesFrame() profileFrame {
	if m.width < 1 || m.height < 1 || m.profiles.dialog == nil {
		return profileFrame{}
	}
	d := m.profiles.dialog
	width, content, maxRows := m.profileDimensions()
	var lines []string
	var cursor *tea.Cursor
	cursorRow := -1
	var hits []profileHit
	if d.editor != nil {
		lines = append(lines, m.styles.searchTitle.Render("Edit terminal preset"))
		labels := []string{"Name", "Working directory", "First command"}
		for i := range d.editor.fields {
			lines = append(lines, m.styles.formText.Render(labels[i]))
			if i == d.editor.focus {
				cursorRow = len(lines)
				cursor = inputCursor(d.editor.fields[i])
			}
			hits = append(hits, profileHit{y: len(lines), index: i, action: "field"})
			lines = append(lines, inputView(d.editor.fields[i]))
		}
		// Keep the focused input visible in short terminals using structural rows.
		footerRows := 1
		if d.notice != "" {
			footerRows++
		}
		budget := max(1, maxRows-footerRows)
		start := max(0, cursorRow-budget+1)
		end := min(len(lines), start+budget)
		lines = append([]string(nil), lines[start:end]...)
		var visibleHits []profileHit
		for _, hit := range hits {
			if hit.y >= start && hit.y < end {
				hit.y -= start
				visibleHits = append(visibleHits, hit)
			}
		}
		hits = visibleHits
		if cursorRow >= start && cursorRow < end {
			cursorRow -= start
		} else {
			cursor = nil
		}
		if d.notice != "" {
			lines = append(lines, m.styles.formError.Render(label(d.notice)))
		}
		footer := "Ctrl+S Save · Esc Cancel"
		if d.busy {
			footer = "Saving…"
		}
		hits = append(hits, profileHit{y: len(lines), action: "save"})
		style := m.styles.searchHint
		if d.editor.focus == len(d.editor.fields) {
			style = m.styles.searchSelected
		}
		lines = append(lines, style.Render(footer))
	} else {
		lines = append(lines, m.styles.searchTitle.Render("Terminal profiles"))
		cursorRow = len(lines)
		cursor = inputCursor(d.input)
		lines = append(lines, m.styles.searchInput.Width(content).Render(inputView(d.input)))
		notice := d.notice
		if d.loading {
			notice = "Loading presets…"
		}
		if notice != "" {
			lines = append(lines, m.styles.searchTip.Render(label(notice)))
		}
		visible := min(m.tokens.search.maxResults, max(0, maxRows-len(lines)-4))
		start := max(0, d.cursor-visible+1)
		end := min(len(d.rows), start+visible)
		for i := start; i < end; i++ {
			p := d.library.Profiles[d.rows[i]]
			style := m.styles.searchResult
			prefix := strings.Repeat(" ", lipgloss.Width(m.tokens.search.selected))
			if i == d.cursor {
				style = m.styles.searchSelected
				prefix = m.tokens.search.selected
			}
			hits = append(hits, profileHit{y: len(lines), index: i, action: "select"})
			lines = append(lines, style.Render(cellTruncate(prefix+p.Name, max(0, content-style.GetHorizontalFrameSize()), m.tokens.marks.ellipsis)))
		}
		dir, command := "Current group/default directory", "Ordinary shell"
		if p, ok := m.selectedProfile(); ok {
			if p.Dir != "" {
				dir = p.Dir
			}
			if p.Command != "" {
				command = p.Command
			}
		} else {
			dir = "No presets selected"
			command = "Ctrl+N creates a preset"
		}
		lines = append(lines, m.styles.formHint.Render("Directory: "+label(dir)), m.styles.formText.Render("Command: "+label(command)))
		action := "Enter Open new tab"
		if d.busy {
			action = "Opening terminal…"
		}
		if d.deleting {
			action = "y Remove preset · Esc Cancel"
		}
		hits = append(hits, profileHit{y: len(lines), action: "open"})
		lines = append(lines, m.styles.searchSelected.Render(action))
		help := "Ctrl+N New · Ctrl+E Edit · Del Remove · Esc Cancel"
		if lipgloss.Width(help) > content {
			help = "^N New · ^E Edit · Esc"
		}
		lines = append(lines, m.styles.searchHint.Render(help))
	}
	for i := range lines {
		lines[i] = fitFrame(lines[i], content, 1)
	}
	box := m.styles.searchBox.Width(width).Render(fitFrame(strings.Join(lines, "\n"), content, min(maxRows, len(lines))))
	bw, bh := lipgloss.Size(box)
	x, y := max(0, (m.width-bw)/2), max(0, (m.height-bh)/2)
	frame := profileFrame{content: overlayLaunchDialog(fitFrame("", m.width, m.height), box, x, y, m.width, m.height), left: x, right: x + bw}
	top := y + m.styles.searchBox.GetBorderTopSize() + m.tokens.search.paddingY
	for _, hit := range hits {
		if hit.y < maxRows {
			hit.y += top
			frame.hits = append(frame.hits, hit)
		}
	}
	if cursor != nil && !d.busy && !d.loading {
		cursor.X += x + m.styles.searchBox.GetBorderLeftSize() + m.tokens.search.paddingX
		cursor.Y += top + cursorRow
		if d.editor == nil {
			cursor.X += m.styles.searchInput.GetBorderLeftSize() + m.tokens.search.inputPaddingX
			cursor.Y += m.styles.searchInput.GetBorderTopSize() + m.tokens.search.inputPaddingY
		}
		if cursor.X >= m.width || cursor.Y >= m.height || cursor.Y >= y+bh-m.styles.searchBox.GetBorderBottomSize() {
			cursor = nil
		}
		frame.cursor = cursor
	}
	return frame
}
func (m *Model) profileClick(msg tea.MouseClickMsg) tea.Cmd {
	if msg.Button != tea.MouseLeft {
		return nil
	}
	d := m.profiles.dialog
	if d.deleting {
		return nil
	}
	frame := m.profilesFrame()
	if msg.X < frame.left || msg.X >= frame.right {
		return nil
	}
	for _, hit := range frame.hits {
		if msg.Y != hit.y {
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
