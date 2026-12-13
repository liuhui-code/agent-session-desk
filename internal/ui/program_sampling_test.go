package ui

import (
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"testing"
	"time"
)

type sampledProgramFixture struct {
	*workspaceFixture
	calls []string
}

func (*sampledProgramFixture) SupportsProgramObservation() bool { return true }
func (s *sampledProgramFixture) ObserveProgram(_ context.Context, v session.Session) (terminal.ProgramObservation, error) {
	s.calls = append(s.calls, v.RunID)
	return terminal.ProgramObservation{Available: true, Source: 3, State: 3, Revision: 1, Occurrence: 1}, nil
}
func TestProgramSamplerRejectsDeletedAndOldWorkspaceReceipts(t *testing.T) {
	svc := &sampledProgramFixture{workspaceFixture: directDragFixture()}
	h := newWorkspaceHarness(t, svc)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	cmd := h.m.samplePrograms()
	if cmd == nil {
		t.Fatal("no background observation")
	}
	receipt := cmd().(programReceipt)
	if len(receipt.samples) != 1 || len(svc.calls) != 1 {
		t.Fatal("active stream was sampled or background missing", len(receipt.samples), svc.calls)
	}
	target := receipt.samples[0].source
	h.m.sessions = []session.Session{h.m.sessions[0]}
	h.m.acceptProgramReceipt(receipt)
	if len(h.m.program.entries) != 0 {
		t.Fatal("deleted source gained state")
	}
	h.m.sessions = append(h.m.sessions, target)
	cmd = h.m.samplePrograms()
	if cmd == nil {
		t.Fatal("sampler stayed busy")
	}
	receipt = cmd().(programReceipt)
	h.m.workspace.generation++
	h.m.acceptProgramReceipt(receipt)
	if len(h.m.program.entries) != 0 || h.m.program.busy {
		t.Fatal("old view receipt accepted or worker not released")
	}
}
func TestProgressFreshnessIsNotRenewedByBackgroundReads(t *testing.T) {
	svc := &nativeProgramFixture{directDragFixture()}
	h := newWorkspaceHarness(t, svc)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	source := h.m.sessions[1]
	v := terminal.ProgramObservation{Available: true, Source: 2, State: 2, Revision: 1, Occurrence: 1}
	h.m.observeProgram(source, v, time.Now())
	key := activityKey(source)
	e := h.m.program.entries[key]
	e.reportAt = time.Now().Add(-activityFreshFor - time.Second)
	h.m.program.entries[key] = e
	h.m.observeProgram(source, v, time.Now())
	if h.m.programLabel(source) != "unknown" {
		t.Fatal("repeated read fabricated fresh progress")
	}
}

func TestDeletedProgramStateReleasesBoundedEntry(t *testing.T) {
	svc := &nativeProgramFixture{directDragFixture()}
	h := newWorkspaceHarness(t, svc)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	source := h.m.sessions[1]
	h.m.observeProgram(source, terminal.ProgramObservation{Available: true, Source: 3, State: 3, Revision: 1, Occurrence: 1}, time.Now())
	h.m.forgetDeletedSessions([]string{source.ID})
	if len(h.m.program.entries) != 0 {
		t.Fatal("deleted pending source occupied bounded slot")
	}
}

func TestPollStartsBackgroundProgramObservationBeforeItsOwnRefresh(t *testing.T) {
	svc := &sampledProgramFixture{workspaceFixture: directDragFixture()}
	h := newWorkspaceHarness(t, svc)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	if h.m.workspace.pending != 0 {
		t.Fatal("fixture already writing")
	}
	_ = h.m.pollWorkspace()
	if !h.m.program.busy {
		t.Fatal("automatic refresh starved every background program observation")
	}
}
