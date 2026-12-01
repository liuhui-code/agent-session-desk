package ui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/manager"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
	"path/filepath"
	"testing"
)

type persistentDeletionBackend struct {
	*workspaceFixture
	stopped map[string]bool
	stops   int
}

func (s *persistentDeletionBackend) List(ctx context.Context) ([]session.Session, error) {
	rows, e := s.workspaceFixture.List(ctx)
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []session.Session{}
	for _, v := range rows {
		if !s.stopped[v.ID] {
			out = append(out, v)
		}
	}
	return out, e
}
func (s *persistentDeletionBackend) Stop(_ context.Context, v session.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped == nil {
		s.stopped = map[string]bool{}
	}
	s.stopped[v.ID] = true
	s.stops++
	return nil
}

// Real UI/Manager/SQLite; terminal process and rendering transport are doubles.
// This is deliberately not called native Windows or real-Agent evidence.
func TestDeletionRealMetadataListAndWorkbenchReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "metadata.sqlite3")
	a := session.Session{ID: "11111111111111111111111111111111", RunID: "22222222222222222222222222222222", BackendID: "test_a", Title: "A", Command: "fixture.exe", TerminalState: session.TerminalAvailable}
	b := a
	b.ID = "33333333333333333333333333333333"
	b.RunID = "44444444444444444444444444444444"
	b.BackendID = "test_b"
	b.Title = "B"
	backend := &persistentDeletionBackend{workspaceFixture: &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return []session.Session{a, b}, nil }}}}
	db, e := store.Open(ctx, path, "scope")
	if e != nil {
		t.Fatal(e)
	}
	h := newWorkspaceHarness(t, manager.New(backend, db))
	h.until(func() bool { return len(h.m.sessions) == 2 && h.m.workspace.conn != nil })
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.m.cursor = 0
	h.send(tea.KeyPressMsg{Code: tea.KeyDelete})
	h.until(func() bool { return h.m.sessionDeletion != nil && h.m.sessionDeletion.review != nil })
	h.send(tea.KeyPressMsg{Code: 'y', Text: "y"})
	h.until(func() bool { return h.m.sessionDeletion == nil && len(h.m.sessions) == 1 })
	if h.m.sessions[0].ID != b.ID || len(h.m.workspace.tabs) != 1 || h.m.workspace.tabs[0].session.ID != b.ID {
		t.Fatal("wrong list/Tab after deletion")
	}
	h.m.Close()
	h.cancel()
	if e = db.Close(); e != nil {
		t.Fatal(e)
	}
	// Deliberately rediscover A after reopening, exercising the tombstone rather
	// than relying on the fake backend's removal alone.
	backend.mu.Lock()
	backend.stopped = map[string]bool{}
	backend.mu.Unlock()
	db, e = store.Open(ctx, path, "scope")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	h2 := newWorkspaceHarness(t, manager.New(backend, db))
	h2.until(func() bool { return len(h2.m.sessions) == 1 && h2.m.workspace.conn != nil })
	if h2.m.sessions[0].ID != b.ID || len(h2.m.workspace.tabs) != 1 {
		t.Fatal("deleted Session revived after reopen")
	}
	records, e := db.History(ctx, 10)
	if e != nil || len(records) != 2 {
		t.Fatal(records, e)
	}
	deleted := 0
	for _, r := range records {
		if r.Deleted {
			deleted++
			if r.Session.ID != a.ID || r.StopConfirmedAt == nil {
				t.Fatal("wrong retained history", r)
			}
		}
	}
	if deleted != 1 {
		t.Fatal("deleted history marker missing")
	}
	backend.mu.Lock()
	defer backend.mu.Unlock()
	if backend.stops != 1 {
		t.Fatal("unexpected terminal effects", backend.stops)
	}
}
