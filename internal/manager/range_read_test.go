package manager_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/manager"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
)

type rangedReader interface {
	ReadRange(context.Context, session.Session, int, int) (session.OutputRecord, error)
}
type rangeTerminal struct {
	terminal
	reads      int
	target     session.Session
	start, end int
}

func (f *rangeTerminal) CaptureRange(_ context.Context, v session.Session, start, end int) (session.Preview, error) {
	f.reads++
	f.target = v
	f.start = start
	f.end = end
	return session.Preview{Text: "history\ncurrent\n"}, nil
}
func TestReadRangePersistsOriginalSnapshotWithoutInputOrNewRun(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "metadata.sqlite3"), "a")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	v := observed()
	f := &rangeTerminal{terminal: terminal{items: []session.Session{v}}}
	m := manager.New(f, db)
	if _, err = m.List(ctx); err != nil {
		t.Fatal(err)
	}
	c, ok := any(m).(rangedReader)
	if !ok {
		t.Fatal("manager has no bounded range read")
	}
	r, err := c.ReadRange(ctx, v, -1, 0)
	if err != nil || r.Text != "history\ncurrent\n" || r.RunID != v.RunID || r.Complete {
		t.Fatalf("saved range: %+v %v", r, err)
	}
	rows, err := manager.New(nil, db).Output(ctx, v.RunID)
	if err != nil || len(rows) != 1 || rows[0].ID != r.ID || rows[0].Text != r.Text {
		t.Fatalf("offline snapshot: %+v %v", rows, err)
	}
	if f.reads != 1 || f.target != v || f.start != -1 || f.end != 0 || f.starts != 0 || f.stops != 0 {
		t.Fatal("range changed target, bounds or lifetime")
	}
}

func TestReadRangeRejectsUnsupportedAndInvalidRequestsWithoutFallback(t *testing.T) {
	ctx := context.Background()
	v := observed()
	f := &rangeTerminal{}
	if _, err := manager.New(f, nil).ReadRange(ctx, v, -2000, 0); err == nil || f.reads != 0 {
		t.Fatal("invalid range captured")
	}
	legacy := &outputTerminal{}
	if _, err := manager.New(legacy, nil).ReadRange(ctx, v, 0, 0); err == nil || legacy.captures != 0 {
		t.Fatal("unsupported backend fell back to a different snapshot")
	}
}
