package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

const deletionSchema = `CREATE TABLE session_deletions(scope TEXT NOT NULL,session_id TEXT NOT NULL,deleted_ns INTEGER NOT NULL CHECK(deleted_ns>0),PRIMARY KEY(scope,session_id),FOREIGN KEY(scope,session_id) REFERENCES sessions(scope,id));`
const deletionColumns = `SELECT scope,session_id,deleted_ns FROM session_deletions LIMIT 0`

var ErrSessionDeleted = errors.New("Session deleted from this application; retained history is read-only")

func (s *Store) isDeleted(ctx context.Context, q rowReader, id string) (bool, error) {
	var deleted bool
	err := q.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM session_deletions WHERE scope=? AND session_id=?)`, s.scope, id).Scan(&deleted)
	return deleted, err
}

func (s *Store) PreviewSessionDeletion(ctx context.Context, id string) (session.Deletion, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return session.Deletion{}, err
	}
	defer tx.Rollback()
	review, err := s.previewSessionDeletion(ctx, tx, id)
	if err != nil {
		return review, err
	}
	return review, tx.Commit()
}

func (s *Store) previewSessionDeletion(ctx context.Context, tx *sql.Tx, id string) (session.Deletion, error) {
	var review session.Deletion
	if !session.ValidID(id) {
		return review, fmt.Errorf("full Session ID required")
	}
	if deleted, err := s.isDeleted(ctx, tx, id); err != nil {
		return review, err
	} else if deleted {
		return review, ErrSessionDeleted
	}
	v, err := s.latestRecoveryRun(ctx, tx, id)
	if err != nil {
		return review, err
	}
	view, err := s.workspace(ctx, tx, []session.Session{v})
	if err != nil {
		return review, err
	}
	review.Target = view.Sessions[0]
	var pending bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM recovery_attempts a JOIN runs r ON r.scope=a.scope AND r.id=a.run_id WHERE a.scope=? AND a.session_id=? AND a.state='launch_unknown' AND r.stopped_ns IS NULL AND NOT EXISTS(SELECT 1 FROM pane_exits e WHERE e.scope=r.scope AND e.run_id=r.id))`, s.scope, id).Scan(&pending)
	if err != nil {
		return review, err
	}
	if pending {
		return review, fmt.Errorf("recovery launch remains unknown; verify its outcome before deleting")
	}
	hash := sha256.New()
	encoder := json.NewEncoder(hash)
	if err = encoder.Encode(s.scope); err != nil {
		return review, err
	}
	if err = encoder.Encode(review.Target); err != nil {
		return review, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT id,backend_id,launch_title,launch_command,recorded_ns FROM runs WHERE scope=? AND session_id=? ORDER BY id`, s.scope, id)
	if err != nil {
		return review, err
	}
	defer rows.Close()
	for rows.Next() {
		var run, backend, title, command string
		var at int64
		if err = rows.Scan(&run, &backend, &title, &command, &at); err != nil {
			return review, err
		}
		if err = encoder.Encode([]any{run, backend, title, command, at}); err != nil {
			return review, err
		}
		review.Runs++
	}
	if err = rows.Err(); err != nil {
		return review, err
	}
	review.Stamp = hex.EncodeToString(hash.Sum(nil))
	return review, nil
}

// DeleteSession only commits a tombstone. Manager must separately verify that
// the backend has no terminal for this Session; no filesystem deletion occurs.
func (s *Store) DeleteSession(ctx context.Context, expected session.Deletion) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	current, err := s.previewSessionDeletion(ctx, tx, expected.Target.ID)
	if err != nil {
		return err
	}
	if expected.Stamp == "" || current.Stamp != expected.Stamp || current.Runs != expected.Runs {
		return fmt.Errorf("Session changed after review; no deletion committed")
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO session_deletions VALUES(?,?,?)`, s.scope, expected.Target.ID, time.Now().UnixNano()); err != nil {
		return err
	}
	// Revoke app credentials and pending notifications atomically with removal.
	if _, err = tx.ExecContext(ctx, `DELETE FROM agent_credentials WHERE scope=? AND run_id IN (SELECT id FROM runs WHERE scope=? AND session_id=?)`, s.scope, s.scope, expected.Target.ID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE attention SET state='invalidated',updated_ns=? WHERE scope=? AND state='pending' AND run_id IN (SELECT id FROM runs WHERE scope=? AND session_id=?)`, time.Now().UnixNano(), s.scope, s.scope, expected.Target.ID); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("deletion commit unconfirmed; refresh before another review: %w", err)
	}
	return nil
}

// DeletedSessions checks only caller-held identities, not the complete deletion
// history. One read snapshot, bounded SQL batches, no terminal/filesystem work.
func (s *Store) DeletedSessions(ctx context.Context, ids []string) ([]string, error) {
	unique := make([]string, 0, len(ids))
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if !session.ValidID(id) {
			return nil, fmt.Errorf("full Session ID required")
		}
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}
	if len(unique) == 0 {
		return nil, nil
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var out []string
	for len(unique) > 0 {
		n := min(128, len(unique))
		args := []any{s.scope}
		marks := make([]string, n)
		for i, id := range unique[:n] {
			args = append(args, id)
			marks[i] = "?"
		}
		rows, e := tx.QueryContext(ctx, `SELECT session_id FROM session_deletions WHERE scope=? AND session_id IN (`+strings.Join(marks, ",")+`)`, args...)
		if e != nil {
			return nil, e
		}
		for rows.Next() {
			var id string
			if e = rows.Scan(&id); e != nil {
				rows.Close()
				return nil, e
			}
			out = append(out, id)
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return nil, e
		}
		unique = unique[n:]
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CheckSessionNotDeleted(ctx context.Context, id string) error {
	if !session.ValidID(id) {
		return fmt.Errorf("full Session ID required")
	}
	deleted, err := s.isDeleted(ctx, s.db, id)
	if err != nil {
		return err
	}
	if deleted {
		return ErrSessionDeleted
	}
	return nil
}
