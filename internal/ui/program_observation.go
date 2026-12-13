package ui

import (
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"time"
)

type programEntry struct {
	source      session.Session
	value       terminal.ProgramObservation
	at, changed time.Time
	reportAt    time.Time
	item        session.AttentionItem
	bellSeen    uint64
}
type programState struct {
	entries    map[string]programEntry
	busy       bool
	next       int
	generation uint64
}

func (m *Model) observeProgram(source session.Session, value terminal.ProgramObservation, at time.Time) {
	now := time.Now()
	if !value.Available || at.IsZero() || at.After(now) || now.Sub(at) > activityFreshFor {
		return
	}
	current := false
	for _, s := range m.sessions {
		if sameRun(s, source) && s.BackendID == source.BackendID && s.TerminalState == session.TerminalAvailable && s.PaneExit == nil {
			current = true
			break
		}
	}
	if !current {
		return
	}
	key := activityKey(source)
	e, known := m.program.entries[key]
	if known && (at.Before(e.at) || value.Output < e.value.Output || value.Bell < e.value.Bell || value.Revision < e.value.Revision) {
		return
	}
	if !known {
		if len(m.program.entries) >= session.MaxAttentionItems {
			return
		}
		e.bellSeen = value.Bell
	}
	if m.program.entries == nil {
		m.program.entries = make(map[string]programEntry)
	}
	if value.Source == 3 && value.Revision != e.value.Revision && value.State != 3 && value.State != 5 {
		e.bellSeen = value.Bell
	}
	if !known || value.Revision != e.value.Revision {
		e.reportAt = at
	}
	e.source, e.value, e.at = source, value, at
	e.changed = time.Time{}
	if value.OutputAgeMillis < uint64(activityQuiet/time.Millisecond) {
		e.changed = at.Add(-time.Duration(value.OutputAgeMillis) * time.Millisecond)
	}
	m.updateProgramItem(&e, now)
	m.program.entries[key] = e
	m.rebuildAttention()
	m.publishAttention()
}
func (m *Model) programCurrent(s session.Session, now time.Time) (programEntry, bool) {
	e, ok := m.program.entries[activityKey(s)]
	if !ok || !e.value.Available || now.Before(e.at) {
		return e, false
	}
	if e.value.Source == 2 && now.Sub(e.reportAt) > activityFreshFor {
		return e, false
	}
	fresh := now.Sub(e.at) <= activityFreshFor
	if w := m.workspace; !fresh && w != nil && w.conn != nil && !w.busy && w.err == nil && sameRun(s, w.streamSource) && s.BackendID == w.streamSource.BackendID {
		if live, ok := w.conn.(interface{ ProgramObservationCurrent() bool }); ok {
			fresh = live.ProgramObservationCurrent()
		}
	}
	return e, fresh
}
func (m *Model) programMark(s session.Session) (string, bool) {
	e, ok := m.programCurrent(s, time.Now())
	if !ok {
		if m.hasProgramObserver() {
			return m.tokens.activityUnknown, true
		}
		return "", false
	}
	if e.item.ID != "" && e.item.ReminderDue(time.Now()) {
		return "", true
	}
	if e.value.Incomplete {
		return m.tokens.activityUnknown, true
	}
	switch e.value.State {
	case 1, 4:
		return m.tokens.activityIdle, true
	case 2:
		frames := m.tokens.activityFrames
		return frames[int(time.Now().UnixNano()/int64(150*time.Millisecond))%len(frames)], true
	case 6:
		return m.tokens.activityPaused, true
	case 0:
		if !e.changed.IsZero() && time.Since(e.changed) < activityQuiet {
			frames := m.tokens.activityFrames
			return frames[int(time.Now().UnixNano()/int64(150*time.Millisecond))%len(frames)], true
		}
		return m.tokens.activityIdle, true
	}
	return m.tokens.activityUnknown, true
}
func (m *Model) programAnimating(now time.Time) bool {
	for _, e := range m.program.entries {
		if _, ok := m.programCurrent(e.source, now); ok && !e.value.Incomplete && (e.value.State == 2 || e.value.State == 0 && !e.changed.IsZero() && now.Sub(e.changed) < activityQuiet) {
			return true
		}
	}
	return false
}
func (m *Model) programLabel(s session.Session) string {
	e, ok := m.programCurrent(s, time.Now())
	if !ok {
		if m.hasProgramObserver() {
			return m.tokens.programLabels[0]
		}
		return ""
	}
	state := e.value.State
	if e.value.Incomplete && state != 3 && state != 5 {
		state = 0
	}
	if state == 0 && !e.value.Incomplete {
		if !e.changed.IsZero() && time.Since(e.changed) < activityQuiet {
			return m.tokens.programOutput
		}
		return m.tokens.programQuiet
	}
	if state == 2 {
		if e.value.Source == 1 {
			return m.tokens.programShellRunning
		}
		if e.value.Source == 2 {
			return m.tokens.programProgress
		}
	}
	return m.tokens.programLabels[state]
}
func (m *Model) reconcilePrograms() {
	now := time.Now()
	for key, e := range m.program.entries {
		_, fresh := m.programCurrent(e.source, now)
		remove := !fresh && e.item.ID == ""
		for _, s := range m.sessions {
			if s.ID == e.source.ID && (!sameRun(s, e.source) || s.BackendID != e.source.BackendID || s.TerminalState == session.TerminalExited || s.PaneExit != nil) {
				remove = true
			}
		}
		if remove {
			delete(m.program.entries, key)
		}
	}
}
