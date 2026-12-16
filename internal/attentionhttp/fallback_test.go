package attentionhttp

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestFailedSSEStillCalibratesQuestionWithoutClaimingHealthy(t *testing.T) {
	for _, status := range []int{401, 404, 503, 200} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			t.Parallel()
			l, db, source := fixture(t)
			var streams, gets, mutations atomic.Int32
			var healthy atomic.Bool
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" {
					mutations.Add(1)
					w.WriteHeader(405)
					return
				}
				if r.URL.Path == "/question" {
					gets.Add(1)
					fmt.Fprint(w, `[{"id":"initial","sessionID":"native-a"}]`)
					return
				}
				streams.Add(1)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(status)
				fmt.Fprint(w, `{}`)
			}))
			defer server.Close()
			l.config.EventsURL, l.config.PendingURL = server.URL+"/events", server.URL+"/question"
			l.retry, l.refresh = 5*time.Millisecond, time.Hour
			ctx, cancel := context.WithCancel(context.Background())
			done := make(chan struct{})
			go func() {
				defer close(done)
				l.Run(ctx, func(ok bool) {
					if ok {
						healthy.Store(true)
					}
				})
			}()
			defer func() { cancel(); <-done }()
			waitFor(t, func() bool {
				rows, err := db.PendingAttention(ctx)
				return err == nil && len(rows) == 1 && streams.Load() >= 4
			})
			rows, err := db.PendingAttention(ctx)
			if err != nil || len(rows) != 1 || rows[0].Source.RunID != source.RunID || rows[0].Version != 1 {
				t.Fatal("wrong fallback identity", rows, err)
			}
			if gets.Load() != 1 || healthy.Load() || mutations.Load() != 0 {
				t.Fatal("unbounded fallback, false health or HTTP mutation", gets.Load(), healthy.Load(), mutations.Load())
			}
		})
	}
}

func TestFallbackRepeatsRetainsFailedGETClearsAndRecoversSSE(t *testing.T) {
	l, db, _ := fixture(t)
	var mode, gets, mutations atomic.Int32
	var healthy atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			mutations.Add(1)
			w.WriteHeader(405)
			return
		}
		if r.URL.Path == "/question" {
			gets.Add(1)
			switch mode.Load() {
			case 0:
				fmt.Fprint(w, `[{"id":"q1","sessionID":"native-a"}]`)
			case 1:
				w.WriteHeader(500)
				fmt.Fprint(w, `[]`)
			case 2:
				fmt.Fprint(w, `{"not":"an array"}`)
			default:
				fmt.Fprint(w, `[]`)
			}
			return
		}
		if mode.Load() != 4 {
			w.WriteHeader(503)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer server.Close()
	l.config.EventsURL, l.config.PendingURL = server.URL+"/events", server.URL+"/question"
	l.retry, l.refresh = 5*time.Millisecond, 20*time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); l.Run(ctx, healthy.Store) }()
	defer func() { cancel(); <-done }()
	waitFor(t, func() bool { return gets.Load() >= 3 })
	rows, err := db.PendingAttention(ctx)
	if err != nil || len(rows) != 1 || rows[0].Version != 1 {
		t.Fatal("fallback duplicate or missing item", rows, err)
	}
	id := rows[0].ID
	for _, phase := range []int32{1, 2} {
		mode.Store(phase)
		before := gets.Load()
		waitFor(t, func() bool { return gets.Load() >= before+2 })
		rows, err = db.PendingAttention(ctx)
		if err != nil || len(rows) != 1 || rows[0].ID != id || rows[0].Version != 1 || healthy.Load() {
			t.Fatal("failed GET lost pending or changed source health", rows, err)
		}
	}
	mode.Store(3)
	waitFor(t, func() bool { rows, err := db.PendingAttention(ctx); return err == nil && len(rows) == 0 })
	item, err := db.Attention(ctx, id)
	if err != nil || item.State != "withdrawn" || item.Version != 2 || healthy.Load() {
		t.Fatal("snapshot disappearance falsely resolved or made SSE healthy", item, err)
	}
	mode.Store(4)
	waitFor(t, healthy.Load)
	if mutations.Load() != 0 {
		t.Fatal("listener wrote decisions")
	}
}

func TestCancelStopsInflightFallbackGETAndReconnect(t *testing.T) {
	l, _, _ := fixture(t)
	started, ended := make(chan struct{}), make(chan struct{})
	var streams atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/question" {
			streams.Add(1)
			w.WriteHeader(503)
			return
		}
		close(started)
		<-r.Context().Done()
		close(ended)
	}))
	defer server.Close()
	l.config.EventsURL, l.config.PendingURL = server.URL+"/events", server.URL+"/question"
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); l.Run(ctx, nil) }()
	defer cancel()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		cancel()
		<-done
		t.Fatal("fallback GET never started")
	}
	cancel()
	for _, ch := range []chan struct{}{ended, done} {
		select {
		case <-ch:
		case <-time.After(time.Second):
			t.Fatal("cancel did not stop fallback GET")
		}
	}
	if streams.Load() != 1 {
		t.Fatal("reconnected after cancellation", streams.Load())
	}
}
