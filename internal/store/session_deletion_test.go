package store_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
	"os"
	"path/filepath"
	"testing"
)

func TestDeletedSessionStaysOutOfWorkspaceAfterRediscoveryAndReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "metadata.sqlite3")
	s, err := store.Open(ctx, path, "delete-scope")
	if err != nil {
		t.Fatal(err)
	}
	v := sample()
	if err = s.Save(ctx, v); err != nil {
		t.Fatal(err)
	}
	review, err := s.PreviewSessionDeletion(ctx, v.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.DeleteSession(ctx, review); err != nil {
		t.Fatal(err)
	}
	if err = s.Save(ctx, v); !errors.Is(err, store.ErrSessionDeleted) {
		t.Fatal("late discovery revived deleted Session", err)
	}
	view, err := s.Workspace(ctx, []session.Session{v})
	if err != nil || len(view.Sessions) != 0 {
		t.Fatal(view, err)
	}
	rows, err := s.History(ctx, 10)
	if err != nil || len(rows) != 1 || !rows[0].Deleted {
		t.Fatal(rows, err)
	}
	if _, err = s.RecoverySource(ctx, v.ID); err == nil {
		t.Fatal("deleted Session remained recoverable")
	}
	s.Close()
	s, err = store.Open(ctx, path, "delete-scope")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	view, err = s.Workspace(ctx, []session.Session{v})
	if err != nil || len(view.Sessions) != 0 {
		t.Fatal(view, err)
	}
	if _, err = store.Check(ctx, path); err != nil {
		t.Fatal(err)
	}
}

func TestDeletionRevokesAndRejectsFreshAgentBinding(t *testing.T) {
	ctx := context.Background()
	s, e := store.Open(ctx, filepath.Join(t.TempDir(), "db"), "a")
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	v := sample()
	if e = s.Save(ctx, v); e != nil {
		t.Fatal(e)
	}
	c, e := session.NewAgentCredential(v.ID, v.RunID)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.BindAgent(ctx, c, v); e != nil {
		t.Fatal(e)
	}
	r, e := s.PreviewSessionDeletion(ctx, v.ID)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.DeleteSession(ctx, r); e != nil {
		t.Fatal(e)
	}
	if _, e = s.AgentIdentity(ctx, c); e == nil {
		t.Fatal("deleted Session retained its credential")
	}
	fresh, e := session.NewAgentCredential(v.ID, v.RunID)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.BindAgent(ctx, fresh, v); e == nil {
		t.Fatal("deleted Session accepted a fresh credential")
	}
}

func TestDeletionSQLFailureRollsBackMarkerAndCredentialRevocation(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "db")
	s, e := store.Open(ctx, path, "a")
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	v := sample()
	if e = s.Save(ctx, v); e != nil {
		t.Fatal(e)
	}
	c, e := session.NewAgentCredential(v.ID, v.RunID)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.BindAgent(ctx, c, v); e != nil {
		t.Fatal(e)
	}
	review, e := s.PreviewSessionDeletion(ctx, v.ID)
	if e != nil {
		t.Fatal(e)
	}
	raw, e := sql.Open("sqlite", path)
	if e != nil {
		t.Fatal(e)
	}
	defer raw.Close()
	if _, e = raw.Exec(`CREATE TRIGGER reject_revoke BEFORE DELETE ON agent_credentials BEGIN SELECT RAISE(ABORT,'synthetic SQL failure'); END`); e != nil {
		t.Fatal(e)
	}
	if e = s.DeleteSession(ctx, review); e == nil {
		t.Fatal("failed transaction reported success")
	}
	rows, e := s.History(ctx, 10)
	if e != nil || len(rows) != 1 || rows[0].Deleted {
		t.Fatal(rows, e)
	}
	if _, e = s.AgentIdentity(ctx, c); e != nil {
		t.Fatal("failed transaction revoked original credential", e)
	}
	if _, e = s.PreviewSessionDeletion(ctx, v.ID); e != nil {
		t.Fatal("failed transaction hid Session", e)
	}
}

func TestDeletionRejectsStaleReviewAndPreservesFilesOutputAndOtherScope(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	path := filepath.Join(root, "db")
	s, e := store.Open(ctx, path, "a")
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	v := sample()
	if e = s.Save(ctx, v); e != nil {
		t.Fatal(e)
	}
	other, e := store.Open(ctx, path, "b")
	if e != nil {
		t.Fatal(e)
	}
	defer other.Close()
	if e = other.Save(ctx, v); e != nil {
		t.Fatal(e)
	}
	project := filepath.Join(root, "project.md")
	agentHistory := filepath.Join(root, "agent-history.json")
	for _, p := range []string{project, agentHistory} {
		if e = os.WriteFile(p, []byte("untouched"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	record, e := s.RecordOutput(ctx, v, session.Preview{Text: "retained app snapshot"})
	if e != nil {
		t.Fatal(e)
	}
	old, e := s.PreviewSessionDeletion(ctx, v.ID)
	if e != nil {
		t.Fatal(e)
	}
	renamed, e := s.Rename(ctx, v, "new label")
	if e != nil {
		t.Fatal(e)
	}
	if e = s.DeleteSession(ctx, old); e == nil {
		t.Fatal("stale label review accepted")
	}
	review, e := s.PreviewSessionDeletion(ctx, v.ID)
	if e != nil {
		t.Fatal(e)
	}
	if e = other.DeleteSession(ctx, review); e == nil {
		t.Fatal("review crossed scope")
	}
	if e = s.DeleteSession(ctx, review); e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{project, agentHistory} {
		b, e := os.ReadFile(p)
		if e != nil || string(b) != "untouched" {
			t.Fatal("external file changed", e)
		}
	}
	output, e := s.Output(ctx, renamed.RunID)
	if e != nil || len(output) != 1 || output[0].Text != record.Text {
		t.Fatal(output, e)
	}
	rows, e := other.History(ctx, 10)
	if e != nil || len(rows) != 1 || rows[0].Deleted {
		t.Fatal("other scope changed", rows, e)
	}
}

func TestV11DeletionMigrationAndSnapshotKeepTombstones(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	path := filepath.Join(root, "db")
	s, e := store.Open(ctx, path, "a")
	if e != nil {
		t.Fatal(e)
	}
	v := sample()
	if e = s.Save(ctx, v); e != nil {
		t.Fatal(e)
	}
	s.Close()
	raw, e := sql.Open("sqlite", path)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = raw.Exec(`DROP TABLE session_deletions; PRAGMA user_version=11`); e != nil {
		t.Fatal(e)
	}
	raw.Close()
	if c, e := store.Check(ctx, path); e != nil || c.SchemaVersion != 11 {
		t.Fatal(c, e)
	}
	s, e = store.Open(ctx, path, "a")
	if e != nil {
		t.Fatal(e)
	}
	r, e := s.PreviewSessionDeletion(ctx, v.ID)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.DeleteSession(ctx, r); e != nil {
		t.Fatal(e)
	}
	s.Close()
	backup := filepath.Join(root, "backup")
	if e = store.Snapshot(ctx, path, backup); e != nil {
		t.Fatal(e)
	}
	s, e = store.Open(ctx, backup, "a")
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	rows, e := s.History(ctx, 10)
	if e != nil || len(rows) != 1 || !rows[0].Deleted {
		t.Fatal(rows, e)
	}
	if c, e := store.Check(ctx, backup); e != nil || c.SchemaVersion != 12 {
		t.Fatal(c, e)
	}
}

func TestDeletionReviewRejectsRunInsertedByAnotherConnection(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "db")
	s, e := store.Open(ctx, path, "a")
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	v := sample()
	if e = s.Save(ctx, v); e != nil {
		t.Fatal(e)
	}
	review, e := s.PreviewSessionDeletion(ctx, v.ID)
	if e != nil {
		t.Fatal(e)
	}
	other, e := store.Open(ctx, path, "a")
	if e != nil {
		t.Fatal(e)
	}
	defer other.Close()
	next := v
	next.RunID = "33333333333333333333333333333333"
	next.BackendID = "new_backend"
	if e = other.Save(ctx, next); e != nil {
		t.Fatal(e)
	}
	if e = s.DeleteSession(ctx, review); e == nil {
		t.Fatal("stale Run collection was deleted")
	}
	rows, e := s.History(ctx, 10)
	if e != nil || len(rows) != 2 || rows[0].Deleted || rows[1].Deleted {
		t.Fatal(rows, e)
	}
}
