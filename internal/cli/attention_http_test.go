package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/attentionhttp"
	"github.com/liuhui-code/agent-session-desk/internal/backend"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/ui"
)

func TestWorkbenchHTTPAttentionOptInLoadAndShutdown(t *testing.T) {
	ctx := context.Background()
	state := t.TempDir()
	opts := backend.Options{Binary: "/not-executed/tmux", RuntimeDir: t.TempDir(), Namespace: "asd-http-fixture"}
	metadata, _, e := metadataPath(opts, state)
	if e != nil {
		t.Fatal(e)
	}
	start, e := prepareHTTPAttention(ctx, opts, state, metadata)
	if e != nil || start != nil {
		t.Fatal("missing config enabled listener", e)
	}
	path := filepath.Join(state, "attention-http.json")
	if e = os.WriteFile(path, []byte(`{"schema_version":1,"unexpected":true}`), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = prepareHTTPAttention(ctx, opts, state, metadata); e == nil {
		t.Fatal("invalid configuration accepted")
	}
	db, e := openMetadata(ctx, opts, state)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	source := session.Session{ID: strings.Repeat("7", 32), RunID: strings.Repeat("8", 32), BackendID: "original", Command: "fixture"}
	if e = db.Save(ctx, source); e != nil {
		t.Fatal(e)
	}
	credentialPath := filepath.Join(state, "credential.json")
	credential, e := ensureAgentCredential(credentialPath, source.ID, source.RunID)
	if e != nil {
		t.Fatal(e)
	}
	if e = db.BindAgent(ctx, credential, source); e != nil {
		t.Fatal(e)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Error("unexpected HTTP mutation")
			w.WriteHeader(405)
			return
		}
		if r.URL.Path == "/question" {
			fmt.Fprint(w, `[{"id":"q1","sessionID":"native"}]`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer server.Close()
	cfg := attentionhttp.Config{Version: 1, Instance: "cli-fixture", EventsURL: server.URL + "/events", PendingURL: server.URL + "/question", CompleteSnapshot: true, Fields: attentionhttp.Fields{EventType: "/type", EventData: "/properties", RequestID: "/id", EndRequestID: "/requestID", SessionID: "/sessionID"}, Bindings: []attentionhttp.BindingConfig{{AgentSession: "native", CredentialFile: "credential.json"}}}
	data, _ := json.Marshal(cfg)
	if e = os.WriteFile(path, data, 0600); e != nil {
		t.Fatal(e)
	}
	start, e = prepareHTTPAttention(ctx, opts, state, metadata)
	if e != nil || start == nil {
		t.Fatal(e)
	}
	healthy := make(chan struct{}, 1)
	stop := start(func(msg tea.Msg) {
		if h, ok := msg.(ui.AttentionHTTPHealth); ok && h.Healthy {
			select {
			case healthy <- struct{}{}:
			default:
			}
		}
	})
	defer stop()
	select {
	case <-healthy:
	case <-time.After(3 * time.Second):
		t.Fatal("configured listener not started")
	}
	rows, e := db.PendingAttention(ctx)
	if e != nil || len(rows) != 1 || rows[0].Source.RunID != source.RunID {
		t.Fatal(rows, e)
	}
}
