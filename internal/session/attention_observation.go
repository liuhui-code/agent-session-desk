package session

import "time"

// AttentionFreshFor bounds observation/navigation authority, not Agent readiness.
// Re-rendering or republishing a snapshot must never advance ObservedAt.
const AttentionFreshFor = 15 * time.Second

type ObservationFreshness uint8

const (
	ObservationUnavailable ObservationFreshness = iota
	ObservationFresh
	ObservationStale
)

type StreamHealth uint8

const (
	StreamUnobserved StreamHealth = iota
	StreamConnected
	StreamFailed
	StreamSynchronizing
)

// StreamObservation concerns one original pane, never every Session in a scope.
type StreamObservation struct {
	Source Session
	Health StreamHealth
}

// SessionActivity summarizes current rows, including unopened/background Runs.
// Idle counts display-idle/quiet observations, not Agent readiness. ValidUntil
// bounds the oldest idle observation; missing evidence never counts as idle.
type SessionActivity struct {
	Total, Idle int
	ValidUntil  time.Time
}

// AttentionSnapshot keeps metadata freshness separate from terminal health,
// display activity and pending evidence. It grants no Agent input authority.
type AttentionSnapshot struct {
	Items           []AttentionItem
	ObservedAt      time.Time
	Freshness       ObservationFreshness
	Stream          StreamObservation
	Activity        SessionActivity
	HTTPUnavailable bool
}

func (s AttentionSnapshot) SourceAvailable(item AttentionItem) bool {
	return !s.HTTPUnavailable || item.Origin == nil || item.Origin.Adapter != "http-question-v1"
}

func (s AttentionSnapshot) EffectiveFreshness(now time.Time) ObservationFreshness {
	if s.ObservedAt.IsZero() || now.Before(s.ObservedAt) || !now.Before(s.ObservedAt.Add(AttentionFreshFor)) {
		return ObservationUnavailable
	}
	if s.Freshness != ObservationFresh && s.Freshness != ObservationStale {
		return ObservationUnavailable
	}
	return s.Freshness
}

func (s AttentionSnapshot) Clone() AttentionSnapshot {
	s.Items = append([]AttentionItem(nil), s.Items[:min(len(s.Items), MaxAttentionItems)]...)
	return s
}

func (s AttentionSnapshot) TargetAvailable(item AttentionItem) bool {
	t := s.Stream.Source
	return s.SourceAvailable(item) && item.TerminalAvailable && !((s.Stream.Health == StreamFailed || s.Stream.Health == StreamSynchronizing) &&
		t.ID == item.Source.ID && t.RunID == item.Source.RunID && t.BackendID == item.Source.BackendID)
}

// Callers select an item from their current snapshot; successful navigation
// still requires Manager/OpenAttention to revalidate its ID/version/Run.
func (s AttentionSnapshot) CanNavigate(item AttentionItem, now time.Time) bool {
	return s.EffectiveFreshness(now) == ObservationFresh && item.ReminderDue(now) && s.TargetAvailable(item)
}
