//go:build windows

package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/backend"
	"github.com/liuhui-code/agent-session-desk/internal/manager"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type quoteNativeProbe chan quoteNativeState
type quoteNativeState struct {
	synchronized, quoteAvailable bool
	connecting, listBusy         bool
	tabs                         int
	listFailure                  string
	rows                         []string
	ready, selected, menu, busy  bool
	pending                      int
	g                            workspaceGeometry
	actionX, actionY             int
	status, failure              string
}
type quoteNativeModel struct{ *Model }

func (m *quoteNativeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if reply, ok := msg.(quoteNativeProbe); ok {
		w := m.workspace
		s := quoteNativeState{connecting: w.busy, listBusy: m.listBusy, tabs: len(w.tabs), ready: w.conn != nil && !w.busy, selected: w.screen.Selection != nil, pending: w.pending, g: m.workspaceGeometry(), status: m.status}
		s.synchronized = terminal.FrameSynchronized(w.conn, w.screen)
		if c, ok := w.conn.(terminal.SelectionQuoteConnection); ok {
			s.quoteAvailable = c.SelectionQuoteAvailable()
		}
		if m.listErr != nil {
			s.listFailure = m.listErr.Error()
		}
		if w.err != nil {
			s.failure = w.err.Error()
		}
		for row := range w.screen.RowCount() {
			var b strings.Builder
			r := w.screen.RowAt(row)
			for j := range r.RunCount() {
				b.WriteString(r.RunAt(j).Text)
			}
			s.rows = append(s.rows, b.String())
		}
		if q := w.quote; q != nil && q.visible {
			g := quoteMenuGeometry(m.tokens, m.styles, m.width, m.height, q.x, q.y, q.notice)
			s.menu, s.busy, s.actionX, s.actionY = true, m.selectionQuoteMenuBusy(), g.actionX, g.actionY
		}
		reply <- s
		return m, nil
	}
	_, cmd := m.Model.Update(msg)
	return m, cmd
}
func TestWindowsRealCodexSelectionQuotePreservesDraftUntilExplicitEnter(t *testing.T) {
	started := time.Now()
	bundle, codex := os.Getenv("ASD_PROGRAM_TEST_BUNDLE"), os.Getenv("ASD_PROGRAM_TEST_CODEX")
	if bundle == "" || codex == "" {
		t.Skip("explicit isolated runtime and real Codex required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	var requests atomic.Int32
	var quotedRequests atomic.Int32
	var mu sync.Mutex
	var secondPrompt string
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"data":[]}`)
			return
		}
		var body map[string]any
		if e := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); e != nil {
			t.Error(e)
		}
		r.Body.Close()
		n := int32(0)
		if generate, ok := body["generate"].(bool); !ok || generate {
			n = requests.Add(1)
		}
		{
			var text strings.Builder
			if input, ok := body["input"].([]any); ok {
				for _, item := range input {
					m, _ := item.(map[string]any)
					if m["role"] != "user" {
						continue
					}
					text.Reset()
					if content, ok := m["content"].([]any); ok {
						for _, part := range content {
							p, _ := part.(map[string]any)
							if s, ok := p["text"].(string); ok {
								text.WriteString(s)
							}
						}
					} else if s, ok := m["content"].(string); ok {
						text.WriteString(s)
					}
				}
			}
			if n > 0 && strings.Contains(text.String(), "> QUOTE_PUBLIC_314159") {
				quotedRequests.Add(1)
				mu.Lock()
				secondPrompt = text.String()
				mu.Unlock()
			}
		}
		w.Header().Set("Content-Type", "text/event-stream")
		emit := func(kind string, fields map[string]any) {
			fields["type"] = kind
			b, _ := json.Marshal(fields)
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, b)
		}
		rid := fmt.Sprintf("quote-public-%d", n)
		emit("response.created", map[string]any{"response": map[string]any{"id": rid}})
		if n > 0 {
			text := "QUOTE_PUBLIC_314159"
			if quotedRequests.Load() > 0 {
				text = "QUOTE_DONE"
			}
			emit("response.output_item.done", map[string]any{"item": map[string]any{"type": "message", "id": "quote-public-output", "role": "assistant", "status": "completed", "content": []any{map[string]any{"type": "output_text", "text": text}}}})
		}
		emit("response.completed", map[string]any{"response": map[string]any{"id": rid, "usage": map[string]any{"input_tokens": 0, "output_tokens": 0, "total_tokens": 0}}})
	}))
	defer provider.Close()
	root := t.TempDir()
	home, project := filepath.Join(root, "codex-home"), filepath.Join(root, "project")
	for _, p := range []string{home, project} {
		if e := os.Mkdir(p, 0700); e != nil {
			t.Fatal(e)
		}
	}
	quote := func(s string) string { b, _ := json.Marshal(s); return string(b) }
	config := fmt.Sprintf("cli_auth_credentials_store=\"file\"\ncheck_for_update_on_startup=false\nmodel=\"gpt-5.1-codex\"\nmodel_provider=\"asd-quote-test\"\napproval_policy=\"on-request\"\nsandbox_mode=\"read-only\"\n[history]\npersistence=\"none\"\n[model_providers.asd-quote-test]\nname=\"Public local fixture\"\nbase_url=%s\nwire_api=\"responses\"\nrequires_openai_auth=false\n[projects.%s]\ntrust_level=\"trusted\"\n", quote(provider.URL+"/v1"), quote(project))
	if e := os.WriteFile(filepath.Join(home, "config.toml"), []byte(config), 0600); e != nil {
		t.Fatal(e)
	}
	id, _ := session.NewID()
	opts := backend.Options{TerminalBundle: bundle, RuntimeDir: filepath.Join(root, "runtime"), Namespace: "asd-quote-" + id[:12]}
	b, e := backend.New(opts)
	if e != nil {
		t.Fatal(e)
	}
	k, l, e := backend.Location(opts)
	if e != nil {
		t.Fatal(e)
	}
	db, e := store.Open(ctx, filepath.Join(root, "metadata.sqlite3"), strings.ToLower(k+":"+l))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	mgr := manager.New(b, db)
	original, e := mgr.Start(ctx, session.Launch{Name: "quote-public-codex", Executable: codex, Args: []string{"--no-daemon", "--no-alt-screen"}, Dir: project, Env: []string{"CODEX_HOME=" + home, "XDG_CONFIG_HOME=" + home, "XDG_STATE_HOME=" + home, "TERM=xterm-256color"}})
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		c, x := context.WithTimeout(context.Background(), 15*time.Second)
		defer x()
		if e := mgr.Stop(c, original); e != nil {
			t.Error("owned Codex cleanup", e)
		}
	}()
	t.Logf("setup_elapsed_ms=%d", time.Since(started).Milliseconds())
	m := NewWithOptions(ctx, mgr, Options{SidebarMode: "flat"})
	defer m.Close()
	out := &clipboardOutput{wake: make(chan struct{}, 1)}
	p := tea.NewProgram(&quoteNativeModel{m}, tea.WithInput(nil), tea.WithOutput(m.ObserveHostOutput(out)), tea.WithWindowSize(120, 32), tea.WithEnvironment([]string{"TERM=xterm-256color"}), tea.WithoutSignalHandler())
	ended := make(chan error, 1)
	go func() { _, e := p.Run(); ended <- e }()
	normal := false
	defer func() {
		if !normal {
			p.Kill()
			<-ended
		}
	}()
	state := func() quoteNativeState {
		t.Helper()
		ch := make(quoteNativeProbe, 1)
		p.Send(ch)
		select {
		case s := <-ch:
			return s
		case <-time.After(time.Second):
			t.Fatal("quote UI probe timed out")
			return quoteNativeState{}
		}
	}
	until := func(name string, check func(quoteNativeState) bool) quoteNativeState {
		t.Helper()
		end := time.Now().Add(45 * time.Second)
		var s quoteNativeState
		for time.Now().Before(end) {
			s = state()
			if check(s) {
				t.Logf("phase=%s total-generations=%d quoted-submissions=%d", name, requests.Load(), quotedRequests.Load())
				return s
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatalf("%s: state=%+v requests=%d", name, s, requests.Load())
		return s
	}
	until("Codex ready", func(s quoteNativeState) bool {
		return s.ready && s.pending == 0 && strings.Contains(strings.Join(s.rows, "\n"), "gpt-5.1-codex")
	})
	p.Send(tea.PasteMsg{Content: "Produce the public marker."})
	until("initial prompt visible", func(s quoteNativeState) bool {
		return s.pending == 0 && strings.Contains(strings.Join(s.rows, "\n"), "Produce the public marker.")
	})
	// Match the existing Codex fixture: native input-written is not agent acceptance.
	time.Sleep(250 * time.Millisecond)
	p.Send(tea.KeyPressMsg{Code: tea.KeyEnter})
	marker := "QUOTE_PUBLIC_314159"
	until("public response", func(s quoteNativeState) bool {
		return requests.Load() >= 1 && s.pending == 0 && strings.Contains(strings.Join(s.rows, "\n"), marker)
	})
	p.Send(tea.PasteMsg{Content: "existing draft "})
	s := until("existing draft", func(s quoteNativeState) bool {
		return s.pending == 0 && strings.Contains(strings.Join(s.rows, "\n"), "existing draft")
	})
	row, col := -1, -1
	for y, line := range s.rows {
		if x := strings.Index(line, marker); x >= 0 {
			row, col = y, ansi.StringWidth(line[:x])
			break
		}
	}
	if row < 0 {
		t.Fatal("public response not visible")
	}
	p.Send(tea.MouseClickMsg{Button: tea.MouseLeft, X: s.g.x + col, Y: s.g.y + row})
	p.Send(tea.MouseMotionMsg{Button: tea.MouseLeft, X: s.g.x + col + len(marker), Y: s.g.y + row})
	p.Send(tea.MouseReleaseMsg{Button: tea.MouseLeft, X: s.g.x + col + len(marker), Y: s.g.y + row})
	s = until("native selection retained", func(s quoteNativeState) bool { return s.ready && s.selected && s.pending == 0 })
	p.Send(tea.MouseClickMsg{Button: tea.MouseRight, X: s.g.x + col, Y: s.g.y + row})
	s = until("Add to chat menu", func(s quoteNativeState) bool { return s.menu && !s.busy })
	p.Send(tea.MouseClickMsg{Button: tea.MouseLeft, X: s.actionX, Y: s.actionY})
	until("native quote paste", func(s quoteNativeState) bool {
		return s.ready && s.pending == 0 && !s.menu && s.status == "Selection paste queued; no Enter added"
	})
	time.Sleep(time.Second)
	if quotedRequests.Load() != 0 {
		t.Fatal("quote submitted before explicit Enter", quotedRequests.Load())
	}
	out.Lock()
	hostCopies := strings.Count(out.buffer.String(), "]52;")
	out.Unlock()
	if hostCopies != 0 {
		t.Fatal("Add to chat wrote host clipboard", hostCopies)
	}
	p.Send(tea.KeyPressMsg{Code: tea.KeyEnter})
	until("explicit submission", func(s quoteNativeState) bool {
		return quotedRequests.Load() == 1 && strings.Contains(strings.Join(s.rows, "\n"), "QUOTE_DONE")
	})
	mu.Lock()
	prompt := secondPrompt
	mu.Unlock()
	if !strings.Contains(prompt, "existing draft") || strings.Count(prompt, "> "+marker) != 1 {
		t.Fatal("draft lost, quote changed or duplicated", prompt)
	}
	items, e := mgr.List(ctx)
	if e != nil {
		t.Fatal(e)
	}
	retained := false
	for _, v := range items {
		if sameRun(v, original) && v.TerminalState == session.TerminalAvailable {
			retained = true
		}
	}
	if !retained {
		t.Fatal("original Codex Run changed")
	}
	p.Send(tea.KeyPressMsg{Code: tea.KeyF6})
	p.Send(tea.KeyPressMsg{Code: 'q', Text: "q"})
	select {
	case e := <-ended:
		normal = true
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("normal manager quit timed out")
	}
	t.Logf("real Codex local provider: total-generations=%d quoted-user-submissions=%d; existing draft and one quote retained; no automatic Enter; host OSC52=0; original Session/Run retained; owned cleanup follows", requests.Load(), quotedRequests.Load())
}
