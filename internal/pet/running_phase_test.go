package pet

import (
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func TestRunningPhaseLoopsAndKeepsNativeBlink(t *testing.T) {
	m := Model{Kind: Running}
	for n := range 13 {
		if got := m.RunningFrame(); got != n%4 {
			t.Fatalf("tick=%d frame=%d want=%d", n, got, n%4)
		}
		if m.Cell() != 0 || m.Label() != "RUN" || m.blink != (n%2 == 1) {
			t.Fatal("appearance phase changed caption or native cat behavior")
		}
		m.Tick()
	}
	for _, kind := range []Kind{Idle, Approval, Question, Unknown, Sync} {
		m.Kind = kind
		for range 5 {
			m.Tick()
			if m.RunningFrame() != 0 {
				t.Fatal("writing phase leaked into another state", kind)
			}
		}
	}
}

func TestRunningPhaseSurvivesObservationsAndResetsOnStateChange(t *testing.T) {
	now := time.Now()
	view := session.AttentionSnapshot{ObservedAt: now, Freshness: session.ObservationFresh, Stream: session.StreamObservation{Health: session.StreamConnected}, Activity: session.SessionActivity{Total: 1, Idle: 0}}
	m := projectObservation(view, now)
	for range 3 {
		m.Tick()
	}
	for range 8 {
		if m.acceptObservation(view, now) || m.RunningFrame() != 3 {
			t.Fatal("unchanged observation restarted writing")
		}
	}
	view.Items = []session.AttentionItem{liveItem("writing-interrupted", "approval")}
	if !m.acceptObservation(view, now) || m.Kind != Approval || m.RunningFrame() != 0 || m.Label() != "WAIT" {
		t.Fatal("writing overrode human attention")
	}
	view.Items = nil
	if !m.acceptObservation(view, now) || m.RunningFrame() != 0 {
		t.Fatal("resolved attention resumed an old writing phase")
	}
	view.Activity.Total, view.Activity.Idle = 0, 0
	if !m.acceptObservation(view, now) || m.Kind != Idle || m.RunningFrame() != 0 {
		t.Fatal("idle did not stop writing")
	}
	view.Activity.Total = 1
	if !m.acceptObservation(view, now) || m.Kind != Running || m.RunningFrame() != 0 {
		t.Fatal("new run did not start at first frame")
	}
	m.Tick()
	m.Kind, m.idleUntil, m.observedAt = Idle, now, now
	m.Age(now)
	if m.Kind != Running || m.RunningFrame() != 0 {
		t.Fatal("expired idle observation resumed an old writing phase")
	}
}
