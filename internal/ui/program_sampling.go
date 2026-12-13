package ui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"time"
)

type programObservationService interface {
	SupportsProgramObservation() bool
	ObserveProgram(context.Context, session.Session) (terminal.ProgramObservation, error)
}
type programSample struct {
	source session.Session
	value  terminal.ProgramObservation
	at     time.Time
}
type programReceipt struct {
	generation, workspace uint64
	samples               []programSample
}

func (m *Model) hasProgramObserver() bool {
	s, ok := m.service.(programObservationService)
	return ok && s.SupportsProgramObservation()
}
func (m *Model) samplePrograms() tea.Cmd {
	w := m.workspace
	if !m.hasProgramObserver() || m.program.busy || m.closed || m.attaching || m.listErr != nil || w == nil || w.busy || w.pending > 0 || w.transition != workspaceIdle || len(m.sessions) == 0 {
		return nil
	}
	m.reconcilePrograms()
	var targets []session.Session
	first := -1
	for range min(len(m.sessions), session.MaxAttentionItems) {
		i := m.program.next % len(m.sessions)
		m.program.next = (i + 1) % len(m.sessions)
		s := m.sessions[i]
		if s.TerminalState != session.TerminalAvailable || s.PaneExit != nil || (w.conn != nil && sameRun(s, w.streamSource) && s.BackendID == w.streamSource.BackendID) {
			continue
		}
		targets = append(targets, s)
		if first < 0 {
			first = i
		}
		if len(targets) == 2 {
			break
		}
	}
	if len(targets) == 0 {
		return nil
	}
	m.program.next = (first + 1) % len(m.sessions)
	m.program.busy = true
	m.program.generation++
	gen, view := m.program.generation, w.generation
	svc := m.service.(programObservationService)
	ctx, cancel := context.WithTimeout(m.ctx, 2*time.Second)
	return func() tea.Msg {
		defer cancel()
		r := programReceipt{generation: gen, workspace: view}
		for _, s := range targets {
			v, e := svc.ObserveProgram(ctx, s)
			if e == nil && v.Available {
				r.samples = append(r.samples, programSample{s, v, time.Now()})
			}
			if ctx.Err() != nil {
				break
			}
		}
		return r
	}
}
func (m *Model) acceptProgramReceipt(r programReceipt) {
	if !m.program.busy || r.generation != m.program.generation {
		return
	}
	m.program.busy = false
	if m.closed || m.attaching || m.workspace == nil || r.workspace != m.workspace.generation {
		return
	}
	for _, v := range r.samples {
		m.observeProgram(v.source, v.value, v.at)
	}
}
