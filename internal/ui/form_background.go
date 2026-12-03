package ui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/formwatch"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

type passiveFormService interface {
	SupportsFormObservation() bool
	ObserveLiveForm(context.Context, session.Session) (session.Preview, error)
}
type formSampling struct {
	busy       bool
	next       int
	generation uint64
}
type formSample struct {
	source      session.Session
	observation formwatch.Observation
	at          time.Time
}
type formReceipt struct {
	generation, workspace uint64
	samples               []formSample
}

// One bounded optional worker, at most two panes per existing poll and 2s total.
// Rotate beyond the visible sidebar, keeping only digests after capture. Input,
// foreground connection work and navigation take priority. Never open a view.
func (m *Model) sampleForms() tea.Cmd {
	svc, ok := m.service.(passiveFormService)
	w := m.workspace
	if !ok || !svc.SupportsFormObservation() || m.attention.sampling.busy || m.closed || m.attaching || m.listErr != nil || w == nil || w.busy || w.pending > 0 || w.transition != workspaceIdle || len(m.sessions) == 0 {
		return nil
	}
	a := &m.attention.sampling
	var targets []session.Session
	first := -1
	for range min(len(m.sessions), formwatch.MaxForms) {
		i := a.next % len(m.sessions)
		a.next = (i + 1) % len(m.sessions)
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
	// Overlap adjacent batches: every eligible pane gets the first (full
	// deadline) slot even when a previous pane consumed the shared budget.
	a.next = (first + 1) % len(m.sessions)
	a.busy = true
	a.generation++
	gen, view := a.generation, w.generation
	ctx, cancel := context.WithTimeout(m.ctx, 2*time.Second)
	return func() tea.Msg {
		defer cancel()
		r := formReceipt{generation: gen, workspace: view, samples: make([]formSample, 0, len(targets))}
		for _, s := range targets {
			p, err := svc.ObserveLiveForm(ctx, s)
			v := formSample{source: s, at: time.Now()}
			if err == nil && !p.Truncated {
				v.observation = formwatch.ScanVisible(p.Text)
			}
			r.samples = append(r.samples, v)
			if ctx.Err() != nil {
				break
			}
		}
		return r
	}
}

func (m *Model) acceptFormReceipt(r formReceipt) {
	a := &m.attention.sampling
	if !a.busy || r.generation != a.generation {
		return
	}
	a.busy = false
	if m.closed || m.attaching || m.workspace == nil || r.workspace != m.workspace.generation || m.listErr != nil {
		return
	}
	now := time.Now()
	for _, v := range r.samples {
		if now.Before(v.at) || now.Sub(v.at) >= session.AttentionFreshFor {
			continue
		}
		for _, s := range m.sessions {
			if sameRun(s, v.source) && s.BackendID == v.source.BackendID && s.TerminalState == session.TerminalAvailable && s.PaneExit == nil {
				m.attention.forms.ObserveResult(s, v.observation, v.at)
				break
			}
		}
	}
	m.rebuildAttention()
	m.publishAttention()
}
