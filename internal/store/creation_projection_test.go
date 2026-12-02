package store_test

import (
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
	"path/filepath"
	"testing"
	"time"
)

// Old mutation tests compare all prior fields; creation metadata is independently
// checked below rather than pretending a raw backend observation supplied it.
func sameSessionBeforeCreationProjection(a, b session.Session) bool {
	a.CreatedAt = time.Time{}
	b.CreatedAt = time.Time{}
	return a == b
}

func TestCreationProjectionAndTabNamesSurviveRenameAndReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "metadata.sqlite3")
	db, err := store.Open(ctx, path, "scope")
	if err != nil {
		t.Fatal(err)
	}
	a, b := sample(), sample()
	a.Title = "tab_1"
	b.Title = "tab_2"
	b.ID = "b" + b.ID[1:]
	b.RunID = "b" + b.RunID[1:]
	b.BackendID = "second"
	if err = db.Save(ctx, a); err != nil {
		t.Fatal(err)
	}
	if err = db.Save(ctx, b); err != nil {
		t.Fatal(err)
	}
	view, err := db.Workspace(ctx, []session.Session{b, a})
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Sessions) != 2 || view.Sessions[0].ID != a.ID || view.Sessions[0].CreatedAt.IsZero() || view.LastTabNumber != 2 {
		t.Fatal(view)
	}
	created := view.Sessions[0].CreatedAt
	if _, err = db.Rename(ctx, view.Sessions[0], "zzz renamed"); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = store.Open(ctx, path, "scope")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	view, err = db.Workspace(ctx, []session.Session{b, a})
	if err != nil {
		t.Fatal(err)
	}
	if view.Sessions[0].ID != a.ID || !view.Sessions[0].CreatedAt.Equal(created) || view.LastTabNumber != 2 {
		t.Fatal("rename/reopen changed creation order or numbering", view)
	}
	empty, err := db.Workspace(ctx, nil)
	if err != nil || empty.LastTabNumber != 2 {
		t.Fatal("closed/history-only sessions lost numbering", empty, err)
	}
	if err = db.Save(ctx, view.Sessions[0]); err == nil {
		t.Fatal("creation projection accepted as raw discovery")
	}
	other, err := store.Open(ctx, path, "other-scope")
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	isolated, err := other.Workspace(ctx, nil)
	if err != nil || isolated.LastTabNumber != 0 {
		t.Fatal("tab numbering crossed scope", isolated.LastTabNumber, err)
	}
}
