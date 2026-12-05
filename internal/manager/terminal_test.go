package manager_test

import (
	"context"
	"errors"
	"github.com/liuhui-code/agent-session-desk/internal/store"
	"path/filepath"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/manager"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	term "github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type workspaceTerminal struct {
	*terminal
	target        session.Session
	width, height int
}

var connectResult = errors.New("synthetic connection outcome")

func (f *workspaceTerminal) OpenTerminal(_ context.Context, s session.Session, w, h int) (term.Connection, error) {
	f.target = s
	f.width = w
	f.height = h
	return nil, connectResult
}

func TestOpenTerminalForwardsStableRunWithoutStartingOrStopping(t *testing.T) {
	backend := &workspaceTerminal{terminal: &terminal{}}
	m := manager.New(backend, nil)
	_, err := m.OpenTerminal(context.Background(), observed(), 80, 20)
	if !errors.Is(err, connectResult) {
		t.Fatalf("connection result lost: %v", err)
	}
	if backend.target != observed() || backend.width != 80 || backend.height != 20 {
		t.Fatal("terminal target or geometry changed")
	}
	if backend.starts != 0 || backend.stops != 0 {
		t.Fatal("opening a view changed Run lifetime")
	}
}

func TestDeletedSessionCannotAuthorizeOldTerminalOpen(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "db"), "terminal-revocation")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	target := observed()
	if err = db.Save(ctx, target); err != nil {
		t.Fatal(err)
	}
	backend := &workspaceTerminal{terminal: &terminal{}}
	m := manager.New(backend, db)
	review, err := db.PreviewSessionDeletion(ctx, target.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.DeleteSession(ctx, review); err != nil {
		t.Fatal(err)
	}
	conn, err := m.OpenTerminal(ctx, target, 80, 20)
	if conn != nil || !errors.Is(err, store.ErrSessionDeleted) || backend.target.ID != "" {
		t.Fatal("deleted identity reached terminal backend", err)
	}
	if cmd, err := m.Attach(ctx, target); cmd != nil || !errors.Is(err, store.ErrSessionDeleted) {
		t.Fatal("deleted identity prepared an attach client", err)
	}
}

type candidateWorkspaceTerminal struct {
	*workspaceTerminal
	candidateCalls int
}

func (f *candidateWorkspaceTerminal) OpenTerminalV2Candidate(ctx context.Context, s session.Session, w, h int) (term.Connection, error) {
	f.candidateCalls++
	return f.OpenTerminal(ctx, s, w, h)
}
func TestDeletedSessionCannotAuthorizeCandidateTerminalOpen(t *testing.T) {
	ctx := context.Background()
	db, e := store.Open(ctx, filepath.Join(t.TempDir(), "db"), "v2-revocation")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	target := observed()
	if e = db.Save(ctx, target); e != nil {
		t.Fatal(e)
	}
	backend := &candidateWorkspaceTerminal{workspaceTerminal: &workspaceTerminal{terminal: &terminal{}}}
	m := manager.New(backend, db)
	if _, e = m.OpenTerminalV2Candidate(ctx, target, 80, 20); !errors.Is(e, connectResult) {
		t.Fatal(e)
	}
	backend.target = session.Session{}
	review, e := db.PreviewSessionDeletion(ctx, target.ID)
	if e != nil {
		t.Fatal(e)
	}
	if e = db.DeleteSession(ctx, review); e != nil {
		t.Fatal(e)
	}
	c, e := m.OpenTerminalV2Candidate(ctx, target, 80, 20)
	if c != nil || !errors.Is(e, store.ErrSessionDeleted) || backend.target.ID != "" {
		t.Fatal("deleted candidate reached backend", e)
	}
	if backend.starts != 0 || backend.stops != 0 || backend.candidateCalls != 1 {
		t.Fatal("candidate open changed process lifetime or bypassed deletion")
	}
}

func TestDefaultTerminalOpenDoesNotSelectCandidate(t *testing.T) {
	backend := &candidateWorkspaceTerminal{workspaceTerminal: &workspaceTerminal{terminal: &terminal{}}}
	m := manager.New(backend, nil)
	if _, e := m.OpenTerminal(context.Background(), observed(), 80, 20); !errors.Is(e, connectResult) {
		t.Fatal(e)
	}
	if backend.candidateCalls != 0 {
		t.Fatal("default open selected unfinished candidate")
	}
}

type deletionDuringOpenTerminal struct {
	*workspaceTerminal
	opened *closedView
	delete func() error
}
type closedView struct {
	term.Connection
	closed bool
}

func (c *closedView) Close() error { c.closed = true; return nil }
func (f *deletionDuringOpenTerminal) OpenTerminalV2Candidate(context.Context, session.Session, int, int) (term.Connection, error) {
	if err := f.delete(); err != nil {
		return nil, err
	}
	return f.opened, nil
}
func TestDeletionDuringCandidateOpenCannotDeliverOldView(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "db"), "v2-open-race")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	target := observed()
	if err = db.Save(ctx, target); err != nil {
		t.Fatal(err)
	}
	review, err := db.PreviewSessionDeletion(ctx, target.ID)
	if err != nil {
		t.Fatal(err)
	}
	view := &closedView{}
	backend := &deletionDuringOpenTerminal{workspaceTerminal: &workspaceTerminal{terminal: &terminal{}}, opened: view, delete: func() error { return db.DeleteSession(ctx, review) }}
	m := manager.New(backend, db)
	conn, err := m.OpenTerminalV2Candidate(ctx, target, 80, 20)
	if conn != nil || !errors.Is(err, store.ErrSessionDeleted) || !view.closed {
		t.Fatal("late candidate escaped deletion", err, view.closed)
	}
	if backend.starts != 0 || backend.stops != 0 {
		t.Fatal("revoking a view changed process lifetime")
	}
}
