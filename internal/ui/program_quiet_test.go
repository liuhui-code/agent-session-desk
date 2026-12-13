package ui

import (
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"testing"
	"time"
)

func TestFreshQuietTerminalUsesNeutralDotWithoutInventingProgramIdle(t *testing.T) {
	svc := &nativeProgramFixture{directDragFixture()}
	h := newWorkspaceHarness(t, svc)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	source := h.m.sessions[0]
	v := terminal.ProgramObservation{Available: true, Output: 10, OutputAgeMillis: uint64(activityQuiet/time.Millisecond) + 1}
	h.m.observeProgram(source, v, time.Now())
	if got := h.m.activityMark(source); got != h.m.tokens.activityIdle {
		t.Fatalf("healthy quiet terminal marker=%q, want neutral dot", got)
	}
	if h.m.programLabel(source) != "quiet" {
		t.Fatal("quiet terminal label does not distinguish program readiness", h.m.programLabel(source))
	}
	if h.m.program.entries[activityKey(source)].value.State != 0 || len(h.m.attention.items) != 0 {
		t.Fatal("visual quiet fabricated program idle or attention")
	}
	v.Output++
	v.OutputAgeMillis = 0
	h.m.observeProgram(source, v, time.Now())
	if h.m.activityMark(source) == h.m.tokens.activityIdle || h.m.programLabel(source) != "output" {
		t.Fatal("real new output did not show activity")
	}
	v.Source = 3
	v.State = 2
	v.Revision = 1
	v.Occurrence = 1
	v.OutputAgeMillis = ^uint64(0)
	h.m.observeProgram(source, v, time.Now())
	if h.m.activityMark(source) == h.m.tokens.activityIdle || h.m.programLabel(source) != "working" {
		t.Fatal("quiet reported work was shown idle")
	}
}

func TestUnavailableStaleOrIncompleteObservationDoesNotUseQuietDot(t *testing.T) {
	svc := &nativeProgramFixture{directDragFixture()}
	h := newWorkspaceHarness(t, svc)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	source := h.m.sessions[1]
	if h.m.activityMark(source) != h.m.tokens.activityUnknown {
		t.Fatal("missing observation fabricated quiet")
	}
	v := terminal.ProgramObservation{Available: true, OutputAgeMillis: ^uint64(0), Incomplete: true}
	h.m.observeProgram(source, v, time.Now())
	if h.m.activityMark(source) != h.m.tokens.activityUnknown {
		t.Fatal("incomplete observation fabricated quiet")
	}
	v.Incomplete = false
	h.m.observeProgram(source, v, time.Now())
	key := activityKey(source)
	e := h.m.program.entries[key]
	e.at = time.Now().Add(-activityFreshFor - time.Second)
	h.m.program.entries[key] = e
	if h.m.activityMark(source) != h.m.tokens.activityUnknown {
		t.Fatal("stale observation fabricated quiet")
	}
}
