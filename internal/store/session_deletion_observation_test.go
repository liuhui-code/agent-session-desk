package store_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
)

func TestDeletionObservationScopedBatchedAndNoOtherHistoryLoaded(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "state.db")
	a, err := store.Open(ctx, path, "scope-a")
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := store.Open(ctx, path, "scope-b")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	var ids []string
	target := sample()
	for i := 0; i < 260; i++ {
		ids = append(ids, fmt.Sprintf("%032x", i+1))
	}
	target.ID = ids[129]
	for _, db := range []*store.Store{a, b} {
		if err = db.Save(ctx, target); err != nil {
			t.Fatal(err)
		}
	}
	review, err := a.PreviewSessionDeletion(ctx, target.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err = a.DeleteSession(ctx, review); err != nil {
		t.Fatal(err)
	}
	if ids, err := a.DeletedSessions(ctx, append(ids, target.ID)); err != nil || len(ids) != 1 || ids[0] != target.ID {
		t.Fatal("batched status did not return only requested deletion", ids, err)
	}
	if ids, err := b.DeletedSessions(ctx, ids); err != nil || len(ids) != 0 {
		t.Fatal("scope leak", ids, err)
	}
	if ids, err := a.DeletedSessions(ctx, []string{ids[0]}); err != nil || len(ids) != 0 {
		t.Fatal("unrequested history loaded", ids, err)
	}
	if _, err = a.DeletedSessions(ctx, []string{"invalid"}); err == nil {
		t.Fatal("invalid identity accepted")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err = a.DeletedSessions(cancelled, ids); !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled query continued", err)
	}
	replacement := target
	replacement.RunID = "cccccccccccccccccccccccccccccccc"
	if err = a.Save(ctx, replacement); !errors.Is(err, store.ErrSessionDeleted) {
		t.Fatal("new Run resurrected deleted logical Session", err)
	}
}

func TestDeletionRetainsLaunchMetadataAndExternalAgentProjectFiles(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db, err := store.Open(ctx, filepath.Join(root, "state.db"), "scope")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	project := filepath.Join(root, "project")
	agent := filepath.Join(root, "external-agent-history")
	for _, dir := range []string{project, agent} {
		if err = os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{filepath.Join(project, "owned-project.md"): "controlled project marker", filepath.Join(agent, "thread.json"): "controlled external Agent history marker"}
	for path, text := range files {
		if err = os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	v := sample()
	if err = db.Save(ctx, v); err != nil {
		t.Fatal(err)
	}
	if err = db.SaveLaunch(ctx, v, session.Launch{Name: v.Title, Executable: "fixture.exe", Dir: project}); err != nil {
		t.Fatal(err)
	}
	review, err := db.PreviewSessionDeletion(ctx, v.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.DeleteSession(ctx, review); err != nil {
		t.Fatal(err)
	}
	for path, text := range files {
		data, e := os.ReadFile(path)
		if e != nil || string(data) != text {
			t.Fatal("delete changed external file", e)
		}
	}
	history, err := db.History(ctx, 10)
	if err != nil || len(history) != 1 || !history[0].Deleted {
		t.Fatal("app audit history not retained", err)
	}
	if _, err = db.RecoveryReview(ctx, v.ID); err == nil {
		t.Fatal("retained launch still authorized recovery")
	}
}
