package manager_test

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/manager"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
	"path/filepath"
	"testing"
)

type deletionTerminal struct {
	terminal
	stopErr error
	retain  bool
}

func (f *deletionTerminal) Stop(_ context.Context, v session.Session) error {
	f.stops++
	if f.stopErr != nil {
		return f.stopErr
	}
	if !f.retain {
		next := []session.Session{}
		for _, w := range f.items {
			if w.ID != v.ID || w.RunID != v.RunID {
				next = append(next, w)
			}
		}
		f.items = next
	}
	return nil
}
func TestDeleteStopsOnlyReviewedSessionAndSuppressesLaterRediscovery(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "delete.sqlite3"), "scope")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a := observed()
	b := a
	b.ID = "33333333333333333333333333333333"
	b.RunID = "44444444444444444444444444444444"
	b.BackendID = "other"
	f := &deletionTerminal{terminal: terminal{items: []session.Session{a, b}}}
	m := manager.New(f, db)
	if _, e := m.Workspace(ctx); e != nil {
		t.Fatal(e)
	}
	review, err := m.PreviewSessionDeletion(ctx, a.ID)
	if err != nil || !review.StopRequired {
		t.Fatal(review, err)
	}
	if f.stops != 0 {
		t.Fatal("preview stopped terminal")
	}
	if err = m.DeleteSession(ctx, review); err != nil {
		t.Fatal(err)
	}
	f.items = append(f.items, a)
	view, err := m.Workspace(ctx)
	if err != nil || len(view.Sessions) != 1 || view.Sessions[0].ID != b.ID || f.stops != 1 || f.starts != 0 {
		t.Fatal(view, err, f.stops)
	}
}

func TestDeletionReviewRejectsChangesAndNeverHidesUnconfirmedStop(t *testing.T) {
	for _, change := range []string{"name", "run", "duplicate", "unknown", "stop-failure", "still-present", "absent"} {
		t.Run(change, func(t *testing.T) {
			ctx := context.Background()
			db, err := store.Open(ctx, filepath.Join(t.TempDir(), "delete.sqlite3"), "scope")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			a := observed()
			f := &deletionTerminal{terminal: terminal{items: []session.Session{a}}}
			m := manager.New(f, db)
			if _, err = m.Workspace(ctx); err != nil {
				t.Fatal(err)
			}
			if change == "absent" {
				f.items = nil
			}
			review, err := m.PreviewSessionDeletion(ctx, a.ID)
			if err != nil {
				t.Fatal(err)
			}
			switch change {
			case "name":
				_, err = db.Rename(ctx, review.Target, "renamed")
			case "run":
				f.items[0].RunID = "33333333333333333333333333333333"
				f.items[0].BackendID = "new-run"
			case "duplicate":
				f.items = append(f.items, a)
			case "unknown":
				f.err = fmt.Errorf("discovery unavailable")
			case "stop-failure":
				f.stopErr = fmt.Errorf("stop uncertain")
			case "still-present":
				f.retain = true
			}
			if err != nil {
				t.Fatal(err)
			}
			err = m.DeleteSession(ctx, review)
			if change == "absent" {
				if err != nil || f.stops != 0 {
					t.Fatal(err, f.stops)
				}
				return
			}
			if err == nil {
				t.Fatal("unreviewed or uncertain outcome committed deletion")
			}
			rows, e := db.History(ctx, 10)
			if e != nil || len(rows) == 0 || rows[0].Deleted {
				t.Fatal(rows, e)
			}
			want := 0
			if change == "stop-failure" || change == "still-present" {
				want = 1
			}
			if f.stops != want {
				t.Fatal("wrong terminal effects", f.stops, want)
			}
		})
	}
}

func TestDeletionSQLFailureAfterStopKeepsRecordedStopAndSessionHistory(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "db")
	db, e := store.Open(ctx, path, "scope")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	a := observed()
	f := &deletionTerminal{terminal: terminal{items: []session.Session{a}}}
	m := manager.New(f, db)
	if _, e := m.Workspace(ctx); e != nil {
		t.Fatal(e)
	}
	review, e := m.PreviewSessionDeletion(ctx, a.ID)
	if e != nil {
		t.Fatal(e)
	}
	raw, e := sql.Open("sqlite", path)
	if e != nil {
		t.Fatal(e)
	}
	defer raw.Close()
	if _, e = raw.Exec(`CREATE TRIGGER refuse_deletion BEFORE INSERT ON session_deletions BEGIN SELECT RAISE(ABORT,'synthetic commit failure'); END`); e != nil {
		t.Fatal(e)
	}
	if e = m.DeleteSession(ctx, review); e == nil {
		t.Fatal("failed deletion reported success")
	}
	rows, e := db.History(ctx, 10)
	if e != nil || len(rows) != 1 || rows[0].Deleted || rows[0].StopConfirmedAt == nil || f.stops != 1 {
		t.Fatal(rows, e, f.stops)
	}
	if _, e = db.PreviewSessionDeletion(ctx, a.ID); e != nil {
		t.Fatal("uncommitted deletion hid Session", e)
	}
}

func TestDeletionPreviewDoesNotPublishNewDiscoveryBeforeConfirmation(t *testing.T) {
	ctx := context.Background()
	db, e := store.Open(ctx, filepath.Join(t.TempDir(), "db"), "scope")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	a := observed()
	if e = db.Save(ctx, a); e != nil {
		t.Fatal(e)
	}
	replacement := a
	replacement.RunID = "33333333333333333333333333333333"
	replacement.BackendID = "replacement"
	f := &deletionTerminal{terminal: terminal{items: []session.Session{replacement}}}
	m := manager.New(f, db)
	_, _ = m.PreviewSessionDeletion(ctx, a.ID)
	rows, e := db.History(ctx, 10)
	if e != nil || len(rows) != 1 || rows[0].Session.RunID != a.RunID || f.stops != 0 {
		t.Fatal("preview changed stored Run set", rows, e)
	}
}
