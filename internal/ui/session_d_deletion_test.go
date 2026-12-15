package ui

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/manager"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type sessionDBackend struct {
	*persistentDeletionBackend
	attempts []session.Session
	retained bool
}

func (b *sessionDBackend) OpenTerminal(ctx context.Context, s session.Session, w, h int) (terminal.Connection, error) {
	b.mu.Lock()
	b.attempts = append(b.attempts, s)
	stopped := b.stopped[s.ID]
	b.mu.Unlock()
	if stopped {
		return nil, errors.New("controlled original backend target absent after Stop")
	}
	c, err := b.workspaceFixture.OpenTerminal(ctx, s, w, h)
	if err == nil && b.retained {
		return &warmTestConnection{&targetAwareConnection{Connection: c}}, nil
	}
	return c, err
}
func (b *sessionDBackend) countAttempts(id string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := 0
	for _, s := range b.attempts {
		if s.ID == id {
			n++
		}
	}
	return n
}
func sessionDHarness(t *testing.T, retained, last bool) (*workspaceHarness, *sessionDBackend, *store.Store, []session.Session) {
	t.Helper()
	rows := []session.Session{}
	for i, name := range []string{"A", "B", "C"} {
		rows = append(rows, session.Session{ID: strings.Repeat(fmt.Sprint(2*i+1), 32), RunID: strings.Repeat(fmt.Sprint(2*i+2), 32), BackendID: "backend_" + name, Title: name, Command: "fixture.exe", TerminalState: session.TerminalAvailable})
	}
	if last {
		rows = rows[:1]
	}
	back := &sessionDBackend{retained: retained, persistentDeletionBackend: &persistentDeletionBackend{workspaceFixture: &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return rows, nil }}}}}
	db, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "metadata.sqlite3"), "d-altj-diagnosis")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	// These key/remapping cases operate on already known live Sessions. Prepare
	// their metadata before the UI's bounded wait rather than timing cold SQLite
	// commits under the Windows race runner's concurrent storage workload.
	for _, row := range rows {
		if err := db.Save(context.Background(), row); err != nil {
			t.Fatal(err)
		}
	}
	h := newWorkspaceHarness(t, manager.New(back, db))
	h.until(func() bool {
		return len(h.m.sessions) == len(rows) && h.m.workspace.conn != nil && !h.m.workspace.busy && !h.m.listBusy && h.m.workspace.pending == 0
	})
	return h, back, db, rows
}

func TestManagementDDeletesSessionAndRevokesAllAltTargets(t *testing.T) {
	for _, retained := range []bool{false, true} {
		for _, scenario := range []string{"noncurrent-unseen", "noncurrent-seen", "current", "last"} {
			t.Run(fmt.Sprintf("retained=%v/%s", retained, scenario), func(t *testing.T) {
				h, backend, db, rows := sessionDHarness(t, retained, scenario == "last")
				target := rows[0]
				if strings.HasPrefix(scenario, "noncurrent") {
					target = rows[1]
				}
				if scenario == "noncurrent-seen" {
					h.send(tea.KeyPressMsg{Code: 'j', Mod: tea.ModAlt})
					h.until(func() bool {
						return h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.tabs[h.m.workspace.active].session.ID == target.ID
					})
					h.send(tea.KeyPressMsg{Code: 'k', Mod: tea.ModAlt})
					h.until(func() bool {
						return h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.tabs[h.m.workspace.active].session.ID == rows[0].ID
					})
				}
				before, oldList, oldFrame := backend.countAttempts(target.ID), h.m.listGeneration, h.m.workspace.generation
				h.send(tea.KeyPressMsg{Code: tea.KeyF6})
				h.m.selectWorkspaceSession(target)
				h.send(tea.KeyPressMsg{Code: 'd', Text: "d"})
				h.until(func() bool { return h.m.sessionStop != nil || h.m.sessionDeletion != nil })
				if h.m.sessionStop != nil || h.m.sessionDeletion == nil {
					t.Fatal("management d did not enter persistent Session deletion")
				}
				h.until(func() bool { return h.m.sessionDeletion.review != nil })
				h.send(tea.KeyPressMsg{Code: 'y', Text: "y"})
				h.send(tea.KeyPressMsg{Code: 'y', Text: "y"})
				h.until(func() bool {
					return h.m.sessionDeletion == nil && len(h.m.sessions) == len(rows)-1 && !h.m.listBusy && !h.m.workspace.busy
				})
				deleted, err := db.DeletedSessions(h.ctx, []string{target.ID})
				if err != nil || len(deleted) != 1 {
					t.Fatal("missing persistent deletion", deleted, err)
				}
				if len(h.m.workspace.tabs) != len(rows)-1 {
					t.Fatal("deleted Session view retained")
				}
				for _, tab := range h.m.workspace.tabs {
					if tab.session.ID == target.ID {
						t.Fatal("deleted Tab retained")
					}
				}
				for _, ref := range h.m.deletionReferences() {
					if ref == target.ID {
						t.Fatal("deleted navigation/cache reference retained")
					}
				}
				for _, warm := range h.m.workspace.warm {
					if warm.source.ID == target.ID {
						t.Fatal("deleted warm client retained")
					}
				}
				h.send(sessionsMsg{generation: oldList, sessions: rows})
				h.send(workspaceFrame{generation: oldFrame, err: errors.New("late old stream")})
				keys := []tea.KeyPressMsg{{Code: 'j', Mod: tea.ModAlt}, {Code: 'k', Mod: tea.ModAlt}, {Code: 'p', Mod: tea.ModAlt}, {Code: tea.KeyPgDown, Mod: tea.ModCtrl}, {Code: tea.KeyPgUp, Mod: tea.ModCtrl}}
				for k := '1'; k <= '9'; k++ {
					keys = append(keys, tea.KeyPressMsg{Code: k, Mod: tea.ModAlt})
				}
				for _, key := range keys {
					h.send(key)
					h.until(func() bool { return !h.m.workspace.busy && h.m.workspace.transition == workspaceIdle })
					if len(h.m.workspace.tabs) > 0 && h.m.workspace.tabs[h.m.workspace.active].session.ID == target.ID {
						t.Fatal("shortcut selected deleted Session", key)
					}
				}
				if backend.countAttempts(target.ID) != before {
					t.Fatal("deleted target reached backend OpenTerminal", before, backend.countAttempts(target.ID))
				}
				mgr := h.m.service.(*manager.Manager)
				c, err := mgr.OpenTerminal(h.ctx, target, 80, 24)
				if c != nil || !errors.Is(err, store.ErrSessionDeleted) || backend.countAttempts(target.ID) != before {
					t.Fatal("stale identity bypassed Manager guard", err)
				}
				backend.mu.Lock()
				stops, starts := backend.stops, len(backend.starts)
				backend.mu.Unlock()
				if stops != 1 || starts != 0 {
					t.Fatal("repeated delete/restart", stops, starts)
				}
			})
		}
	}
}
func TestManagementDDefaultsToCancelWithoutStopOrDeletion(t *testing.T) {
	h, back, db, rows := sessionDHarness(t, false, false)
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.send(tea.KeyPressMsg{Code: 'd', Text: "d"})
	h.until(func() bool { return h.m.sessionStop != nil || h.m.sessionDeletion != nil })
	if h.m.sessionDeletion == nil {
		t.Fatal("d did not open deletion review")
	}
	h.until(func() bool { return h.m.sessionDeletion.review != nil })
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	h.until(func() bool { return h.m.sessionDeletion == nil && !h.m.listBusy && !h.m.workspace.busy })
	ids, err := db.DeletedSessions(h.ctx, []string{rows[0].ID})
	back.mu.Lock()
	stops := back.stops
	back.mu.Unlock()
	if err != nil || len(ids) != 0 || stops != 0 || len(h.m.sessions) != 3 || len(h.m.workspace.tabs) != 3 {
		t.Fatal("default cancel mutated Session", ids, err)
	}
}

func TestTerminalFocusDStopAndDeleteKeysStayNative(t *testing.T) {
	h, s := attentionUIFixture(t)
	for _, key := range []tea.KeyPressMsg{{Code: 'd', Text: "d"}, {Code: 's', Text: "s"}, {Code: tea.KeyDelete}} {
		h.send(key)
	}
	h.until(func() bool { return h.m.workspace.pending == 0 })
	if h.m.sessionDeletion != nil || h.m.sessionStop != nil {
		t.Fatal("terminal key opened management action")
	}
	s.mu.Lock()
	stream := s.streams["first"]
	s.mu.Unlock()
	stream.mu.Lock()
	defer stream.mu.Unlock()
	if strings.Join(stream.writes, ",") != "text:d,text:s,key:DC" {
		t.Fatal(stream.writes)
	}
}
