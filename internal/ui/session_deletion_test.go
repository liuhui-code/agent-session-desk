package ui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/keybindings"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"strings"
	"testing"
)

type deletionFixture struct {
	*sessionStopFixture
	deletes int
}

func (s *deletionFixture) PreviewSessionDeletion(_ context.Context, id string) (session.Deletion, error) {
	for _, v := range sampleSessions() {
		if v.ID == id {
			return session.Deletion{Target: v, Runs: 1, Stamp: "review", StopRequired: true}, nil
		}
	}
	panic("unknown test target")
}
func (s *deletionFixture) DeleteSession(ctx context.Context, r session.Deletion) error {
	s.mu.Lock()
	s.deletes++
	s.mu.Unlock()
	return s.StopReviewed(ctx, r.Target)
}
func (s *deletionFixture) deletedCount() int { s.mu.Lock(); defer s.mu.Unlock(); return s.deletes }
func TestSessionDeletionExplicitEntryDefaultsToCancelAndRemovesOnlyReviewedTabs(t *testing.T) {
	s := &deletionFixture{sessionStopFixture: newStopFixture()}
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil })
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.m.cursor = 1
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	h.until(func() bool {
		return len(h.m.workspace.tabs) == 2 && h.m.workspace.conn != nil && h.m.workspace.transition == workspaceIdle
	})
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.send(tea.KeyPressMsg{Code: tea.KeyDelete})
	h.until(func() bool {
		return strings.Contains(h.m.View().Content, "Delete session?") && strings.Contains(h.m.View().Content, "Stop and delete")
	})
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	h.until(func() bool { return h.m.sessionDeletion == nil })
	if s.deletedCount() != 0 || s.count() != 0 || len(h.m.workspace.tabs) != 2 {
		t.Fatal("default Enter mutated session")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyDelete})
	h.until(func() bool { return h.m.sessionDeletion != nil && h.m.sessionDeletion.review != nil })
	h.send(tea.KeyPressMsg{Code: 'y', Text: "y"})
	h.until(func() bool { return h.m.sessionDeletion == nil && s.deletedCount() == 1 })
	if len(h.m.workspace.tabs) != 1 || h.m.workspace.tabs[0].session.ID != sampleSessions()[0].ID || s.stopped[0].ID != sampleSessions()[1].ID {
		t.Fatal("deletion touched wrong Session")
	}
}

func TestDeletionDrainsAcceptedInputAndConsumesModalKeys(t *testing.T) {
	s := &deletionFixture{sessionStopFixture: newStopFixture()}
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil && h.m.workspace.pending == 0 })
	s.mu.Lock()
	original := s.streams["first"]
	s.mu.Unlock()
	gate := make(chan struct{})
	original.mu.Lock()
	original.gate = gate
	original.mu.Unlock()
	h.send(tea.KeyPressMsg{Code: 'd', Text: "exact draft"})
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.send(tea.KeyPressMsg{Code: tea.KeyDelete})
	if h.m.sessionDeletion != nil || h.m.workspace.transition != workspaceDeleteSession || s.deletedCount() != 0 {
		t.Fatal("deletion bypassed original input")
	}
	h.send(tea.KeyPressMsg{Code: 'y', Text: "y"})
	close(gate)
	h.until(func() bool { return h.m.sessionDeletion != nil && h.m.sessionDeletion.review != nil })
	h.send(tea.PasteMsg{Content: "y\n"})
	h.send(tea.MouseClickMsg{})
	h.send(tea.KeyPressMsg{Code: tea.KeyPgDown, Mod: tea.ModCtrl})
	if s.deletedCount() != 0 || h.m.workspace.active != 0 {
		t.Fatal("modal leaked input")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	h.until(func() bool { return h.m.sessionDeletion == nil && h.m.workspace.conn != nil })
	original.mu.Lock()
	defer original.mu.Unlock()
	if strings.Count(strings.Join(original.writes, ","), "text:exact draft") != 1 || strings.Contains(strings.Join(original.writes, ","), "key:") {
		t.Fatal(original.writes)
	}
}

func TestDeletionBusyFailureDoesNotReplayOrFakeRemoval(t *testing.T) {
	gate := make(chan struct{})
	s := &deletionFixture{sessionStopFixture: newStopFixture()}
	s.stopGate = gate
	s.stopErr = fmt.Errorf("synthetic uncertain stop")
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil })
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.send(tea.KeyPressMsg{Code: tea.KeyDelete})
	h.until(func() bool { return h.m.sessionDeletion != nil && h.m.sessionDeletion.review != nil })
	h.send(tea.KeyPressMsg{Code: 'y', Text: "y"})
	h.until(func() bool { return s.deletedCount() == 1 && h.m.sessionDeletion.busy })
	for _, k := range []tea.KeyPressMsg{{Code: 'y', Text: "y"}, {Code: 'q', Text: "q"}, {Code: 'c', Mod: tea.ModCtrl}, {Code: tea.KeyEscape}} {
		h.send(k)
	}
	if h.m.closed || h.m.sessionDeletion == nil || s.deletedCount() != 1 {
		t.Fatal("busy mutation abandoned or replayed")
	}
	close(gate)
	h.until(func() bool {
		return h.m.sessionDeletion != nil && h.m.sessionDeletion.err != nil && !h.m.sessionDeletion.busy
	})
	h.send(tea.KeyPressMsg{Code: 'y', Text: "y"})
	if s.deletedCount() != 1 || len(h.m.workspace.tabs) != 2 {
		t.Fatal("uncertain operation retried or tab removed")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyEscape})
	h.until(func() bool { return h.m.sessionDeletion == nil && h.m.workspace.conn != nil })
}

func TestDeletionNarrowReviewAndLateReceiptNeverAuthorizeAnotherSession(t *testing.T) {
	s := &deletionFixture{sessionStopFixture: newStopFixture()}
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil })
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.send(tea.KeyPressMsg{Code: tea.KeyDelete})
	h.until(func() bool { return h.m.sessionDeletion != nil && h.m.sessionDeletion.review != nil })
	old := h.m.sessionDeletion
	h.send(tea.WindowSizeMsg{Width: 49, Height: 12})
	h.send(tea.KeyPressMsg{Code: 'y', Text: "y"})
	if s.deletedCount() != 0 || old.submitted {
		t.Fatal("unreadable review confirmed")
	}
	h.send(tea.WindowSizeMsg{Width: 120, Height: 40})
	h.send(tea.KeyPressMsg{Code: tea.KeyEscape})
	h.until(func() bool { return h.m.sessionDeletion == nil })
	h.send(sessionDeletionResult{old, nil})
	if len(h.m.workspace.tabs) != 2 {
		t.Fatal("late receipt removed tab")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyDelete})
	h.until(func() bool { return h.m.sessionDeletion != nil && h.m.sessionDeletion.review != nil })
	next := h.m.sessionDeletion
	h.send(sessionDeletionPreview{old, session.Deletion{}, fmt.Errorf("late")})
	if h.m.sessionDeletion != next || next.err != nil {
		t.Fatal("late preview replaced current review")
	}
	h.send(tea.KeyPressMsg{Code: 'y', Text: "y"})
	h.until(func() bool { return h.m.sessionDeletion == nil && s.deletedCount() == 1 })
}

func TestDeletionBindingAppliesToManagementAndHistoryWithoutStealingTerminalDelete(t *testing.T) {
	s := &deletionFixture{sessionStopFixture: newStopFixture()}
	s.fakeService.history = func(context.Context, int) ([]session.HistoryRecord, error) {
		return []session.HistoryRecord{{Session: sampleSessions()[0]}}, nil
	}
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil })
	h.m.workspace.bindings = keybindings.Map{Overrides: map[string]string{"management.delete_session": "ctrl+d"}}
	h.send(tea.KeyPressMsg{Code: tea.KeyDelete})
	h.until(func() bool {
		s.mu.Lock()
		stream := s.streams["first"]
		s.mu.Unlock()
		stream.mu.Lock()
		defer stream.mu.Unlock()
		return strings.Contains(strings.Join(stream.writes, ","), "key:DC")
	})
	if h.m.sessionDeletion != nil {
		t.Fatal("terminal Delete opened app deletion")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.send(tea.KeyPressMsg{Code: tea.KeyDelete})
	if h.m.sessionDeletion != nil {
		t.Fatal("disabled default key opened deletion")
	}
	h.send(tea.KeyPressMsg{Code: 'h', Text: "h"})
	h.until(func() bool { return h.m.history.open && !h.m.history.busy && len(h.m.history.rows) == 1 })
	h.send(tea.KeyPressMsg{Code: tea.KeyDelete})
	if h.m.sessionDeletion != nil {
		t.Fatal("history ignored configured deletion binding")
	}
	h.send(tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl})
	h.until(func() bool { return h.m.sessionDeletion != nil && h.m.sessionDeletion.review != nil })
	h.send(tea.KeyPressMsg{Code: tea.KeyEscape})
	h.until(func() bool { return h.m.history.open && h.m.sessionDeletion == nil })
	if s.deletedCount() != 0 {
		t.Fatal("history cancel deleted Session")
	}
}
