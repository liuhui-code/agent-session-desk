package updater

import (
	"bytes"
	"context"
	"errors"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReviewBindsVerifiedCandidateWithoutSwitchingOrBackingUp(t *testing.T) {
	e, c, product := setup(t)
	ctx := context.Background()
	if err := e.Stage(ctx, c, bytes.NewReader(product)); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(e.Root, "alpha.json"))
	e.Offline = func(context.Context, func() error) error { t.Fatal("review took offline gate"); return nil }
	e.Backup = func(context.Context, string, string) error { t.Fatal("review backed up live data"); return nil }
	p := Probe{Protocol: 1, Platform: c.Platform, Revision: c.Revision, Compatibility: c.Compatibility}
	r, err := e.Review(ctx, filepath.Join(e.Root, "old.exe"), p)
	if err != nil || r.Tag != c.Tag || r.Revision != c.Revision || r.PlanID == "" {
		t.Fatal(r, err)
	}
	after, _ := os.ReadFile(filepath.Join(e.Root, "alpha.json"))
	if !bytes.Equal(before, after) {
		t.Fatal("review changed installation")
	}
}

func TestReviewedApplyRejectsReplacedPlanWithoutAnyOfflineSideEffects(t *testing.T) {
	e, c, p := setup(t)
	ctx := context.Background()
	if err := e.Stage(ctx, c, bytes.NewReader(p)); err != nil {
		t.Fatal(err)
	}
	probe := Probe{Protocol: 1, Platform: c.Platform, Revision: c.Revision, Compatibility: c.Compatibility}
	r, err := e.Review(ctx, filepath.Join(e.Root, "old.exe"), probe)
	if err != nil {
		t.Fatal(err)
	}
	if err = e.Discard(ctx); err != nil {
		t.Fatal(err)
	}
	c.Tag += "-different"
	if err = e.Stage(ctx, c, bytes.NewReader(p)); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(e.Root, "alpha.json"))
	e.Backup = func(context.Context, string, string) error { t.Fatal("changed plan backed up"); return nil }
	if _, err = e.ApplyReviewed(ctx, r.PlanID); err == nil {
		t.Fatal("changed plan installed")
	}
	after, _ := os.ReadFile(filepath.Join(e.Root, "alpha.json"))
	if !bytes.Equal(before, after) {
		t.Fatal("changed plan switched entrypoint")
	}
}

func TestUpdateReviewRejectsUnverifiedIdentityAndCandidate(t *testing.T) {
	for _, kind := range []string{"dirty", "platform", "other-program", "runtime", "candidate", "probe", "formats", "intent"} {
		t.Run(kind, func(t *testing.T) {
			e, c, p := setup(t)
			ctx := context.Background()
			if err := e.Stage(ctx, c, bytes.NewReader(p)); err != nil {
				t.Fatal(err)
			}
			probe := Probe{Protocol: 1, Platform: c.Platform, Revision: c.Revision, Compatibility: c.Compatibility}
			self := filepath.Join(e.Root, "old.exe")
			switch kind {
			case "dirty":
				probe.Dirty = true
			case "platform":
				probe.Platform = "linux/amd64"
			case "other-program":
				self = filepath.Join(e.Root, "other.exe")
				os.WriteFile(self, []byte("old"), 0600)
			case "runtime":
				os.WriteFile(filepath.Join(e.Root, "terminal-runtime", "psmux.exe"), []byte("changed"), 0600)
			case "candidate":
				os.WriteFile(filepath.Join(e.Root, work, "candidate.exe"), []byte("changed"), 0600)
			case "probe":
				e.Probe = func(context.Context, string) (Probe, error) { return Probe{}, errors.New("bad probe") }
			case "formats":
				probe.Compatibility.Metadata = 11
			case "intent":
				os.WriteFile(filepath.Join(e.Root, work, "intent.json"), []byte("{}"), 0600)
			}
			if r, err := e.Review(ctx, self, probe); err == nil || r.PlanID != "" {
				t.Fatal("unsafe review", r, err)
			}
		})
	}
}

func TestReviewedSwitchBacksUpRealSQLiteAndRollbackKeepsLaterSessionMetadata(t *testing.T) {
	e, c, p := setup(t)
	ctx := context.Background()
	metadata := filepath.Join(e.Root, "data", "state", "metadata.sqlite3")
	if err := os.Remove(metadata); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(ctx, metadata, "update-review")
	if err != nil {
		t.Fatal(err)
	}
	v := session.Session{ID: strings.Repeat("1", 32), RunID: strings.Repeat("2", 32), BackendID: "asd_fixture", Title: "before", Command: "fixture", TerminalState: session.TerminalAvailable}
	if err = db.Save(ctx, v); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	e.Check = func(ctx context.Context, p string) (int, error) {
		r, err := store.Check(ctx, p)
		return r.SchemaVersion, err
	}
	e.Backup = func(ctx context.Context, src, dst string) error {
		return store.SnapshotFixed(ctx, src, dst, filepath.Join(filepath.Dir(dst), "backup.capture.tmp"))
	}
	if err = e.Stage(ctx, c, bytes.NewReader(p)); err != nil {
		t.Fatal(err)
	}
	r, err := e.Review(ctx, filepath.Join(e.Root, "old.exe"), Probe{Protocol: 1, Platform: c.Platform, Revision: c.Revision, Compatibility: c.Compatibility})
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := e.ApplyReviewed(ctx, r.PlanID)
	if err != nil {
		t.Fatal(err)
	}
	if receipt.Backup == "" {
		t.Fatal("missing metadata backup")
	}
	if _, err = store.Check(ctx, filepath.Join(e.Root, work, receipt.Backup)); err != nil {
		t.Fatal(err)
	}
	entry, err := Entrypoint(ctx, e.Root)
	if err != nil || filepath.Base(entry) != receipt.Current {
		t.Fatal(entry, err)
	}
	db, err = store.Open(ctx, metadata, "update-review")
	if err != nil {
		t.Fatal(err)
	}
	v.ID = strings.Repeat("3", 32)
	v.RunID = strings.Repeat("4", 32)
	v.BackendID = "second"
	v.Title = "after"
	if err = db.Save(ctx, v); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if _, err = e.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	db, err = store.Open(ctx, metadata, "update-review")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	history, err := db.History(ctx, 10)
	if err != nil || len(history) != 2 {
		t.Fatal("rollback lost newer work", history, err)
	}
}
