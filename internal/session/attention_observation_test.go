package session

import (
	"testing"
	"time"
)

func TestAttentionSnapshotFreshnessCannotBeRenewedByRepublishing(t *testing.T) {
	now := time.Unix(1700000000, 0)
	s := AttentionSnapshot{ObservedAt: now, Freshness: ObservationFresh}
	if s.EffectiveFreshness(now) != ObservationFresh {
		t.Fatal("fresh read not usable")
	}
	s.Freshness = ObservationStale
	if s.EffectiveFreshness(now.Add(time.Second)) != ObservationStale {
		t.Fatal("single failed read lost last observation")
	}
	if s.EffectiveFreshness(now.Add(AttentionFreshFor)) != ObservationUnavailable {
		t.Fatal("expired last observation retained authority")
	}
	s.Freshness = ObservationFresh
	if s.EffectiveFreshness(now.Add(AttentionFreshFor+time.Second)) != ObservationUnavailable {
		t.Fatal("republish extended last-good time")
	}
	if s.EffectiveFreshness(now.Add(-time.Second)) != ObservationUnavailable {
		t.Fatal("future observation trusted")
	}
}

func TestAttentionNavigationUsesFreshnessAndExactFailedTarget(t *testing.T) {
	now := time.Now()
	source := Session{ID: "session", RunID: "run", BackendID: "pane"}
	item := AttentionItem{AttentionEvent: AttentionEvent{State: "pending"}, Source: source, TerminalAvailable: true}
	s := AttentionSnapshot{ObservedAt: now, Freshness: ObservationFresh, Stream: StreamObservation{Source: source, Health: StreamFailed}}
	if s.CanNavigate(item, now) {
		t.Fatal("failed target still authorized")
	}
	for _, field := range []string{"session", "run", "pane"} {
		target := source
		switch field {
		case "session":
			target.ID = "other"
		case "run":
			target.RunID = "other"
		case "pane":
			target.BackendID = "other"
		}
		s.Stream.Source = target
		if !s.CanNavigate(item, now) {
			t.Fatal("unrelated failed target poisoned this item", field)
		}
	}
	s.Freshness = ObservationStale
	if s.CanNavigate(item, now) {
		t.Fatal("stale read authorized")
	}
	s.Freshness = ObservationFresh
	item.State = "invalidated"
	if s.CanNavigate(item, now) {
		t.Fatal("ended Run prompt authorized")
	}
}

func TestSynchronizingTargetPausesOnlyItsOwnNavigationAndPreservesPending(t *testing.T) {
	now := time.Now()
	source := Session{ID: "s", RunID: "r", BackendID: "pane"}
	item := AttentionItem{AttentionEvent: AttentionEvent{State: "pending"}, Source: source, TerminalAvailable: true}
	observation := AttentionSnapshot{ObservedAt: now, Freshness: ObservationFresh, Stream: StreamObservation{Health: StreamSynchronizing, Source: source}, Items: []AttentionItem{item}}
	if observation.CanNavigate(item, now) || observation.Items[0].State != "pending" {
		t.Fatal("recovery resolved or authorized original prompt")
	}
	item.Source.RunID = "different"
	if !observation.CanNavigate(item, now) {
		t.Fatal("unrelated Run poisoned")
	}
}
