package ui

import (
	tea "charm.land/bubbletea/v2"
	"time"
)

func (m *Model) schedulePoll() tea.Cmd {
	if m.pollPending || m.attaching || m.closed {
		return nil
	}
	m.pollPending = true
	generation := m.pollGeneration
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return pollMsg{generation} })
}
