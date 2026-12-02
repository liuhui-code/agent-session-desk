// Confirmation interaction/layout adapted from Agent Deck, Copyright (c) 2025
// Ashesh Goplani. SPDX-License-Identifier: MIT
// Source: confirm_dialog.go at 80494e527393b7ead00da30018e6ee7e60e9d7a0.
// Modified: whole-Session deletion review, default cancel, input drain and
// one-shot result handling; retain project files and Agent history.
package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type sessionDeletionService interface {
	PreviewSessionDeletion(context.Context, string) (session.Deletion, error)
	DeleteSession(context.Context, session.Deletion) error
}
type sessionDeletionDialog struct {
	cancel                                context.CancelFunc
	id                                    string
	review                                *session.Deletion
	focus                                 int
	loading, busy, submitted, fromHistory bool
	err                                   error
}
type sessionDeletionPreview struct {
	dialog *sessionDeletionDialog
	review session.Deletion
	err    error
}
type sessionDeletionResult struct {
	dialog *sessionDeletionDialog
	err    error
}

func (m *Model) beginSessionDeletion(id string) tea.Cmd {
	if _, ok := m.service.(sessionDeletionService); !ok || id == "" || m.workspace == nil || m.workspace.transition != workspaceIdle || m.listErr != nil || m.groupOrder != nil || m.sessionOrder != nil {
		return nil
	}
	d := &sessionDeletionDialog{id: id, focus: 1, fromHistory: m.history.open}
	if d.fromHistory {
		m.cancelHistory()
		m.history.open = false
	}
	m.sessionDeletionIntent = d
	return m.navigateWorkspace(workspaceDeleteSession)
}
func (m *Model) openSessionDeletion() tea.Cmd {
	d := m.sessionDeletionIntent
	m.sessionDeletion, m.sessionDeletionIntent = d, nil
	m.workspace.focused = false
	if d == nil {
		return m.connectLiveWorkspace()
	}
	d.loading = true
	service := m.service.(sessionDeletionService)
	ctx, cancel := context.WithTimeout(m.ctx, 5*time.Second)
	d.cancel = cancel
	return func() tea.Msg {
		defer cancel()
		r, e := service.PreviewSessionDeletion(ctx, d.id)
		return sessionDeletionPreview{d, r, e}
	}
}
func (m *Model) closeSessionDeletion() tea.Cmd {
	d := m.sessionDeletion
	if d != nil && d.cancel != nil {
		d.cancel()
		d.cancel = nil
	}
	m.sessionDeletion = nil
	if d != nil && d.fromHistory {
		m.history.open = true
		return tea.Batch(m.loadHistory(), m.loadSessions())
	}
	return tea.Batch(m.connectLiveWorkspace(), m.loadSessions())
}
func (m *Model) sessionDeletionEvent(msg tea.Msg) (tea.Cmd, bool) {
	switch v := msg.(type) {
	case sessionDeletionPreview:
		d := m.sessionDeletion
		if d == nil || d != v.dialog {
			return nil, true
		}
		if d.cancel != nil {
			d.cancel()
			d.cancel = nil
		}
		d.loading = false
		d.err = v.err
		if v.err == nil {
			if v.review.Target.ID != d.id {
				d.err = fmt.Errorf("deletion review returned another Session")
			} else {
				r := v.review
				d.review = &r
			}
		}
		return nil, true
	case sessionDeletionResult:
		d := m.sessionDeletion
		if d == nil || d != v.dialog {
			return nil, true
		}
		d.busy = false
		m.listGeneration++
		if m.listCancel != nil {
			m.listCancel()
		}
		if v.err != nil {
			d.err = fmt.Errorf("Deletion unconfirmed; Run may already be stopped. Go back and refresh: %w", v.err)
			return m.loadSessions(), true
		}
		m.forgetDeletedSession(d.id)
		cmd := m.closeSessionDeletion()
		m.status = "Session deleted; app history retained. Project files and Agent history unchanged"
		return cmd, true
	}
	d := m.sessionDeletion
	if d == nil {
		return nil, false
	}
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = max(0, v.Width), max(0, v.Height)
		return nil, true
	case tea.KeyReleaseMsg, tea.PasteMsg, tea.MouseClickMsg, tea.MouseReleaseMsg, tea.MouseMotionMsg, tea.MouseWheelMsg:
		return nil, true
	case tea.KeyPressMsg:
		if d.busy {
			return nil, true
		}
		switch v.String() {
		case "esc", "ctrl+c", "n", "N":
			return m.closeSessionDeletion(), true
		case "y", "Y":
			return m.submitSessionDeletion(), true
		case "enter":
			if d.focus == 1 {
				return m.closeSessionDeletion(), true
			}
			return m.submitSessionDeletion(), true
		case "left", "h":
			d.focus = 0
		case "right", "l", "tab", "shift+tab":
			d.focus = 1
		}
		return nil, true
	}
	return nil, false
}
func (m *Model) submitSessionDeletion() tea.Cmd {
	d := m.sessionDeletion
	if d == nil || d.loading || d.busy || d.submitted || d.review == nil {
		return nil
	}
	if len(d.review.Target.Title) > maxLabelBytes || len(d.review.Target.Command) > maxLabelBytes {
		d.err = fmt.Errorf("Name or program is too long to review; shorten it before confirming")
		return nil
	}
	if _, fits := m.sessionDeletionBox(); !fits {
		d.err = fmt.Errorf("Enlarge the window to review the complete deletion target")
		return nil
	}
	d.busy, d.submitted = true, true
	service, ctx, review := m.service.(sessionDeletionService), m.ctx, *d.review
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		return sessionDeletionResult{d, service.DeleteSession(ctx, review)}
	}
}
func (m *Model) forgetDeletedSession(id string) {
	m.attention.forms.ForgetSession(id)
	m.rebuildAttention()
	m.publishAttention(m.listErr == nil)
	w := m.workspace
	active := uint64(0)
	if len(w.tabs) > 0 {
		active = w.tabs[w.active].viewID
	}
	w.disconnect()
	tabs := w.tabs[:0]
	for _, tab := range w.tabs {
		if tab.session.ID != id {
			tabs = append(tabs, tab)
		}
	}
	w.tabs = tabs
	w.active = min(w.active, max(0, len(tabs)-1))
	for i, tab := range tabs {
		if tab.viewID == active {
			w.active = i
		}
	}
	rows := m.sessions[:0]
	for _, v := range m.sessions {
		if v.ID != id {
			rows = append(rows, v)
		}
	}
	m.sessions = rows
	m.cursor = min(m.cursor, max(0, len(rows)-1))
	w.screen = terminal.Screen{}
	w.err = nil
	w.buffered = nil
	w.listClick = workspaceListClick{}
	snapshots := w.snapshots[:0]
	for _, v := range w.snapshots {
		if !strings.HasPrefix(v.key, id+":") {
			snapshots = append(snapshots, v)
		}
	}
	w.snapshots = snapshots
}
