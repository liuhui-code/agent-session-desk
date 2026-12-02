package ui

import (
	tea "charm.land/bubbletea/v2"
	"errors"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

// The old diagnostic now protects the accepted separated observation contract.
func TestFailedRefreshPreservesLastObservationAndConnectedStream(t *testing.T) {
	h, _ := attentionUIFixture(t)
	w := h.m.workspace
	conn, source, active := w.conn, w.streamSource, w.active
	var updates []session.AttentionSnapshot
	h.m.attentionObserver = func(s session.AttentionSnapshot) { updates = append(updates, s) }
	for _, err := range []error{nil, errors.New("synthetic refresh failure"), nil} {
		h.send(sessionsMsg{generation: h.m.listGeneration, sessions: sampleSessions(), err: err})
		if w.conn != conn || w.err != nil || w.active != active || !sameRun(w.streamSource, source) || w.streamSource.BackendID != source.BackendID {
			t.Fatal("observation failure changed original stream", w.err)
		}
	}
	if len(updates) != 3 || updates[0].Freshness != session.ObservationFresh || updates[1].Freshness != session.ObservationStale || updates[2].Freshness != session.ObservationFresh {
		t.Fatal("fresh/stale/fresh lost", updates)
	}
	if !updates[0].ObservedAt.Equal(updates[1].ObservedAt) || updates[1].Stream.Health != session.StreamConnected {
		t.Fatal("failure renewed time or invented stream failure", updates)
	}
	// A form poll/visual publication cannot renew metadata observation time.
	h.m.attention.observedAt = time.Now().Add(-session.AttentionFreshFor)
	h.m.pollForms(time.Now())
	if updates[len(updates)-1].Freshness != session.ObservationUnavailable {
		t.Fatal("form poll renewed expired read")
	}
}

func TestExpiredReminderCannotNavigateThroughKeyboardOrPet(t *testing.T) {
	for _, entry := range []string{"keyboard", "pet"} {
		t.Run(entry, func(t *testing.T) {
			h, s := attentionUIFixture(t)
			h.send(sessionsMsg{generation: h.m.listGeneration, sessions: sampleSessions(), attention: []session.AttentionItem{s.item}})
			h.m.attention.observedAt = time.Now().Add(-session.AttentionFreshFor)
			if entry == "keyboard" {
				h.run(h.m.nextAttention())
			} else {
				h.send(AttentionActivate{ID: s.item.ID, Version: s.item.Version})
			}
			if h.m.attention.busy || h.m.workspace.active != 0 {
				t.Fatal("expired observation acquired navigation authority")
			}
		})
	}
}

func TestDelayedSuccessfulRefreshDoesNotRenewItsObservationTime(t *testing.T) {
	h, _ := attentionUIFixture(t)
	past := time.Now().Add(-session.AttentionFreshFor)
	h.send(sessionsMsg{generation: h.m.listGeneration, observedAt: past, sessions: sampleSessions()})
	snapshot := h.m.attentionSnapshotAt(time.Now())
	if snapshot.Freshness != session.ObservationUnavailable || !snapshot.ObservedAt.Equal(past) {
		t.Fatal("late receipt became a new observation", snapshot.Freshness, snapshot.ObservedAt, past)
	}
}

func TestLateAttentionOpenCannotNavigateAfterObservationExpires(t *testing.T) {
	h, s := attentionUIFixture(t)
	h.send(sessionsMsg{generation: h.m.listGeneration, sessions: sampleSessions(), attention: []session.AttentionItem{s.item}})
	gate := make(chan struct{})
	s.openGate = gate
	h.send(AttentionActivate{ID: s.item.ID, Version: s.item.Version})
	h.until(func() bool { s.mu.Lock(); defer s.mu.Unlock(); return s.visits == 1 })
	h.m.attention.observedAt = time.Now().Add(-session.AttentionFreshFor)
	close(gate)
	h.until(func() bool { return !h.m.attention.busy })
	if h.m.workspace.active != 0 {
		t.Fatal("late open result navigated from an expired observation")
	}
}

func TestStaleObservationKeepsOriginalTerminalInputUsable(t *testing.T) {
	h, s := attentionUIFixture(t)
	source := h.m.workspace.streamSource
	h.send(sessionsMsg{generation: h.m.listGeneration, err: errors.New("synthetic refresh failure")})
	h.send(tea.KeyPressMsg{Code: 'x', Text: "x"})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	s.mu.Lock()
	stream := s.streams[source.ID]
	s.mu.Unlock()
	stream.mu.Lock()
	defer stream.mu.Unlock()
	if len(stream.writes) != 1 || stream.writes[0] != "text:x" || h.m.workspace.err != nil {
		t.Fatal("metadata error blocked or replayed terminal input", stream.writes, h.m.workspace.err)
	}
}

func TestActualStreamFailurePublishesItsOriginalTargetImmediately(t *testing.T) {
	h, _ := attentionUIFixture(t)
	source := h.m.workspace.streamSource
	var updates []session.AttentionSnapshot
	h.m.attentionObserver = func(s session.AttentionSnapshot) { updates = append(updates, s) }
	h.m.failWorkspace(errors.New("synthetic stream failure"))
	if len(updates) != 1 || updates[0].Stream.Health != session.StreamFailed || !sameRun(updates[0].Stream.Source, source) || updates[0].Stream.Source.BackendID != source.BackendID {
		t.Fatalf("actual failure left pet with a healthy/ambiguous target: %+v", updates)
	}
}
