package ui

import (
	"context"
	"errors"
	"time"

	tea "charm.land/bubbletea/v2"
)

type discoveryRetry struct {
	delay time.Duration
	after time.Time
}

func (r *discoveryRetry) record(err error, now time.Time) {
	if err == nil {
		*r = discoveryRetry{}
		return
	}
	r.delay = min(16*time.Second, max(2*time.Second, 2*r.delay))
	r.after = now.Add(r.delay)
}

// Delay only timer-driven discovery. Explicit refresh and reconciliation
// continue to share loadSessions' single in-flight query.
func (m *Model) pollDiscovery(now time.Time) tea.Cmd {
	if now.Before(m.discoveryRetry.after) {
		return nil
	}
	return m.loadSessions()
}

func (m *Model) discoveryNotice() string {
	if errors.Is(m.listErr, context.DeadlineExceeded) {
		return "Session list timed out · retrying automatically"
	}
	return "Backend state unknown: " + label(m.listErr.Error())
}

func (m *Model) schedulePoll() tea.Cmd {
	if m.pollPending || m.attaching || m.closed {
		return nil
	}
	m.pollPending = true
	generation := m.pollGeneration
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return pollMsg{generation} })
}
