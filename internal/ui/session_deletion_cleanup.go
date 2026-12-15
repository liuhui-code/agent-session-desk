package ui

import (
	"strings"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// Explicit scoped deletion is stronger than discovery absence. This runs only
// on the model goroutine, for a committed receipt or a successful store query.
func (m *Model) forgetDeletedSessions(ids []string) {
	if len(ids) == 0 {
		return
	}
	m.deletionEpoch++
	m.invalidateAttentionRead()
	m.listGeneration++
	if m.listCancel != nil {
		m.listCancel()
	}
	if selected, ok := m.selected(); ok && deletedID(ids, selected.ID) {
		m.invalidatePreview()
	}
	m.sessions = withoutDeletedRows(m.sessions, ids)
	m.cursor = min(m.cursor, max(0, len(m.sessions)-1))
	if w := m.workspace; w != nil {
		for i := len(w.warm) - 1; i >= 0; i-- {
			if deletedID(ids, w.warm[i].source.ID) {
				w.dropWarm(activityKey(w.warm[i].source))
			}
		}
		var active uint64
		activeDeleted := false
		if w.active >= 0 && w.active < len(w.tabs) {
			active = w.tabs[w.active].viewID
			activeDeleted = deletedID(ids, w.tabs[w.active].session.ID)
		}
		if activeDeleted || deletedID(ids, w.streamSource.ID) {
			w.disconnect()
			w.replaceScreen(terminal.Screen{})
			w.err = nil
			w.buffered = nil
			w.streamSource = session.Session{}
			w.transition = workspaceIdle
			w.switchTarget = 0
		}
		tabs := w.tabs[:0]
		for _, tab := range w.tabs {
			if deletedID(ids, tab.session.ID) {
				if w.switchTarget == tab.viewID {
					w.switchTarget = 0
					w.transition = workspaceIdle
					w.buffered = nil
				}
			} else {
				tabs = append(tabs, tab)
			}
		}
		clear(w.tabs[len(tabs):])
		w.tabs = tabs
		w.active = min(w.active, max(0, len(tabs)-1))
		for i, tab := range tabs {
			if tab.viewID == active {
				w.active = i
			}
		}
		if len(tabs) == 0 {
			w.focused = false
		}
		w.listClick = workspaceListClick{}
		snapshots := w.snapshots[:0]
		for _, v := range w.snapshots {
			if !deletedKey(ids, v.key) {
				snapshots = append(snapshots, v)
			} else {
				v.screen.Release()
			}
		}
		clear(w.snapshots[len(snapshots):])
		w.snapshots = snapshots
		recent := w.recent[:0]
		for _, key := range w.recent {
			if !deletedKey(ids, key) {
				recent = append(recent, key)
			}
		}
		clear(w.recent[len(recent):])
		w.recent = recent
	}
	for key := range m.activity.entries {
		if deletedKey(ids, key) {
			delete(m.activity.entries, key)
		}
	}
	for key := range m.program.entries {
		if deletedKey(ids, key) {
			delete(m.program.entries, key)
		}
	}
	for key := range m.activity.invalidated {
		if deletedKey(ids, key) {
			m.activity.invalidated[key] = true
		}
	}
	m.activity.epoch++
	if deletedKey(ids, m.activity.layoutKey) {
		m.activity.layoutKey = ""
	}
	if deletedKey(ids, m.activity.muteKey) {
		m.activity.muteKey = ""
	}
	for _, item := range m.attention.items {
		if deletedID(ids, item.Source.ID) {
			if m.attention.last == item.ID {
				m.attention.last = ""
			}
			if d := m.attention.center; d != nil && d.selected == item.ID {
				d.selected = ""
			}
		}
	}
	if item := m.attention.opening; item != nil && deletedID(ids, item.Source.ID) {
		m.attention.opening = nil
		m.attention.busy = false
		if m.workspace != nil && m.workspace.transition == workspaceAttention {
			m.workspace.transition = workspaceIdle
		}
	}
	m.attention.reported = withoutDeletedAttention(m.attention.reported, ids)
	for _, id := range ids {
		m.attention.forms.ForgetSession(id)
	}
	historyChanged := false
	for i, r := range m.history.rows {
		if !r.Deleted && deletedID(ids, r.Session.ID) {
			m.history.rows[i].Deleted = true
			historyChanged = true
		}
	}
	if historyChanged {
		m.cancelHistory()
	}
	if d := m.recoveryUI.center; d != nil {
		d.rows = withoutDeletedRows(d.rows, ids)
		d.cursor = min(d.cursor, max(0, len(d.rows)-1))
		if deletedID(ids, d.review.Source.ID) {
			if d.cancel != nil {
				d.cancel()
			}
			m.recoveryUI.center = nil
		}
	}
	m.rebuildAttention()
	m.publishAttention()
}
func deletedKey(ids []string, key string) bool {
	for _, id := range ids {
		if strings.HasPrefix(key, id+":") {
			return true
		}
	}
	return false
}
