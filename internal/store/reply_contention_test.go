package store_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

func replyBusy(err error) bool {
	var code *sqlite.Error
	return errors.As(err, &code) && code.Code()&0xff == sqlite3.SQLITE_BUSY
}

func TestReplySameIDReturnsBoundedBusyThenOriginalRecordAfterUnlock(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	path := filepath.Join(t.TempDir(), "metadata.sqlite3")
	db, err := store.Open(ctx, path, "a")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	v := sample()
	c := replyCredential(v)
	if err = db.Save(ctx, v); err != nil {
		t.Fatal(err)
	}
	if err = db.BindAgent(ctx, c, v); err != nil {
		t.Fatal(err)
	}
	msg := session.Message{ID: strings.Repeat("a", 32), Target: v, Body: "request", Fingerprint: strings.Repeat("b", 64)}
	if _, err = db.QueueMessage(ctx, msg); err != nil {
		t.Fatal(err)
	}
	r := session.ReplyRequest{ID: strings.Repeat("c", 32), ReplyTo: msg.ID, Body: "result", Claim: claimForReply(t, db, c, msg.ID)}
	original, err := db.RecordReply(ctx, c, r)
	if err != nil {
		t.Fatal(err)
	}
	locker, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer locker.Close()
	conn, err := locker.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err = conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	defer conn.ExecContext(context.Background(), "ROLLBACK")
	_, err = db.RecordReply(ctx, c, r)
	if !replyBusy(err) {
		t.Fatalf("held writer did not produce bounded SQLITE_BUSY: %T %v", err, err)
	}
	if _, err = conn.ExecContext(ctx, "ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	retried, err := db.RecordReply(ctx, c, r)
	if err != nil || retried.ID != original.ID || retried.Body != original.Body || !retried.RecordedAt.Equal(original.RecordedAt) {
		t.Fatalf("retry replaced or lost original: %+v %v", retried, err)
	}
	rows, err := db.Replies(ctx, msg.ID)
	if err != nil || len(rows) != 1 || rows[0].ID != original.ID {
		t.Fatalf("result rows: %+v %v", rows, err)
	}
}
