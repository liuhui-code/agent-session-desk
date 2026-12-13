package ui

import (
	"context"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestCompanionSnapshotIncludesAllSessionActivityNotOnlyOpenTabs(t *testing.T) {
	m := New(context.Background(), &nativeProgramFixture{directDragFixture()})
	defer m.Close()
	m.sessions = sampleSessions()
	m.attention.observedAt = time.Now()
	var last session.AttentionSnapshot
	m.attentionObserver = func(s session.AttentionSnapshot) { last = s }
	quiet := terminal.ProgramObservation{Available: true, OutputAgeMillis: ^uint64(0)}
	m.observeProgram(m.sessions[0], quiet, time.Now())
	if last.Activity.Total != 2 || last.Activity.Idle != 1 {
		t.Fatal("missing background session counted as idle", last.Activity)
	}
	m.observeProgram(m.sessions[1], quiet, time.Now())
	if last.Activity.Idle != 2 || last.Activity.ValidUntil.IsZero() {
		t.Fatal("all quiet not published", last.Activity)
	}
	quiet.State, quiet.Source, quiet.Revision, quiet.Occurrence = 2, 3, 1, 1
	m.observeProgram(m.sessions[1], quiet, time.Now())
	if last.Activity.Idle != 1 {
		t.Fatal("background work not published", last.Activity)
	}
	quiet.State, quiet.Revision, quiet.Occurrence = 3, 2, 2
	m.observeProgram(m.sessions[1], quiet, time.Now())
	if len(last.Items) != 1 || last.Items[0].State != "pending" {
		t.Fatal("background waiting missing", last)
	}
}

func TestCompanionIdleRequiresCurrentCompleteObservationForEveryRun(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		name                        string
		state                       uint8
		incomplete, stale, replaced bool
		want                        int
	}{
		{"quiet", 0, false, false, false, 2},
		{"idle", 1, false, false, false, 2},
		{"done", 4, false, false, false, 2},
		{"working", 2, false, false, false, 1},
		{"waiting", 3, false, false, false, 1},
		{"error", 5, false, false, false, 1},
		{"paused", 6, false, false, false, 1},
		{"incomplete", 1, true, false, false, 1},
		{"stale", 1, false, true, false, 1},
		{"new-run", 1, false, false, true, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := New(context.Background(), &nativeProgramFixture{directDragFixture()})
			defer m.Close()
			m.sessions = sampleSessions()
			m.attention.observedAt = now
			for _, s := range m.sessions {
				m.observeProgram(s, terminal.ProgramObservation{Available: true, State: 1, OutputAgeMillis: ^uint64(0)}, now)
			}
			s := m.sessions[1]
			e := m.program.entries[activityKey(s)]
			e.value.State, e.value.Incomplete = tc.state, tc.incomplete
			if tc.stale {
				e.at = now.Add(-activityFreshFor)
			}
			m.program.entries[activityKey(s)] = e
			if tc.replaced {
				m.sessions[1].RunID = "new-run"
			}
			a := m.companionActivityAt(now)
			if a.Idle != tc.want {
				t.Fatalf("idle=%d want=%d", a.Idle, tc.want)
			}
		})
	}
}

func TestLegacyActivityPublishesWorkingAndQuietTransitions(t *testing.T) {
	m := New(context.Background(), nil)
	defer m.Close()
	m.sessions = sampleSessions()
	m.attention.observedAt = time.Now()
	m.activity.busy, m.activity.generation = true, 1
	var last session.AttentionSnapshot
	m.attentionObserver = func(s session.AttentionSnapshot) { last = s }
	samples := []activitySample{{key: activityKey(m.sessions[0]), ok: true}, {key: activityKey(m.sessions[1]), ok: true}}
	m.activityEvent(activityReceipt{generation: 1, samples: samples})
	if last.Activity.Total != 2 || last.Activity.Idle != 2 {
		t.Fatal(last.Activity)
	}
	samples[1].hash[0] = 1
	m.activityEvent(activityReceipt{generation: 1, samples: samples})
	if last.Activity.Idle != 1 {
		t.Fatal("output did not publish running", last.Activity)
	}
	e := m.activity.entries[samples[1].key]
	e.changed = time.Now().Add(-activityQuiet)
	m.activity.entries[samples[1].key] = e
	m.activityEvent(activityTick{})
	if last.Activity.Idle != 2 {
		t.Fatal("quiet tick did not publish free", last.Activity)
	}
}
