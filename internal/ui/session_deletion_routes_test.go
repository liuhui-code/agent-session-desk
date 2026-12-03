package ui

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/manager"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
)

func deletionRealHarness(t *testing.T, extra ...session.Session) (*workspaceHarness, *manager.Manager, *store.Store, session.Session, session.Session) {
	t.Helper()
	a := session.Session{ID: "11111111111111111111111111111111", RunID: "22222222222222222222222222222222", BackendID: "test_a", Title: "A", Command: "fixture.exe", TerminalState: session.TerminalAvailable}
	b := a
	b.ID = "33333333333333333333333333333333"
	b.RunID = "44444444444444444444444444444444"
	b.BackendID = "test_b"
	b.Title = "B"
	backend := &persistentDeletionBackend{workspaceFixture: &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) {
		return append([]session.Session{a, b}, extra...), nil
	}}}}
	db, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "metadata.sqlite3"), "deletion-routes")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	mgr := manager.New(backend, db)
	h := newWorkspaceHarness(t, mgr)
	h.until(func() bool {
		return len(h.m.sessions) == 2+len(extra) && h.m.workspace.conn != nil && h.m.workspace.pending == 0
	})
	return h, mgr, db, a, b
}

func TestDeletedSessionLocalDeleteCannotBeReachedByAlt(t *testing.T) {
	h, _, _, a, b := deletionRealHarness(t)
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.m.cursor = 0
	h.send(tea.KeyPressMsg{Code: tea.KeyDelete})
	h.until(func() bool { return h.m.sessionDeletion != nil && h.m.sessionDeletion.review != nil })
	h.send(tea.KeyPressMsg{Code: 'y', Text: "y"})
	h.until(func() bool {
		return h.m.sessionDeletion == nil && len(h.m.sessions) == 1 && h.m.workspace.conn != nil && !h.m.workspace.busy
	})
	for _, code := range []rune{'j', 'k', '1', '2', 'p'} {
		h.send(tea.KeyPressMsg{Code: code, Mod: tea.ModAlt})
		h.until(func() bool { return !h.m.workspace.busy && h.m.workspace.transition == workspaceIdle })
		if len(h.m.workspace.tabs) != 1 || h.m.workspace.tabs[h.m.workspace.active].session.ID != b.ID {
			t.Fatalf("Alt+%c returned deleted %s", code, a.ID)
		}
	}
}

func TestDeletedSessionRefreshCannotLeaveAltTarget(t *testing.T) {
	h, mgr, _, a, b := deletionRealHarness(t)
	// Same public delete service, with its completion reaching another view via
	// refresh rather than this model's modal receipt. Real SQLite, backend double.
	review, err := mgr.PreviewSessionDeletion(h.ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err = mgr.DeleteSession(h.ctx, review); err != nil {
		t.Fatal(err)
	}
	h.run(h.m.loadSessions())
	h.until(func() bool { return len(h.m.sessions) == 1 && !h.m.listBusy })
	h.send(tea.KeyPressMsg{Code: '1', Mod: tea.ModAlt})
	if h.m.workspace.tabs[h.m.workspace.active].session.ID != b.ID {
		t.Fatal("list removed Session but Alt+1 still reaches its retained view")
	}
}

func TestDeletedSessionRevokesPublishedPendingAndNavigationCachesImmediately(t *testing.T) {
	h, _, db, a, _ := deletionRealHarness(t)
	credential, err := session.NewAgentCredential(a.ID, a.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.BindAgent(h.ctx, credential, a); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ReportAttention(h.ctx, credential, session.AttentionEvent{ID: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Version: 1, Kind: "question", State: "pending", Title: "Controlled decision"}); err != nil {
		t.Fatal(err)
	}
	h.run(h.m.loadSessions())
	h.until(func() bool { return !h.m.listBusy && len(h.m.attention.items) == 1 })
	var published session.AttentionSnapshot
	h.m.attentionObserver = func(s session.AttentionSnapshot) { published = s }
	h.m.activity.entries = map[string]activityEntry{activityKey(a): {seen: time.Now()}}
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.m.cursor = 0
	h.send(tea.KeyPressMsg{Code: tea.KeyDelete})
	h.until(func() bool { return h.m.sessionDeletion != nil && h.m.sessionDeletion.review != nil })
	h.send(tea.KeyPressMsg{Code: 'y', Text: "y"})
	h.until(func() bool { return h.m.sessionDeletion == nil })
	for _, items := range [][]session.AttentionItem{h.m.attention.items, h.m.attention.reported, published.Items} {
		for _, item := range items {
			if item.Source.ID == a.ID {
				t.Fatal("deleted Session still published as pending")
			}
		}
	}
	for _, key := range h.m.workspace.recent {
		if strings.HasPrefix(key, a.ID+":") {
			t.Fatal("deleted Session retained in recent navigation")
		}
	}
	if _, ok := h.m.activity.entries[activityKey(a)]; ok {
		t.Fatal("deleted Session retained in activity state")
	}
}
