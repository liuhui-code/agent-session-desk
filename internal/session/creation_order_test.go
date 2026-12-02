package session

import (
	"fmt"
	"testing"
	"time"
)

func TestDefaultOrderIsChronologicalAndRenameDoesNotMoveIt(t *testing.T) {
	var rows []Session
	for i := 12; i >= 1; i-- {
		rows = append(rows, Session{ID: fmt.Sprint(i), Title: fmt.Sprintf("tab_%d", i), CreatedAt: time.Unix(int64(i), 0)})
	}
	SortSessions(rows)
	for i, v := range rows {
		if v.Title != fmt.Sprintf("tab_%d", i+1) {
			t.Fatalf("created order changed: index %d = %s", i, v.Title)
		}
	}
	rows[0].Title = "zzz renamed"
	SortSessions(rows)
	if rows[0].ID != "1" {
		t.Fatal("rename moved original session")
	}
}
