package pet

import (
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/ui"
	"testing"
	"time"
)

func knownObservation(items []session.AttentionItem, known bool) session.AttentionSnapshot {
	s := session.AttentionSnapshot{Items: items}
	if known {
		s.ObservedAt = time.Now()
		s.Freshness = session.ObservationFresh
	}
	return s
}

func project(items []session.AttentionItem, known bool) Model {
	return projectObservation(knownObservation(items, known), time.Now())
}

func TestTransientObservationFailurePreservesLastObservationWithoutLINK(t *testing.T) {
	now := time.Now()
	s := session.AttentionSnapshot{ObservedAt: now, Freshness: session.ObservationStale}
	m := projectObservation(s, now.Add(time.Second))
	if m.Kind != Idle || m.Label() != "FREE?" {
		t.Fatalf("short observation failure became lost connection: %+v %s", m, m.Label())
	}
}

func TestObservationExpiryPreservesPendingAndCannotAuthorizeActivation(t *testing.T) {
	now := time.Now()
	item := liveItem("a", "approval")
	view := session.AttentionSnapshot{Items: []session.AttentionItem{item}, ObservedAt: now, Freshness: session.ObservationFresh}
	m := projectObservation(view, now)
	if m.Label() != "WAIT" {
		t.Fatal(m)
	}
	m.Age(now.Add(session.AttentionFreshFor))
	if m.Kind != Approval || m.Count != 1 || m.Label() != "WAIT?" {
		t.Fatal("aging cleared or hid pending", m)
	}
	var requests []Activation
	c := NewCompanion(func(a Activation) { requests = append(requests, a) })
	view.ObservedAt = now.Add(-session.AttentionFreshFor)
	c.Publish(view)
	c.Activate()
	if len(requests) != 1 || requests[0] != (Activation{}) {
		t.Fatal("expired snapshot navigated", requests)
	}
	if c.snapshot().Items[0].State != "pending" {
		t.Fatal("activation resolved stale prompt")
	}
}

func TestConfirmedFailureOnlyDisablesItsOwnRun(t *testing.T) {
	a, b := liveItem("a", "approval"), liveItem("b", "question")
	a.Source = session.Session{ID: "a", RunID: "run-a", BackendID: "pane-a"}
	b.Source = session.Session{ID: "b", RunID: "run-b", BackendID: "pane-b"}
	view := knownObservation([]session.AttentionItem{a, b}, true)
	view.Stream = session.StreamObservation{Source: a.Source, Health: session.StreamFailed}
	m := projectObservation(view, time.Now())
	if m.Kind != Approval || m.Count != 2 || m.Label() != "WAIT?" {
		t.Fatal("one failed stream hid pending", m)
	}
	var requests []Activation
	c := NewCompanion(func(a Activation) { requests = append(requests, a) })
	c.Publish(view)
	c.Activate()
	if len(requests) != 1 || requests[0].ID != b.ID {
		t.Fatal("failure poisoned reachable peer or selected failed run", requests)
	}
	view.Items = nil
	if m := projectObservation(view, time.Now()); m.Label() != "LINK" {
		t.Fatal("confirmed stream failure hidden", m)
	}
}

func TestNativeAgingCannotKeepEmptyFREEForever(t *testing.T) {
	now := time.Now()
	m := projectObservation(session.AttentionSnapshot{ObservedAt: now, Freshness: session.ObservationStale}, now)
	if m.Label() != "FREE?" {
		t.Fatal(m)
	}
	m.Age(now.Add(session.AttentionFreshFor))
	if m.Label() != "SYNC" {
		t.Fatal("stalled/hidden observer kept old FREE", m)
	}
}

func TestUnchangedFreshObservationRenewsTimeWithoutPaintOrBlinkReset(t *testing.T) {
	now := time.Now()
	view := session.AttentionSnapshot{ObservedAt: now, Freshness: session.ObservationFresh}
	m := projectObservation(view, now)
	m.blink = true
	view.ObservedAt = now.Add(10 * time.Second)
	if m.acceptObservation(view, view.ObservedAt) || !m.blink {
		t.Fatal("unchanged snapshot repainted or reset blink")
	}
	m.Age(now.Add(session.AttentionFreshFor))
	if m.Label() != "FREE" {
		t.Fatal("new read time was not retained", m)
	}
	m.Age(view.ObservedAt.Add(session.AttentionFreshFor))
	if m.Label() != "SYNC" {
		t.Fatal("new deadline not respected", m)
	}
}

func TestStaleCaptionsFitExistingDesignTokens(t *testing.T) {
	for _, dpi := range []int{96, 144, 192, 384} {
		tokens := ui.PetDesignAtDPI(dpi)
		for _, m := range []Model{{Kind: Sync}, {Kind: Idle, Uncertain: true}, {Kind: Question, Count: 99, Uncertain: true}} {
			if (len(m.Label())*6-1)*tokens.CaptionScale > tokens.CaptionWidth {
				t.Fatal("stale label overflow", dpi, m.Label())
			}
		}
	}
}

func BenchmarkObservationProjection(b *testing.B) {
	items := make([]session.AttentionItem, session.MaxAttentionItems)
	for i := range items {
		items[i] = liveItem("a", "question")
	}
	now := time.Now()
	view := session.AttentionSnapshot{Items: items, ObservedAt: now, Freshness: session.ObservationStale}
	b.ReportAllocs()
	var result Model
	for b.Loop() {
		result = projectObservation(view, now)
	}
	if result.Count != session.MaxAttentionItems {
		b.Fatal("projection lost pending count")
	}
}
