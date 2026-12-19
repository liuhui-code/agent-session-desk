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

func TestFailedSSEDoesNotPollPendingOrClaimHealth(t *testing.T) {
	for _, status := range []int{401, 404, 503, 200} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			t.Parallel()
			l, db, _ := fixture(t)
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
			l.retry = 5 * time.Millisecond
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
			waitFor(t, func() bool { return streams.Load() >= 4 })
			rows, err := db.PendingAttention(ctx)
			if err != nil || len(rows) != 0 || gets.Load() != 0 || healthy.Load() || mutations.Load() != 0 {
				t.Fatal("failed SSE read pending, changed state or claimed health", len(rows), gets.Load(), healthy.Load(), mutations.Load(), err)
			}
		})
	}
}

func TestIdleSSEDoesNotPollPendingOrReconnect(t *testing.T) {
	l, _, _ := fixture(t)
	requests := make(chan string, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case requests <- r.URL.Path:
		case <-r.Context().Done():
			return
		}
		if r.URL.Path == "/question" {
			fmt.Fprint(w, "[]")
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer server.Close()
	l.config.EventsURL, l.config.PendingURL = server.URL+"/events", server.URL+"/question"
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); l.Run(ctx, nil) }()
	defer func() { cancel(); <-done }()
	for _, want := range []string{"/events", "/question"} {
		select {
		case request := <-requests:
			if request != want {
				t.Fatalf("initial request = %q, want %q", request, want)
			}
		case <-time.After(time.Second):
			t.Fatalf("initial request %q never arrived", want)
		}
	}
	select {
	case request := <-requests:
		t.Fatalf("idle stream caused an extra %q request", request)
	case <-time.After(100 * time.Millisecond):
	}
}

func TestCancelStopsInflightSnapshotAndSSE(t *testing.T) {
	l, _, _ := fixture(t)
	started, ended := make(chan struct{}), make(chan struct{})
	var streams atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/question" {
			streams.Add(1)
			w.Header().Set("Content-Type", "text/event-stream")
			w.(http.Flusher).Flush()
			<-r.Context().Done()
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
		t.Fatal("snapshot GET never started")
	}
	cancel()
	for _, ch := range []chan struct{}{ended, done} {
		select {
		case <-ch:
		case <-time.After(time.Second):
			t.Fatal("cancel did not stop snapshot GET")
		}
	}
	if streams.Load() != 1 {
		t.Fatal("reconnected after cancellation", streams.Load())
	}
}
