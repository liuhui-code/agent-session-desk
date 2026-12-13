package ui

import (
	"crypto/sha256"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"time"
)

func (m *Model) updateProgramItem(e *programEntry, now time.Time) {
	v := e.value
	episode := v.Occurrence
	label := ""
	kind := "question"
	switch v.State {
	case 3:
		label = "Program reports waiting for input"
		switch v.Kind {
		case 1:
			label = "Program reports waiting for approval"
			kind = "approval"
		case 2:
			label = "Program reports waiting for an answer"
		case 3:
			label = "Program reports waiting for login"
		}
	case 5:
		label = "Program reports an error; inspect original terminal"
	default:
		if v.Bell > e.bellSeen {
			episode = v.Bell
			label = "Terminal rang its bell; inspect original terminal"
		}
	}
	if label == "" {
		e.item = session.AttentionItem{}
		return
	}
	id := fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("native-program:%s:%d:%d:%d", activityKey(e.source), v.State, v.Source, episode))))[:32]
	if e.item.ID != id {
		e.item = session.AttentionItem{TerminalReported: true, AttentionEvent: session.AttentionEvent{ID: id, Version: 1, Kind: kind, State: "pending", Title: label, Detail: "Observed from native terminal signals. Open and verify the original program; viewing never answers or approves."}, CreatedAt: now}
	}
	e.item.Source, e.item.TerminalAvailable, e.item.UpdatedAt = e.source, true, e.at
}
func (m *Model) programItems() []session.AttentionItem {
	items := make([]session.AttentionItem, 0, len(m.program.entries))
	for _, s := range m.sessions {
		e, known := m.program.entries[activityKey(s)]
		_, fresh := m.programCurrent(s, time.Now())
		if !known || s.TerminalState != session.TerminalAvailable || s.PaneExit != nil || e.item.ID == "" {
			continue
		}
		item := e.item
		item.TerminalAvailable = item.TerminalAvailable && fresh
		items = append(items, item)
	}
	return items
}
func (m *Model) viewProgramItem(id string, now time.Time) {
	for key, e := range m.program.entries {
		if e.item.ID == id {
			e.item.ViewedAt = &now
			// BEL is an inspection notice, not a continuing program request.
			// Acknowledge only the observed counter; blocked/error remain pending.
			if e.value.State != 3 && e.value.State != 5 {
				e.bellSeen = e.value.Bell
				e.item = session.AttentionItem{}
			}
			m.program.entries[key] = e
			return
		}
	}
}
func (m *Model) snoozeProgramItem(id string, duration time.Duration, now time.Time) {
	for key, e := range m.program.entries {
		if e.item.ID == id {
			e.item.SnoozedUntil = nil
			if duration > 0 {
				until := now.Add(duration)
				e.item.SnoozedUntil = &until
			}
			m.program.entries[key] = e
			return
		}
	}
}
