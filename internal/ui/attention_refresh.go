package ui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

type pendingAttentionService interface {
	PendingAttention(context.Context) ([]session.AttentionItem, error)
}
type attentionReadState struct {
	busy, failed             bool
	generation               uint64
	cancel                   context.CancelFunc
	httpEnabled, httpHealthy bool
}
type attentionRead struct {
	generation uint64
	items      []session.AttentionItem
	at         time.Time
	err        error
}
type attentionTick struct{}

// AttentionHTTPHealth concerns the read-only source, never terminal health.
type AttentionHTTPHealth struct{ Healthy bool }

const httpAttentionUnavailable = "HTTP question listener unavailable; last observed requests retained"

func (m *Model) independentAttention() bool { _, ok := m.service.(pendingAttentionService); return ok }
func (m *Model) scheduleAttention() tea.Cmd {
	if !m.independentAttention() || m.closed {
		return nil
	}
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return attentionTick{} })
}
func (m *Model) loadAttention() tea.Cmd {
	svc, ok := m.service.(pendingAttentionService)
	r := &m.attention.read
	if !ok || r.busy || m.closed {
		return nil
	}
	r.busy = true
	r.generation++
	gen := r.generation
	ctx, cancel := context.WithTimeout(m.ctx, 5*time.Second)
	r.cancel = cancel
	return func() tea.Msg {
		defer cancel()
		items, err := svc.PendingAttention(ctx)
		return attentionRead{gen, items, time.Now(), err}
	}
}
func (m *Model) invalidateAttentionRead() {
	r := &m.attention.read
	r.generation++
	r.busy = false
	if r.cancel != nil {
		r.cancel()
		r.cancel = nil
	}
}
func (m *Model) attentionReadEvent(msg tea.Msg) (tea.Cmd, bool) {
	r := &m.attention.read
	switch v := msg.(type) {
	case AttentionHTTPHealth:
		r.httpEnabled, r.httpHealthy = true, v.Healthy
		if !v.Healthy {
			m.status = httpAttentionUnavailable
		} else if m.status == httpAttentionUnavailable {
			m.status = ""
		}
		m.rebuildAttention()
		m.publishAttention()
		return m.loadAttention(), true
	case attentionTick:
		return tea.Batch(m.loadAttention(), m.scheduleAttention()), true
	case attentionRead:
		if !r.busy || v.generation != r.generation {
			return nil, true
		}
		r.busy = false
		r.cancel = nil
		r.failed = v.err != nil
		if v.err == nil {
			for i := range v.items {
				item := &v.items[i]
				item.TerminalAvailable = false
				for _, s := range m.sessions {
					if sameRun(item.Source, s) && item.Source.BackendID == s.BackendID && item.Source.Command == s.Command {
						item.Source = s
						item.TerminalAvailable = s.TerminalState == session.TerminalAvailable && s.PaneExit == nil
						break
					}
				}
			}
			m.attention.observedAt = v.at
			m.acceptAttentionSnapshot(v.items)
		}
		m.publishAttention()
		return nil, true
	}
	return nil, false
}
