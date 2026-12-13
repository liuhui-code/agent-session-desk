package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"time"
)

// AttentionActivate is only a navigation intent. Authority comes from the
// current scoped snapshot, Manager.OpenAttention and the original Run checks.
type AttentionActivate struct {
	ID      string
	Version int64
}
type AttentionCompanionFailure struct{ Err error }

// WorkbenchActivate restores only the already bound native window. It never
// switches a Run, closes a modal, marks an item viewed or writes terminal input.
type WorkbenchActivate struct{}
type GlobalActivate struct{}
type HotkeyFailure struct{}

func (m *Model) companionEvent(msg tea.Msg) (tea.Cmd, bool) {
	switch v := msg.(type) {
	case HotkeyFailure:
		m.status = "Global shortcut unavailable"
		return nil, true
	case GlobalActivate:
		if m.attentionFocus != nil && m.attentionFocus() {
			if !m.selectionQuoteModal() && m.snippets.dialog == nil && m.groupDialog == nil && m.groupRemoval == nil && m.sessionStop == nil && m.sessionDeletion == nil && !m.project.busy && m.attention.center == nil && !m.help && m.launch == nil && m.search == nil && m.rename == nil && !m.history.open {
				return m.nextAttention(), true
			}
			return nil, true
		}
		return nil, true
	case WorkbenchActivate:
		if m.attentionFocus == nil || !m.attentionFocus() {
			m.status = "Bring the original workbench window to the foreground"
		}
		return nil, true
	case AttentionCompanionFailure:
		m.status = "Desktop reminder unavailable; use Alt+N in the workbench"
		return nil, true
	case AttentionActivate:
		if m.selectionQuoteModal() || m.snippets.dialog != nil || m.workspace == nil || m.attention.center != nil || m.attaching || m.history.open || m.help || m.launch != nil || m.search != nil || m.rename != nil || m.groupDialog != nil || m.groupRemoval != nil || m.sessionStop != nil || m.sessionDeletion != nil || m.densitySettings != nil {
			m.status = "Finish the current navigation before opening the pending item"
			return nil, true
		}
		for _, item := range m.attention.items {
			if item.ID == v.ID && item.Version == v.Version && item.ReminderDue(time.Now()) {
				return m.beginAttention(item), true
			}
		}
		m.status = "Pending item changed; refresh before opening"
		return nil, true
	}
	return nil, false
}

func (m *Model) beginAttention(item session.AttentionItem) tea.Cmd {
	if _, ok := m.service.(attentionService); !ok || m.attention.busy || m.listErr != nil || m.workspace.transition != workspaceIdle || m.groupOrder != nil || m.sessionOrder != nil {
		return nil
	}
	now := time.Now()
	if !m.attentionSnapshotAt(now).CanNavigate(item, now) {
		m.status = "Reminder observation unavailable; refresh before opening"
		return m.loadSessions()
	}
	m.attention.opening = &item
	m.attention.busy = true
	return m.navigateWorkspace(workspaceAttention)
}
