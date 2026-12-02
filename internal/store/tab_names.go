package store

import (
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

// Include original and current names, including deleted logical sessions. No
// reservation or schema is introduced; names are display labels, never targets.
func (s *Store) lastTabNumber(ctx context.Context, q rowsReader) (uint64, error) {
	rows, err := q.QueryContext(ctx, `SELECT title FROM sessions WHERE scope=? AND title GLOB 'tab_[0-9]*' UNION ALL SELECT title FROM session_names WHERE scope=? AND title GLOB 'tab_[0-9]*'`, s.scope, s.scope)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var names session.TabNames
	for rows.Next() {
		var title string
		if err = rows.Scan(&title); err != nil {
			return 0, err
		}
		names.Observe(title)
	}
	return names.Last, rows.Err()
}
