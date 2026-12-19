package pet

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/attentionhttp"
	"github.com/liuhui-code/agent-session-desk/internal/manager"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
	"github.com/liuhui-code/agent-session-desk/internal/ui"
)

type httpAttentionTerminal struct{ formStreamService }

func (s *httpAttentionTerminal) Start(context.Context, session.Launch) (session.Session, error) {
	return session.Session{}, fmt.Errorf("unexpected start")
}
func (s *httpAttentionTerminal) Stop(context.Context, session.Session) error {
	return fmt.Errorf("unexpected stop")
}
func (s *httpAttentionTerminal) List(context.Context) ([]session.Session, error) {
	return nil, fmt.Errorf("synthetic terminal discovery unavailable")
}

func TestHTTPQuestionReachesUIAndPetWhileTerminalEnumerationFails(t *testing.T) {
	testHTTPQuestionToUIAndPet(t, false)
}

func TestHTTPQuestionReminderSurvivesSSEAndEnumerationFailure(t *testing.T) {
	testHTTPQuestionToUIAndPet(t, true)
}

func testHTTPQuestionToUIAndPet(t *testing.T, disconnect bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	db, e := store.Open(ctx, filepath.Join(t.TempDir(), "metadata.sqlite3"), "http-pet")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	source := session.Session{ID: strings.Repeat("1", 32), RunID: strings.Repeat("2", 32), BackendID: "original", Title: "Fixture", Command: "agent"}
	c, e := session.NewAgentCredential(source.ID, source.RunID)
	if e != nil {
		t.Fatal(e)
	}
	if e = db.Save(ctx, source); e != nil {
		t.Fatal(e)
	}
	if e = db.BindAgent(ctx, c, source); e != nil {
		t.Fatal(e)
	}
	var pending atomic.Bool
	pending.Store(true)
	var streamUnavailable atomic.Bool
	var failedSubscriptions, pendingReads atomic.Int32
	events := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Error("listener submitted an answer")
			w.WriteHeader(405)
			return
		}
		if r.URL.Path == "/question" {
			pendingReads.Add(1)
			if pending.Load() {
				fmt.Fprint(w, `[{"id":"q1","sessionID":"native"}]`)
			} else {
				fmt.Fprint(w, `[]`)
			}
			return
		}
		if streamUnavailable.Load() {
			failedSubscriptions.Add(1)
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.(http.Flusher).Flush()
		for {
			select {
			case <-r.Context().Done():
				return
			case text := <-events:
				if text == "disconnect" {
					return
				}
				fmt.Fprintf(w, "data: %s\n\n", text)
				w.(http.Flusher).Flush()
			}
		}
	}))
	defer server.Close()
	cfg := attentionhttp.Config{Version: 1, Instance: "http-pet-fixture", EventsURL: server.URL + "/events", PendingURL: server.URL + "/question", CompleteSnapshot: true, Fields: attentionhttp.Fields{EventType: "/type", EventData: "/properties", SessionID: "/sessionID", RequestID: "/id", EndRequestID: "/requestID"}}
	listener, e := attentionhttp.New(cfg, []attentionhttp.Binding{{AgentSession: "native", Credential: c}}, db, nil)
	if e != nil {
		t.Fatal(e)
	}
	svc := &httpAttentionTerminal{}
	companion := NewCompanion(nil)
	m := ui.NewWithOptions(ctx, manager.New(svc, db), ui.Options{AttentionObserver: companion.Publish})
	defer m.Close()
	messages := make(chan tea.Msg, 64)
	send := func(v tea.Msg) {
		select {
		case messages <- v:
		case <-ctx.Done():
		}
	}
	run := func(cmd tea.Cmd) {
		if cmd != nil {
			go func() { send(cmd()) }()
		}
	}
	workerCtx, stop := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		listener.Run(workerCtx, func(healthy bool) { send(ui.AttentionHTTPHealth{Healthy: healthy}) })
	}()
	defer func() { stop(); <-done }()
	run(m.Init())
	waiting, reconnected := false, false
	var itemID string
	for {
		select {
		case msg := <-messages:
			if batch, ok := msg.(tea.BatchMsg); ok {
				for _, cmd := range batch {
					run(cmd)
				}
				continue
			}
			_, cmd := m.Update(msg)
			run(cmd)
			view := companion.snapshot()
			projection := projectObservation(view, time.Now())
			if !waiting && projection.Count == 1 {
				if projection.Kind != Question || view.Items[0].Inferred || view.Items[0].Source.RunID != source.RunID {
					t.Fatal("wrong HTTP reminder projection", view)
				}
				itemID = view.Items[0].ID
				waiting = true
				pending.Store(false)
				if disconnect {
					streamUnavailable.Store(true)
					events <- "disconnect"
					continue
				}
				events <- `{"type":"question.replied","properties":{"requestID":"q1","sessionID":"native"}}`
			}
			if waiting && disconnect && !reconnected && failedSubscriptions.Load() >= 2 {
				if projection.Count != 1 || projection.Label() != "WAIT?" || pendingReads.Load() != 1 {
					t.Fatal("failed subscriptions changed the retained reminder or fetched the pending list", view, pendingReads.Load())
				}
				reconnected = true
				streamUnavailable.Store(false)
			}
			if waiting && projection.Count == 0 {
				if disconnect {
					item, err := db.Attention(ctx, itemID)
					if !reconnected || err != nil || item.State != "withdrawn" {
						t.Fatal("absence on real reconnect was mistaken for a reply or polled early", item.State, err)
					}
				}
				if svc.writes.Load() != 0 {
					t.Fatal("reminder wrote terminal input")
				}
				return
			}
		case <-ctx.Done():
			t.Fatal("HTTP-to-UI-to-pet pipeline did not update", waiting)
		}
	}
}
