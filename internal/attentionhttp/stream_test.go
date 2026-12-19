package attentionhttp

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func waitFor(t *testing.T, check func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if check() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("timed out waiting for observable HTTP result")
}
func TestSSEReconnectRepairsMissedRequestsAndClosuresWithoutPOST(t *testing.T) {
	l, db, _ := fixture(t)
	var mu sync.Mutex
	snapshot := `[{"id":"initial","sessionID":"native-a"}]`
	status := 200
	posts := 0
	connections := 0
	failedReconnect := false
	messages := make(chan string, 16)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			mu.Lock()
			posts++
			mu.Unlock()
			w.WriteHeader(405)
			return
		}
		if r.URL.Path == "/question" {
			mu.Lock()
			s, b := status, snapshot
			if s != http.StatusOK && connections >= 2 {
				failedReconnect = true
			}
			mu.Unlock()
			w.WriteHeader(s)
			fmt.Fprint(w, b)
			return
		}
		mu.Lock()
		connections++
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		w.(http.Flusher).Flush()
		for {
			select {
			case <-r.Context().Done():
				return
			case text := <-messages:
				if text == "disconnect" {
					return
				}
				fmt.Fprintf(w, "data: %s\n\n", text)
				w.(http.Flusher).Flush()
			}
		}
	}))
	defer server.Close()
	l.config.EventsURL = server.URL + "/events"
	l.config.PendingURL = server.URL + "/question"
	l.retry = 5 * time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); l.Run(ctx, nil) }()
	defer func() {
		cancel()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Error("listener did not stop")
		}
	}()
	count := func(n int) bool { rows, e := db.PendingAttention(ctx); return e == nil && len(rows) == n }
	waitFor(t, func() bool { return count(1) })
	mu.Lock()
	snapshot = `[{"id":"initial","sessionID":"native-a"},{"id":"live","sessionID":"native-a"}]`
	mu.Unlock()
	for range 2 {
		messages <- string(event("question.asked", "live", "native-a"))
	}
	waitFor(t, func() bool { return count(2) })
	rows, _ := db.PendingAttention(ctx)
	for _, r := range rows {
		if r.Version != 1 {
			t.Fatal("duplicate event advanced version", r)
		}
	}
	// The original request closed and a new one appeared without any SSE delivery.
	mu.Lock()
	snapshot = `[{"id":"live","sessionID":"native-a"},{"id":"missed","sessionID":"native-a"}]`
	status = 500
	mu.Unlock()
	messages <- "disconnect"
	waitFor(t, func() bool { mu.Lock(); defer mu.Unlock(); return failedReconnect })
	if !count(2) {
		t.Fatal("failed reconnect GET lost pending")
	}
	mu.Lock()
	status = 200
	mu.Unlock()
	messages <- "disconnect"
	waitFor(t, func() bool {
		rows, _ := db.PendingAttention(ctx)
		found := false
		for _, r := range rows {
			if r.Origin != nil && r.Origin.RequestID == "missed" && r.Origin.AgentSession == "native-a" {
				found = true
			}
		}
		return len(rows) == 2 && found
	})
	// A closing event remains useful while GET fails. No answer is submitted.
	mu.Lock()
	status = 500
	mu.Unlock()
	messages <- string(event("question.replied", "live", "native-a"))
	waitFor(t, func() bool { return count(1) })
	mu.Lock()
	defer mu.Unlock()
	if posts != 0 {
		t.Fatal("read-only listener submitted decisions", posts)
	}
}
