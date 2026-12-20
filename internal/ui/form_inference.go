package ui

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// Only the validated current stream is observed. Preview text, warm snapshots
// and history lack cursor/live-view evidence and are never detection inputs.
// This runs on the existing one-second poll, never per frame/mouse/key event.
func (m *Model) pollForms(now time.Time) {
	w := m.workspace
	if w != nil && w.conn != nil && terminal.FrameSynchronized(w.conn, w.screen) && !w.busy && w.err == nil && w.transition == workspaceIdle && !m.attaching && !m.closed && w.active >= 0 && w.active < len(w.tabs) {
		if source, ok := m.attentionStreamSource(w.streamSource); ok {
			m.attention.forms.Observe(source, w.screen, now)
		}
	}
	m.rebuildAttention()
	m.publishAttention()
}

// The caller has already verified the stream and frame. A temporarily missing
// discovery row does not revoke that stream; it still cannot authorize navigating
// to an unavailable target. A known replacement or exit revokes observation.
func (m *Model) attentionStreamSource(source session.Session) (session.Session, bool) {
	if source.TerminalState != session.TerminalAvailable || source.PaneExit != nil {
		return source, false
	}
	for _, live := range m.sessions {
		if live.ID != source.ID {
			continue
		}
		if !sameRun(live, source) || live.BackendID != source.BackendID || live.TerminalState == session.TerminalExited || live.PaneExit != nil {
			return source, false
		}
		if live.TerminalState == session.TerminalAvailable {
			return live, true
		}
		break
	}
	return source, true
}

func (m *Model) observeForwardedAttention(source session.Session, conn terminal.Connection, screen terminal.Screen) {
	if m.closed || conn == nil || !terminal.FrameSynchronized(conn, screen) {
		return
	}
	if source, ok := m.attentionStreamSource(source); ok && m.attention.forms.ObserveForwarded(source, screen, time.Now()) {
		m.rebuildAttention()
		m.publishAttention()
	}
}

func (m *Model) rebuildAttention() {
	a := &m.attention
	old := a.items
	n := len(a.reported)
	availability := session.AttentionSnapshot{HTTPUnavailable: a.read.httpEnabled && !a.read.httpHealthy}
	for _, explicit := range a.reported {
		if availability.SourceAvailable(explicit) {
			a.forms.Suppress(explicit.Source)
		}
	}
	native := m.programItems()
	for _, item := range native {
		if item.TerminalAvailable {
			a.forms.Suppress(item.Source)
		}
	}
	inferred := a.forms.Items(m.sessions)
	capacity := min(session.MaxAttentionItems, n+len(native)+len(inferred))
	if cap(a.items) < capacity {
		a.items = make([]session.AttentionItem, n, capacity)
	} else {
		a.items = a.items[:n]
	}
	copy(a.items, a.reported)
	for _, item := range append(native, inferred...) {
		suppressed := false
		for _, explicit := range a.reported {
			if availability.SourceAvailable(explicit) && sameRun(explicit.Source, item.Source) && explicit.Source.BackendID == item.Source.BackendID {
				suppressed = true
				break
			}
		}
		if item.Inferred && !suppressed {
			for _, explicit := range native {
				if explicit.TerminalAvailable && explicit.Kind == item.Kind && sameRun(explicit.Source, item.Source) && explicit.Source.BackendID == item.Source.BackendID {
					suppressed = true
					break
				}
			}
		}
		if !suppressed && len(a.items) < session.MaxAttentionItems {
			a.items = append(a.items, item)
		}
	}
	if len(a.items) < len(old) {
		clear(old[len(a.items):])
	}
}

// Reuse navigation/input-drain and connect-time Session/Run/pane validation.
// No inferred identity is submitted to the trusted store's OpenAttention.
func (m *Model) openInferredAttention(intent session.AttentionItem) tea.Cmd {
	request := m.attention.opening
	var current session.AttentionItem
	now := time.Now()
	observation := m.attentionSnapshotAt(now)
	for _, item := range m.attention.items {
		if item.TerminalReported {
			e, ok := m.programCurrent(item.Source, now)
			if !ok || e.item.ID != item.ID || e.item.State != "pending" {
				continue
			}
		}
		if (item.Inferred || item.TerminalReported) && item.ID == intent.ID && item.Version == intent.Version && sameRun(item.Source, intent.Source) && item.Source.BackendID == intent.Source.BackendID && observation.CanNavigate(item, now) {
			current = item
			if item.TerminalReported {
				m.viewProgramItem(item.ID, time.Now())
			} else {
				m.attention.forms.View(item.ID, time.Now())
			}
			now := time.Now()
			current.ViewedAt = &now
			break
		}
	}
	return func() tea.Msg {
		if current.ID == "" {
			return attentionOpened{err: fmt.Errorf("inferred form no longer observable"), request: request}
		}
		return attentionOpened{item: current, request: request}
	}
}
