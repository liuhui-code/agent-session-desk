package ui

import (
	"context"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/manager"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
)

func TestNewSessionFormReusesDeletedNameWithoutRenamingSurvivors(t *testing.T) {
	a := session.Session{ID: "11111111111111111111111111111111", RunID: "22222222222222222222222222222222", BackendID: "fixture_a", Title: "tab_1", Command: "fixture.exe", TerminalState: session.TerminalAvailable}
	b := a
	b.ID = "33333333333333333333333333333333"
	b.RunID = "44444444444444444444444444444444"
	b.BackendID = "fixture_b"
	b.Title = "tab_2"
	c := a
	c.ID = "55555555555555555555555555555555"
	c.RunID = "66666666666666666666666666666666"
	c.BackendID = "fixture_c"
	c.Title = "tab_3"
	backend := &persistentDeletionBackend{workspaceFixture: &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return []session.Session{a, b, c}, nil }}}}
	db, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "metadata.sqlite3"), "number-reuse")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mgr := manager.New(backend, db)
	h := newWorkspaceHarness(t, mgr)
	h.until(func() bool { return len(h.m.sessions) == 3 && h.m.workspace.conn != nil && h.m.workspace.pending == 0 })
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	for i, v := range h.m.sessions {
		if v.ID == b.ID {
			h.m.cursor = i
		}
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyDelete})
	h.until(func() bool { return h.m.sessionDeletion != nil && h.m.sessionDeletion.review != nil })
	h.send(tea.KeyPressMsg{Code: 'y', Text: "y"})
	h.until(func() bool { return h.m.sessionDeletion == nil && len(h.m.sessions) == 2 && !h.m.listBusy })
	h.send(tea.KeyPressMsg{Code: 'N', Text: "N"})
	h.until(func() bool { return h.m.launch != nil })
	if got := h.m.launch.fields[0].Value(); got != "tab_2" {
		t.Fatalf("deleted name was not available for new session: got %q; want tab_2", got)
	}
	for _, v := range h.m.sessions {
		if v.ID == a.ID && v.Title != a.Title || v.ID == c.ID && v.Title != c.Title {
			t.Fatal("surviving names changed")
		}
	}
}
