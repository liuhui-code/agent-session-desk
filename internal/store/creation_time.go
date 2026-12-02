package store

import (
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

// Aggregate once per metadata snapshot, not once per live Session. Retain
// timestamps for observed IDs only; never materialize the full Run history.
func (s *Store) creationTimes(ctx context.Context, q rowsReader, items []session.Session) (map[string]int64, error) {
	result := make(map[string]int64, len(items))
	if len(items) == 0 {
		return result, nil
	}
	for _, v := range items {
		result[v.ID] = 0
	}
	rows, err := q.QueryContext(ctx, `SELECT session_id,min(recorded_ns) FROM runs WHERE scope=? GROUP BY session_id`, s.scope)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var recorded int64
		if err = rows.Scan(&id, &recorded); err != nil {
			return nil, err
		}
		if _, wanted := result[id]; wanted {
			result[id] = recorded
		}
	}
	return result, rows.Err()
}
