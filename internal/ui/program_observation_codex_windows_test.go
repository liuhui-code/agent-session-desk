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
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/backend"
	"github.com/liuhui-code/agent-session-desk/internal/manager"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
)

// Uses the actual pinned CLI and its own OSC emission, never a fake agent.
// The local provider returns only public fixture text and records counts.
func TestWindowsRealCodexProgramStateChain(t *testing.T) {
	binary, bundle, codex := os.Getenv("ASD_PROGRAM_TEST_BINARY"), os.Getenv("ASD_PROGRAM_TEST_BUNDLE"), os.Getenv("ASD_PROGRAM_TEST_CODEX")
	if codex == "" || binary == "" && bundle == "" {
		t.Skip("explicit isolated runtime and real Codex required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()
	var requests atomic.Int32
	var answered atomic.Int32
	var warmups atomic.Int32
	release := make(chan struct{}, 1)
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"data":[]}`)
			return
		}
		var body struct {
			Generate *bool `json:"generate"`
			Input    []struct {
				Type   string `json:"type"`
				CallID string `json:"call_id"`
			} `json:"input"`
		}
		if e := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); e != nil {
			t.Errorf("public fixture request decode: %v", e)
		}
		r.Body.Close()
		if body.Generate != nil && !*body.Generate {
			warmups.Add(1)
		}
		for _, item := range body.Input {
			if item.Type == "function_call_output" && item.CallID == "public-choice" {
				answered.Add(1)
			}
		}
		// A generate=false warmup is not the controlled generation. It must
		// neither consume its hold/release gate nor emit its question or answer.
		n := int32(0)
		if body.Generate == nil || *body.Generate {
			n = requests.Add(1)
		}
		if n == 1 {
			select {
			case <-release:
			case <-r.Context().Done():
				return
			case <-ctx.Done():
				return
			}
		}
		w.Header().Set("Content-Type", "text/event-stream")
		emit := func(kind string, fields map[string]any) {
			fields["type"] = kind
			b, _ := json.Marshal(fields)
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, b)
		}
		rid := fmt.Sprintf("public-fixture-%d", n)
		emit("response.created", map[string]any{"response": map[string]any{"id": rid}})
		if n == 1 {
			args, _ := json.Marshal(map[string]any{"questions": []any{map[string]any{"id": "fixture-choice", "header": "Fixture", "question": "Choose the public test option.", "options": []any{map[string]any{"label": "First", "description": "Public first choice."}, map[string]any{"label": "Second", "description": "Public second choice."}}}}})
			emit("response.output_item.done", map[string]any{"item": map[string]any{"type": "function_call", "call_id": "public-choice", "name": "request_user_input", "arguments": string(args)}})
		} else if n > 1 {
			emit("response.output_item.done", map[string]any{"item": map[string]any{"type": "message", "id": "public-done", "role": "assistant", "status": "completed", "content": []any{map[string]any{"type": "output_text", "text": "CONTROLLED_DONE"}}}})
		}
		emit("response.completed", map[string]any{"response": map[string]any{"id": rid, "usage": map[string]any{"input_tokens": 0, "output_tokens": 0, "total_tokens": 0}}})
	}))
	defer provider.Close()
	root := t.TempDir()
	home := filepath.Join(root, "codex-home")
	project := filepath.Join(root, "project")
	for _, p := range []string{home, project} {
		if e := os.Mkdir(p, 0700); e != nil {
			t.Fatal(e)
		}
	}
	quote := func(s string) string { v, _ := json.Marshal(s); return string(v) }
	config := fmt.Sprintf("cli_auth_credentials_store=\"file\"\ncheck_for_update_on_startup=false\nmodel=\"gpt-5.1-codex\"\nmodel_provider=\"asd-test\"\napproval_policy=\"on-request\"\nsandbox_mode=\"read-only\"\n[history]\npersistence=\"none\"\n[model_providers.asd-test]\nname=\"Public local fixture\"\nbase_url=%s\nwire_api=\"responses\"\nrequires_openai_auth=false\n[projects.%s]\ntrust_level=\"trusted\"\n", quote(provider.URL+"/v1"), quote(project))
	if e := os.WriteFile(filepath.Join(home, "config.toml"), []byte(config), 0600); e != nil {
		t.Fatal(e)
	}
	id, _ := session.NewID()
	opts := backend.Options{Binary: binary, TerminalBundle: bundle, RuntimeDir: filepath.Join(root, "runtime"), Namespace: "asd-codex-" + id[:12]}
	b, e := backend.New(opts)
	if e != nil {
		t.Fatal(e)
	}
	kind, location, e := backend.Location(opts)
	if e != nil {
		t.Fatal(e)
	}
	db, e := store.Open(ctx, filepath.Join(root, "metadata.sqlite3"), strings.ToLower(kind+":"+location))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	mgr := manager.New(b, db)
	source, e := mgr.Start(ctx, session.Launch{Name: "real-codex-public-fixture", Executable: codex, Args: []string{"--no-daemon", "--no-alt-screen"}, Dir: project, Env: []string{"CODEX_HOME=" + home, "XDG_CONFIG_HOME=" + home, "XDG_STATE_HOME=" + home, "TERM=xterm-256color"}})
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		c, x := context.WithTimeout(context.Background(), 10*time.Second)
		defer x()
		if e := mgr.Stop(c, source); e != nil {
			t.Error("owned Codex cleanup", e)
		}
	}()
	model := NewWithOptions(ctx, mgr, Options{SidebarMode: "flat"})
	defer model.Close()
	p := tea.NewProgram(&programProbeModel{model}, tea.WithInput(nil), tea.WithOutput(io.Discard), tea.WithWindowSize(120, 32), tea.WithEnvironment([]string{"TERM=xterm-256color"}), tea.WithoutSignalHandler())
	ended := make(chan error, 1)
	go func() { _, e := p.Run(); ended <- e }()
	normal := false
	defer func() {
		if !normal {
			p.Kill()
			<-ended
		}
	}()
	state := func() programProbeState {
		t.Helper()
		q := make(programProbeRequest, 1)
		p.Send(q)
		select {
		case s := <-q:
			return s
		case <-time.After(time.Second):
			t.Fatal("UI probe timed out")
			return programProbeState{}
		}
	}
	until := func(name string, check func(programProbeState) bool) programProbeState {
		t.Helper()
		deadline := time.Now().Add(15 * time.Second)
		var s programProbeState
		for time.Now().Before(deadline) {
			s = state()
			if check(s) {
				return s
			}
			time.Sleep(30 * time.Millisecond)
		}
		t.Fatalf("%s: native=%+v label=%q items=%d generation-requests=%d warmups=%d terminal=%q failure=%s", name, s.native, s.label, len(s.items), requests.Load(), warmups.Load(), s.text, s.failure)
		return s
	}
	typeLine := func(text string) {
		p.Send(tea.PasteMsg{Content: text})
		time.Sleep(250 * time.Millisecond)
		p.Send(tea.KeyPressMsg{Code: tea.KeyEnter})
	}
	until("actual Codex ready", func(s programProbeState) bool { return s.connected && strings.Contains(s.text, "gpt-5.1-codex") })
	typeLine("/plan")
	until("plan mode", func(s programProbeState) bool { return strings.Contains(strings.ToLower(s.text), "plan") })
	typeLine("Show the controlled public question fixture.")
	until("actual Codex reports working while provider is held", func(s programProbeState) bool {
		return requests.Load() == 1 && s.native.Source == 3 && s.native.State == 2 && s.label == "working"
	})
	release <- struct{}{}
	waiting := until("actual Codex reports blocked question", func(s programProbeState) bool {
		return s.native.Source == 3 && s.native.State == 3 && s.native.Kind == 2 && len(s.items) == 1 && s.items[0].TerminalReported
	})
	time.Sleep(500 * time.Millisecond)
	if answered.Load() != 0 {
		t.Fatal("controlled answer receipt appeared before explicit Enter")
	}
	if next := state(); len(next.items) != 1 || next.items[0].ID != waiting.items[0].ID {
		t.Fatal("stable waiting identity lost")
	}
	// Explicit answer to this test-owned public question only.
	p.Send(tea.KeyPressMsg{Code: tea.KeyEnter})
	until("real CLI completes after explicit answer", func(s programProbeState) bool {
		return answered.Load() > 0 && s.native.Source == 3 && (s.native.State == 4 || s.native.State == 1) && len(s.items) == 0
	})
	typeLine("/quit")
	until("real CLI exited", func(s programProbeState) bool {
		return !s.focused || strings.Contains(s.text, "Token usage") || strings.Contains(s.text, "To continue")
	})
	p.Send(tea.KeyPressMsg{Code: tea.KeyF6})
	time.Sleep(150 * time.Millisecond)
	p.Send(tea.KeyPressMsg{Code: 'q', Text: "q"})
	select {
	case e := <-ended:
		normal = true
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("UI did not quit normally")
	}
	t.Log("actual pinned Codex OSC7501 working -> blocked question -> explicit answer -> done/idle reached native parser, v2 and Tea UI; local provider only; no hooks, user configuration or clipboard APIs")
	t.Logf("public provider generation-requests=%d generate-false=%d controlled-answer-receipts=%d", requests.Load(), warmups.Load(), answered.Load())
}
