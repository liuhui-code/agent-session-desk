package store_test

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/store"
)

// A failed Open must return a real bounded lock error, not a partial Store.
// The caller's later explicit Open is distinct from retrying any external task.
func TestOpenHeldWriterPreservesSchemaAndRecovers(t *testing.T) {
	for _, version := range []int{0, 11, 12} {
		t.Run(fmt.Sprintf("v%d", version), func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "metadata.sqlite3")
			if version != 0 {
				db, e := store.Open(ctx, path, "scope")
				if e != nil {
					t.Fatal(e)
				}
				if e = db.Save(ctx, sample()); e != nil {
					t.Fatal(e)
				}
				db.Close()
			}
			raw, e := sql.Open("sqlite", path)
			if e != nil {
				t.Fatal(e)
			}
			defer raw.Close()
			if version == 11 {
				if _, e = raw.Exec("DROP TABLE session_deletions; PRAGMA user_version=11"); e != nil {
					t.Fatal(e)
				}
			}
			conn, e := raw.Conn(ctx)
			if e != nil {
				t.Fatal(e)
			}
			defer conn.Close()
			if _, e = conn.ExecContext(ctx, "BEGIN IMMEDIATE"); e != nil {
				t.Fatal(e)
			}
			defer conn.ExecContext(ctx, "ROLLBACK")
			start := time.Now()
			db, e := store.Open(ctx, path, "scope")
			t.Logf("schema=%d stage=Open/init elapsed=%v error=%T %v", version, time.Since(start), e, e)
			if db != nil || !replyBusy(e) {
				if db != nil {
					db.Close()
				}
				t.Fatalf("expected typed SQLITE_BUSY and no Store: %v", e)
			}
			var seen int
			if e = conn.QueryRowContext(ctx, "PRAGMA user_version").Scan(&seen); e != nil || seen != version {
				t.Fatalf("failed Open changed schema: %d %v", seen, e)
			}
			if _, e = conn.ExecContext(ctx, "ROLLBACK"); e != nil {
				t.Fatal(e)
			}
			if version != 0 {
				before := filepath.Join(t.TempDir(), "before.sqlite3")
				if e = store.Snapshot(ctx, path, before); e != nil {
					t.Fatal(e)
				}
				check, e := store.Check(ctx, before)
				if e != nil || check.SchemaVersion != version {
					t.Fatalf("original backup lost: %+v %v", check, e)
				}
			}
			db, e = store.Open(ctx, path, "scope")
			if e != nil {
				t.Fatal(e)
			}
			rows, e := db.History(ctx, 100)
			db.Close()
			want := 0
			if version != 0 {
				want = 1
			}
			if e != nil || len(rows) != want {
				t.Fatalf("recovery lost records: %+v %v", rows, e)
			}
			if want == 1 && (rows[0].Session.ID != sample().ID || rows[0].Session.RunID != sample().RunID) {
				t.Fatal("identity changed", rows)
			}
			check, e := store.Check(ctx, path)
			if e != nil || check.SchemaVersion != 12 {
				t.Fatalf("migration not complete: %+v %v", check, e)
			}
		})
	}
}

func TestConcurrentOpenSeparatesBoundedRefusalFromCommittedData(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "db")
	var wg sync.WaitGroup
	start := make(chan struct{})
	results := make(chan error, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			db, e := store.Open(ctx, path, "scope")
			if e == nil {
				e = db.Close()
			}
			results <- e
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	successes := 0
	for e := range results {
		if e == nil {
			successes++
		} else if !replyBusy(e) {
			t.Fatal("unexpected Open failure", e)
		}
	}
	if successes == 0 {
		t.Fatal("no migrator completed")
	}
	db, e := store.Open(ctx, path, "scope")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	rows, e := db.History(ctx, 10)
	if e != nil || len(rows) != 0 {
		t.Fatal("Open invented records", rows, e)
	}
	t.Logf("concurrent Open successes=%d bounded_refusals=%d", successes, 4-successes)
}

func TestSaveHeldWriterLeavesNoPartialRecord(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "db")
	db, e := store.Open(ctx, path, "scope")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	raw, e := sql.Open("sqlite", path)
	if e != nil {
		t.Fatal(e)
	}
	defer raw.Close()
	if _, e = raw.Exec("BEGIN IMMEDIATE"); e != nil {
		t.Fatal(e)
	}
	defer raw.Exec("ROLLBACK")
	if e = db.Save(ctx, sample()); !replyBusy(e) {
		t.Fatal("expected typed Save refusal", e)
	}
	if _, e = raw.Exec("ROLLBACK"); e != nil {
		t.Fatal(e)
	}
	rows, e := db.History(ctx, 10)
	if e != nil || len(rows) != 0 {
		t.Fatal("failed Save left a record", rows, e)
	}
	if e = db.Save(ctx, sample()); e != nil {
		t.Fatal(e)
	}
	rows, e = db.History(ctx, 10)
	if e != nil || len(rows) != 1 || rows[0].Session.RunID != sample().RunID {
		t.Fatal("explicit post-unlock save lost identity", rows, e)
	}
}
