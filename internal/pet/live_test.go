package pet

import (
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func liveItem(id, kind string) session.AttentionItem {
	return session.AttentionItem{AttentionEvent: session.AttentionEvent{ID: strings.Repeat(id, 32), Version: 1, Kind: kind, State: "pending", Title: "existing blocking prompt"}, TerminalAvailable: true}
}

func TestLivePetUsesExistingPendingAndViewedNeverClearsIt(t *testing.T) {
	a, b := liveItem("a", "approval"), liveItem("b", "question")
	model := project([]session.AttentionItem{a, b}, true)
	if model.Kind != Approval || model.Count != 2 || model.Label() != "WAIT" {
		t.Fatalf("projection %+v %q", model, model.Label())
	}
	now := time.Now()
	a.ViewedAt = &now
	b.ViewedAt = &now
	model = project([]session.AttentionItem{a, b}, true)
	if model.Count != 2 || model.Label() == "DEMO" {
		t.Fatal("viewed request became resolved or simulated")
	}
	a.State = "resolved"
	model = project([]session.AttentionItem{a, b}, true)
	if model.Kind != Question || model.Count != 1 {
		t.Fatal("source resolution not reflected")
	}
	model = project([]session.AttentionItem{a, b}, false)
	if model.Kind != Question || model.Count != 1 || model.Label() != "WAIT?" {
		t.Fatal("unavailable observation resolved/hid pending or claimed freshness")
	}
	b.State = "invalidated"
	model = project([]session.AttentionItem{a, b}, true)
	if model.Kind != Idle || model.Count != 0 || model.Label() != "FREE" {
		t.Fatal("closed source retained an active marker")
	}
}

func TestLivePetClickOnlyRequestsExactNavigationAndDoesNotMutatePending(t *testing.T) {
	var requests []Activation
	c := NewCompanion(func(a Activation) { requests = append(requests, a) })
	a, b := liveItem("a", "approval"), liveItem("b", "question")
	now := time.Now()
	a.ViewedAt = &now
	items := []session.AttentionItem{a, b}
	c.Publish(knownObservation(items, true))
	items[1].State = "resolved"
	if !c.Activate() {
		t.Fatal("pending activation missing")
	}
	if len(requests) != 1 || requests[0].ID != b.ID || requests[0].Version != b.Version {
		t.Fatal("click lost request identity/version")
	}
	if view := c.snapshot(); projectObservation(view, time.Now()).Count != 2 {
		t.Fatal("navigation cleared pending or retained caller slice")
	}
	c.Publish(knownObservation([]session.AttentionItem{a, b}, false))
	if !c.Activate() || len(requests) != 2 || requests[1] != (Activation{}) {
		t.Fatal("stale view must restore only the workbench, without authorizing item navigation")
	}
}

func TestInferredFormPetProjectionAndCoalescedActivation(t *testing.T) {
	var clicks []Activation
	c := NewCompanion(func(a Activation) { clicks = append(clicks, a) })
	item := liveItem("a", "question")
	item.Inferred = true
	wakes := 0
	c.setWake(func() { wakes++ })
	_ = c.snapshot()
	for range 1000 {
		c.Publish(knownObservation([]session.AttentionItem{item}, true))
	}
	if wakes != 2 {
		t.Fatalf("unbounded wakes %d", wakes)
	}
	view := c.snapshot()
	m := projectObservation(view, time.Now())
	if m.Label() != "WAIT?" || m.Kind != Question || m.Count != 1 {
		t.Fatalf("inference not marked: %+v %q", m, m.Label())
	}
	c.Activate()
	if len(clicks) != 1 || clicks[0].ID != item.ID {
		t.Fatal("lost navigation identity")
	}
	if c.snapshot().Items[0].State != "pending" {
		t.Fatal("click resolved inference")
	}
	explicit := liveItem("b", "approval")
	m = project([]session.AttentionItem{item, explicit}, true)
	if m.Kind != Approval || m.Count != 2 || m.Label() != "WAIT?" {
		t.Fatal("mixed priority/source ambiguity lost")
	}
	c.Publish(knownObservation(nil, true))
	if m := project(c.snapshot().Items, true); m.Label() != "FREE" {
		t.Fatal("clear didn't reach pet")
	}
}
