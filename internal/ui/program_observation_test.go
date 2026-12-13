package ui

import (
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"testing"
	"time"
)

type nativeProgramFixture struct{ *workspaceFixture }

func (*nativeProgramFixture) SupportsProgramObservation() bool { return true }
func (*nativeProgramFixture) ObserveProgram(context.Context, session.Session) (terminal.ProgramObservation, error) {
	return terminal.ProgramObservation{}, nil
}
func TestReportedProgramStateOverridesQuietScreenAndKeepsWaitingIdentity(t *testing.T) {
	svc := &nativeProgramFixture{directDragFixture()}
	h := newWorkspaceHarness(t, svc)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	w := h.m.workspace
	s := w.tabs[w.active].session
	send := func(state uint8, revision, occurrence uint64) {
		frame := w.screen
		frame.Program = terminal.ProgramObservation{Available: true, State: state, Source: 3, Revision: revision, Occurrence: occurrence, OutputAgeMillis: ^uint64(0)}
		h.send(workspaceFrame{generation: w.generation, screen: frame})
	}
	send(2, 1, 1)
	if got := h.m.activityMark(s); got == "" || got == h.m.tokens.activityIdle {
		t.Fatal("reported working was treated as quiet/idle", got)
	}
	send(3, 2, 2)
	if !h.m.sessionNeedsAttention(s) {
		t.Fatal("reported blocked did not reach the session reminder")
	}
	if len(h.m.attention.items) != 1 {
		t.Fatal("expected one program reminder", h.m.attention.items)
	}
	id := h.m.attention.items[0].ID
	send(3, 3, 2)
	if len(h.m.attention.items) != 1 || h.m.attention.items[0].ID != id {
		t.Fatal("duplicate report replaced pending identity")
	}
	send(1, 4, 4)
	if h.m.sessionNeedsAttention(s) || h.m.activityMark(s) != h.m.tokens.activityIdle {
		t.Fatal("reported idle failed to clear original waiting state")
	}
}

func TestStaleBackgroundProgramReminderStaysPendingWithoutNavigation(t *testing.T) {
	svc := &nativeProgramFixture{directDragFixture()}
	h := newWorkspaceHarness(t, svc)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	source := h.m.sessions[1]
	now := time.Now()
	h.m.observeProgram(source, terminal.ProgramObservation{Available: true, State: 3, Source: 3, Revision: 2, Occurrence: 2}, now)
	key := activityKey(source)
	entry := h.m.program.entries[key]
	entry.at = now.Add(-activityFreshFor - time.Second)
	h.m.program.entries[key] = entry
	h.m.rebuildAttention()
	if len(h.m.attention.items) != 1 || h.m.attention.items[0].State != "pending" || h.m.attention.items[0].TerminalAvailable {
		t.Fatal("observation expiry resolved pending or granted navigation", h.m.attention.items)
	}
	h.m.attention.observedAt = now
	if h.m.attentionSnapshotAt(now).CanNavigate(h.m.attention.items[0], now) {
		t.Fatal("stale program observation granted navigation")
	}
	if h.m.programLabel(source) != "unknown" || h.m.activityMark(source) == h.m.tokens.activityIdle {
		t.Fatal("stale observation fabricated idle")
	}
	h.m.reconcilePrograms()
	if h.m.program.entries[key].item.ID == "" {
		t.Fatal("stale unresolved report discarded")
	}
}
func TestViewingAndSnoozingNativeWaitingDoNotResolveOrReplayIt(t *testing.T) {
	svc := &nativeProgramFixture{directDragFixture()}
	h := newWorkspaceHarness(t, svc)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	source := h.m.sessions[0]
	now := time.Now()
	value := terminal.ProgramObservation{Available: true, State: 3, Source: 3, Revision: 2, Occurrence: 2}
	h.m.observeProgram(source, value, now)
	id := h.m.attention.items[0].ID
	h.m.viewProgramItem(id, now)
	h.m.snoozeProgramItem(id, time.Minute, now)
	value.Revision = 3
	h.m.observeProgram(source, value, time.Now())
	item := h.m.attention.items[0]
	if item.ID != id || item.State != "pending" || item.ViewedAt == nil || item.SnoozedUntil == nil || item.ReminderDue(now) {
		t.Fatal("heartbeat lost waiting lifecycle", item)
	}
	h.m.snoozeProgramItem(id, 0, now)
	h.m.rebuildAttention()
	if !h.m.sessionNeedsAttention(source) {
		t.Fatal("unsnooze did not restore original waiting item")
	}
	value.State = 2
	value.Revision = 4
	value.Occurrence = 4
	h.m.observeProgram(source, value, time.Now())
	if len(h.m.attention.items) != 0 {
		t.Fatal("resumed program kept waiting item")
	}
	value.State = 3
	value.Revision = 2
	value.Occurrence = 2
	h.m.observeProgram(source, value, time.Now())
	if len(h.m.attention.items) != 0 {
		t.Fatal("late report revived original waiting")
	}
	old := source
	old.RunID = "old-run"
	h.m.observeProgram(old, value, time.Now())
	if len(h.m.attention.items) != 0 {
		t.Fatal("old Run gained program state")
	}
}

func TestViewingBellAcknowledgesOnlyObservedBellNotProgramWaiting(t *testing.T) {
	svc := &nativeProgramFixture{directDragFixture()}
	h := newWorkspaceHarness(t, svc)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	source := h.m.sessions[0]
	v := terminal.ProgramObservation{Available: true, Bell: 1}
	h.m.observeProgram(source, v, time.Now())
	v.Bell = 2
	h.m.observeProgram(source, v, time.Now())
	if len(h.m.attention.items) != 1 {
		t.Fatal("new BEL missing")
	}
	h.m.viewProgramItem(h.m.attention.items[0].ID, time.Now())
	h.m.rebuildAttention()
	if len(h.m.attention.items) != 0 {
		t.Fatal("inspected bell kept permanent pending item")
	}
	h.m.observeProgram(source, v, time.Now())
	if len(h.m.attention.items) != 0 {
		t.Fatal("same BEL reappeared")
	}
	v.Bell = 3
	h.m.observeProgram(source, v, time.Now())
	if len(h.m.attention.items) != 1 {
		t.Fatal("new BEL lost")
	}
	v.State = 3
	v.Source = 3
	v.Revision = 1
	v.Occurrence = 1
	h.m.observeProgram(source, v, time.Now())
	h.m.viewProgramItem(h.m.attention.items[0].ID, time.Now())
	h.m.rebuildAttention()
	if len(h.m.attention.items) != 1 || h.m.attention.items[0].State != "pending" {
		t.Fatal("viewing resolved program waiting")
	}
}
