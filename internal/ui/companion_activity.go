package ui

import (
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

// Aggregate current rows, never Tabs, visible sidebar rows or cached old Runs.
// This is display activity only; it cannot authorize delivery or approval.
func (m *Model) companionActivityAt(now time.Time) session.SessionActivity {
	a := session.SessionActivity{Total: len(m.sessions), ValidUntil: m.attention.observedAt.Add(session.AttentionFreshFor)}
	if m.listErr != nil || m.attaching || m.closed {
		return a
	}
	for _, s := range m.sessions {
		if s.TerminalState != session.TerminalAvailable || s.PaneExit != nil {
			continue
		}
		until := time.Time{}
		if e, ok := m.programCurrent(s, now); ok {
			if e.value.Incomplete || !(e.value.State == 1 || e.value.State == 4 ||
				e.value.State == 0 && (e.changed.IsZero() || now.Sub(e.changed) >= activityQuiet)) {
				continue
			}
			until = e.at.Add(activityFreshFor)
			if now.After(until) {
				// programCurrent retains applied evidence only on the original
				// healthy supervised connection. Metadata still bounds this view.
				until = a.ValidUntil
			}
			if e.value.Source == 2 {
				until = minDeadline(until, e.reportAt.Add(activityFreshFor))
			}
		} else if !m.hasProgramObserver() {
			e, ok := m.activity.entries[activityKey(s)]
			if !ok || e.seen.IsZero() || now.Before(e.seen) || now.Sub(e.seen) >= activityFreshFor || e.moving(now) {
				continue
			}
			until = e.seen.Add(activityFreshFor)
		} else {
			continue
		}
		if !now.Before(until) {
			continue
		}
		a.Idle++
		a.ValidUntil = minDeadline(a.ValidUntil, until)
	}
	return a
}

func minDeadline(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}
