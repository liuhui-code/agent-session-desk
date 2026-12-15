package attentionhttp

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
)

func fixture(t *testing.T) (*Listener, *store.Store, session.Session) {
	t.Helper()
	ctx := context.Background()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "db.sqlite3"), "test")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	s := session.Session{ID: strings.Repeat("a", 32), RunID: strings.Repeat("b", 32), BackendID: "pane-1", Title: "Fixture", Command: "agent"}
	c, err := session.NewAgentCredential(s.ID, s.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Save(ctx, s); err != nil {
		t.Fatal(err)
	}
	if err = db.BindAgent(ctx, c, s); err != nil {
		t.Fatal(err)
	}
	cfg := Config{Version: 1, Instance: "fixture-server", EventsURL: "http://127.0.0.1/events", PendingURL: "http://127.0.0.1/question", CompleteSnapshot: true,
		Fields: Fields{EventType: "/type", EventData: "/properties", RequestID: "/id", EndRequestID: "/requestID", SessionID: "/sessionID"}}
	l, err := New(cfg, []Binding{{AgentSession: "native-a", Credential: c}}, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	return l, db, s
}

func event(kind, id, sid string) []byte {
	return []byte(fmt.Sprintf(`{"type":%q,"properties":{"id":%q,"requestID":%q,"sessionID":%q}}`, kind, id, id, sid))
}

func TestLifecycleDeduplicatesAndIsolatesSessionAndRun(t *testing.T) {
	l, db, s := fixture(t)
	ctx := context.Background()
	for _, sid := range []string{"native-a", "other"} {
		for range 2 {
			if err := l.accept(ctx, "", event("question.asked", "q1", sid)); err != nil {
				t.Fatal(err)
			}
		}
	}
	rows, err := db.PendingAttention(ctx)
	if err != nil || len(rows) != 1 || rows[0].Source.RunID != s.RunID || rows[0].Version != 1 {
		t.Fatal(rows, err)
	}
	id := rows[0].ID
	if err = l.accept(ctx, "", event("question.replied", "q1", "native-a")); err != nil {
		t.Fatal(err)
	}
	if err = l.accept(ctx, "", event("question.asked", "q1", "native-a")); err != nil {
		t.Fatal(err)
	}
	got, err := db.Attention(ctx, id)
	if err != nil || got.State != "resolved" || got.Version != 2 {
		t.Fatal(got, err)
	}
	if err = l.accept(ctx, "", event("question.rejected", "q2", "native-a")); err != nil {
		t.Fatal(err)
	}
	if err = l.accept(ctx, "", event("question.asked", "q2", "native-a")); err != nil {
		t.Fatal(err)
	}
	rows, err = db.PendingAttention(ctx)
	if err != nil || len(rows) != 0 {
		t.Fatal(rows, err)
	}
	if err = db.MarkStopped(ctx, s); err != nil {
		t.Fatal(err)
	}
	if err = l.accept(ctx, "", event("question.asked", "q3", "native-a")); err == nil {
		t.Fatal("stopped Run accepted")
	}
}

func TestSnapshotFailurePreservesAndRestartReconciles(t *testing.T) {
	l, db, _ := fixture(t)
	ctx := context.Background()
	var status = 200
	var mu sync.Mutex
	body := `[{"id":"missed","sessionID":"native-a"}]`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Error("listener mutated API")
		}
		mu.Lock()
		code, response := status, body
		mu.Unlock()
		w.WriteHeader(code)
		fmt.Fprint(w, response)
	}))
	defer server.Close()
	l.config.PendingURL = server.URL
	l.config.EventsURL = server.URL + "/events"
	if err := l.reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	rows, _ := db.PendingAttention(ctx)
	if len(rows) != 1 {
		t.Fatal(rows)
	}
	mu.Lock()
	status = 500
	body = `[]`
	mu.Unlock()
	if err := l.reconcile(ctx); err == nil {
		t.Fatal("GET failure accepted")
	}
	rows, _ = db.PendingAttention(ctx)
	if len(rows) != 1 {
		t.Fatal("GET failure cleared pending")
	}
	mu.Lock()
	status = 200
	body = `{"not":"an array"}`
	mu.Unlock()
	if err := l.reconcile(ctx); err == nil {
		t.Fatal("invalid list accepted")
	}
	rows, _ = db.PendingAttention(ctx)
	if len(rows) != 1 {
		t.Fatal("invalid list cleared pending")
	}
	// New listener has no in-memory request map. Persisted provenance must suffice.
	restarted, err := New(l.config, l.bindings, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	body = `[]`
	mu.Unlock()
	if err = restarted.reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	got, err := db.Attention(ctx, rows[0].ID)
	if err != nil || got.State != "withdrawn" {
		t.Fatal(got, err)
	}
}

func TestSameRequestIDAcrossBoundSessionsAndRunIdentities(t *testing.T) {
	l, db, first := fixture(t)
	ctx := context.Background()
	second := session.Session{ID: strings.Repeat("c", 32), RunID: strings.Repeat("d", 32), BackendID: "pane-2", Command: "agent"}
	c, e := session.NewAgentCredential(second.ID, second.RunID)
	if e != nil {
		t.Fatal(e)
	}
	if e = db.Save(ctx, second); e != nil {
		t.Fatal(e)
	}
	if e = db.BindAgent(ctx, c, second); e != nil {
		t.Fatal(e)
	}
	l.bindings = append(l.bindings, Binding{AgentSession: "native-b", Credential: c})
	for _, sid := range []string{"native-a", "native-b"} {
		if e = l.accept(ctx, "", event("question.asked", "same-request", sid)); e != nil {
			t.Fatal(e)
		}
	}
	rows, e := db.PendingAttention(ctx)
	if e != nil || len(rows) != 2 || rows[0].ID == rows[1].ID {
		t.Fatal(rows, e)
	}
	if e = l.accept(ctx, "", event("question.replied", "same-request", "native-b")); e != nil {
		t.Fatal(e)
	}
	rows, e = db.PendingAttention(ctx)
	if e != nil || len(rows) != 1 || rows[0].Source.RunID != first.RunID {
		t.Fatal(rows, e)
	}
	oldID, _ := l.document(l.bindings[0], request{"same-request", "native-a"})
	rebound := l.bindings[0]
	rebound.Credential.RunID = strings.Repeat("e", 32)
	newID, _ := l.document(rebound, request{"same-request", "native-a"})
	if oldID == newID {
		t.Fatal("new Run reused old identity")
	}
}
