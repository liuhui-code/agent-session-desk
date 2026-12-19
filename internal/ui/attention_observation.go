package ui

import (
	"slices"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func (m *Model) attentionSnapshotAt(now time.Time) session.AttentionSnapshot {
	s := session.AttentionSnapshot{Items: m.attention.items, ObservedAt: m.attention.observedAt, Freshness: session.ObservationFresh}
	s.HTTPUnavailable = m.attention.read.httpEnabled && !m.attention.read.httpHealthy
	s.Activity = m.companionActivityAt(now)
	if m.listErr != nil || m.attaching || m.attention.read.failed ||
		(s.HTTPUnavailable && !slices.ContainsFunc(s.Items, s.SourceAvailable)) {
		s.Freshness = session.ObservationStale
	}
	if m.closed {
		s.Freshness = session.ObservationUnavailable
	}
	if w := m.workspace; w != nil && w.active >= 0 && w.active < len(w.tabs) && sameRun(w.streamSource, w.tabs[w.active].session) && w.streamSource.BackendID == w.tabs[w.active].session.BackendID {
		s.Stream.Source = w.streamSource
		if w.err != nil {
			s.Stream.Health = session.StreamFailed
		} else if w.conn != nil && terminal.SynchronizationPending(w.conn) {
			s.Stream.Health = session.StreamSynchronizing
		} else if w.conn != nil && !w.busy {
			s.Stream.Health = session.StreamConnected
		}
	}
	s.Freshness = s.EffectiveFreshness(now)
	return s
}

func (m *Model) publishAttention() {
	if m.attentionObserver != nil {
		m.attentionObserver(m.attentionSnapshotAt(time.Now()).Clone())
	}
}
