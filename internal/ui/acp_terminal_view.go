package ui

import (
	"fmt"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func (m *acpTerminalModel) View() tea.View {
	var view tea.View
	view.AltScreen = true
	view.ReportFocus = true
	if m.width < 1 || m.height < 1 {
		return view
	}
	draft, cursor := inputFrame(m.draft)
	if m.validCandidate() {
		ghost := cellTruncate(m.candidate.text, m.suggestionWidth(), m.tokens.marks.ellipsis)
		dim := lipgloss.NewStyle().Foreground(m.tokens.colors.dim).Inline(true)
		draft = m.draft.Styles().Focused.Prompt.Render(m.draft.Prompt) + dim.Render(ghost)
	}
	rows := make([]string, m.height)
	// The last row shows the live session state when there is room.
	draftRow := max(0, m.height-2)
	transcript := m.displayTranscript()
	lines := strings.Split(ansi.Hardwrap(transcript, m.width, true), "\n")
	lines = lines[max(0, len(lines)-draftRow):]
	for index, text := range lines {
		rows[draftRow-len(lines)+index] = cellTruncate(text, m.width, "")
	}
	rows[draftRow] = cellTruncate(draft, m.width, "")
	if m.height >= 2 {
		rows[m.height-1] = cellTruncate(m.footer(), m.width, m.tokens.marks.ellipsis)
	}
	view.SetContent(strings.Join(rows, "\n"))
	if cursor != nil && cursor.X < m.width && m.focused && (m.live() || m.opening) {
		cursor.Y = draftRow
		view.Cursor = cursor
	}
	return view
}

func (m *acpTerminalModel) footer() string {
	if m.opening {
		return "Opening ACP session"
	}
	if m.sessionTag == "" {
		return m.status
	}
	status := fmt.Sprintf("ACP %s | %s | Submitted %d | Completed %d", m.sessionTag, m.status, m.requests, m.completed)
	if m.copyNotice != "" {
		status += " | " + m.copyNotice
	}
	if m.validCandidate() {
		if ansi.StringWidth(m.candidate.text) <= m.suggestionWidth() {
			return status + " | F2 fill | F3 copy"
		}
		return status + " | F3 copy"
	}
	return status
}

func (m *acpTerminalModel) remember(turn acpTerminalTurn) {
	if len(m.turns) == acpTerminalTurnLimit {
		copy(m.turns, m.turns[1:])
		m.turns = m.turns[:len(m.turns)-1]
	}
	m.turns = append(m.turns, turn)
}

func (m *acpTerminalModel) displayTranscript() string {
	var display strings.Builder
	for _, turn := range m.turns {
		if display.Len() > 0 {
			display.WriteByte('\n')
		}
		fmt.Fprint(&display, "You: ", turn.input, "\n")
		if turn.err != nil {
			display.WriteString("ACP turn failed.")
		} else {
			fmt.Fprint(&display, "Agent: ", turn.answer)
		}
	}
	return display.String()
}

func terminalACPText(text string) string {
	return acpPrefix(strings.Map(func(r rune) rune {
		if r == '\n' {
			return r
		}
		if r == '\t' || r == '\r' {
			return ' '
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, ansi.Strip(text)), 16<<10)
}
