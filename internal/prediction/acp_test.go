package prediction

import (
	"bufio"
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
)

const (
	acpInitialized = `{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":1}}`
	acpOpened      = `{"jsonrpc":"2.0","id":2,"result":{"sessionId":"prediction-only","modes":{"currentModeId":"read-only"}}}`
	acpChunk       = `{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"prediction-only","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"补充取消测试。"}}}}`
	acpDone        = `{"jsonrpc":"2.0","id":3,"result":{"stopReason":"end_turn"}}`
)

func TestMain(m *testing.M) {
	if mode := os.Getenv("ASD_TEST_PREDICTION_CHILD"); mode != "" {
		if strings.HasPrefix(mode, "managed-") {
			os.Exit(runManagedACPChild(mode))
		}
		if strings.HasPrefix(mode, "history-") {
			os.Exit(runCodexHistoryTestChild(mode))
		}
		if strings.HasPrefix(mode, "claude-") {
			os.Exit(runClaudeACPTestChild(mode))
		}
		os.Exit(runACPTestChild(mode))
	}
	os.Exit(m.Run())
}

func runACPTestChild(mode string) int {
	if want := os.Getenv("ASD_TEST_PREDICTION_WANT_HOME"); want != "" {
		if os.Getenv("CODEX_HOME") != want {
			return 7
		}
		for _, entry := range os.Environ() {
			key, _, _ := strings.Cut(strings.ToUpper(entry), "=")
			if key == "CODEX_SQLITE_HOME" || key == "CODEX_THREAD_ID" || strings.HasPrefix(key, "ASD_PREDICTION_") {
				return 8
			}
		}
	}
	reader := bufio.NewScanner(os.Stdin)
	for i, method := range []string{"initialize", "session/new", "session/prompt"} {
		var msg acpMessage
		wantID := fmt.Sprint(i + 1)
		if !reader.Scan() || json.Unmarshal(reader.Bytes(), &msg) != nil || msg.Method != method || string(msg.ID) != wantID {
			return 1
		}
		switch method {
		case "initialize":
			if mode == "exit" {
				return 2
			}
			fmt.Println(acpInitialized)
		case "session/new":
			if mode == "write" {
				fmt.Println(strings.Replace(acpOpened, "read-only", "agent", 1))
				continue
			}
			fmt.Println(acpOpened)
		case "session/prompt":
			if !strings.Contains(string(msg.Params), "prediction-only") {
				return 3
			}
			switch mode {
			case "blocked":
				fmt.Println(`{"jsonrpc":"2.0","id":4,"method":"session/request_permission","params":{}}`)
			case "native":
				fmt.Println(acpDone)
				fmt.Println(`{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"prediction-only","update":{"sessionUpdate":"prompt_suggestions_update","suggestions":[{"prompt":[{"type":"text","text":"补充取消测试。"}]}]}}}`)
			case "wait":
				// Wait on stdin for cancellation, without emitting a prompt reply.
			default:
				fmt.Println(strings.Replace(acpChunk, "prediction-only", "foreign", 1))
				fmt.Println(acpChunk)
				fmt.Println(acpDone)
			}
		}
	}
	if reader.Scan() {
		return 4
	}
	return 0
}

func TestACPChildLifecycle(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"single", "native", "exit", "write", "blocked", "wait"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("ASD_TEST_PREDICTION_CHILD", mode)
			ctx := context.Background()
			if mode == "wait" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, 100*time.Millisecond)
				defer cancel()
			}
			start := time.Now()
			text, err := (ACP{Executable: exe, Native: mode == "native"}).Predict(ctx, FixedSample())
			t.Logf("one invocation: %v", time.Since(start))
			if mode == "single" || mode == "native" {
				if err != nil || text != "补充取消测试。" {
					t.Fatalf("got %q, %v", text, err)
				}
			} else if err == nil || text != "" {
				t.Fatalf("unexpected result %q, %v", text, err)
			}
		})
	}
}

func TestACPChildDoesNotReceiveHistoryBinding(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	t.Setenv("ASD_TEST_PREDICTION_CHILD", "single")
	t.Setenv("ASD_TEST_PREDICTION_WANT_HOME", home)
	t.Setenv("ASD_Prediction_Codex_Binding", "synthetic original binding")
	t.Setenv("CODEX_HOME", t.TempDir())
	t.Setenv("CODEX_SQLITE_HOME", t.TempDir())
	t.Setenv("CODEX_THREAD_ID", "synthetic original thread")
	text, err := (ACP{Executable: exe, CodexHome: home}).Predict(context.Background(), FixedSample())
	if err != nil || text != "补充取消测试。" {
		t.Fatalf("isolated child returned %q, %v", text, err)
	}
}

func TestACPExternalSample(t *testing.T) {
	exe := os.Getenv("ASD_TEST_PREDICTION_ACP")
	if exe == "" {
		t.Skip("set ASD_TEST_PREDICTION_ACP to an absolute path to codex-acp")
	}
	var calls, samples atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPost {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"data":[]}`)
			return
		}
		body, err := io.ReadAll(io.LimitReader(req.Body, 1<<20))
		if err != nil {
			t.Error(err)
			return
		}
		var payload struct{ Generate *bool }
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Error(err)
			return
		}
		generate := payload.Generate == nil || *payload.Generate
		if generate {
			calls.Add(1)
			if strings.Contains(string(body), "给本地搜索增加取消功能") {
				samples.Add(1)
			}
		}
		emit := func(kind string, fields map[string]any) {
			fields["type"] = kind
			b, _ := json.Marshal(fields)
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, b)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "event: response.created\ndata: {\"type\":\"response.created\",\"response\":{\"id\":\"prediction-public\"}}\n\n")
		if generate {
			const id, text = "prediction-public-output", "补充取消测试。"
			item := map[string]any{"type": "message", "id": id, "role": "assistant", "status": "in_progress", "content": []any{}}
			emit("response.output_item.added", map[string]any{"output_index": 0, "item": item})
			emit("response.output_text.delta", map[string]any{"item_id": id, "output_index": 0, "content_index": 0, "delta": text})
			item["status"] = "completed"
			item["content"] = []any{map[string]any{"type": "output_text", "text": text}}
			emit("response.output_item.done", map[string]any{"output_index": 0, "item": item})
		}
		fmt.Fprint(w, "event: response.completed\ndata: {\"type\":\"response.completed\",\"response\":{\"id\":\"prediction-public\",\"usage\":{\"input_tokens\":0,\"output_tokens\":0,\"total_tokens\":0}}}\n\n")
	}))
	defer server.Close()
	home := t.TempDir()
	cfg := fmt.Sprintf("cli_auth_credentials_store=\"file\"\ncheck_for_update_on_startup=false\nmodel=\"gpt-5.5\"\nmodel_provider=\"asd-prediction-test\"\napproval_policy=\"never\"\nsandbox_mode=\"read-only\"\n[history]\npersistence=\"none\"\n[model_providers.asd-prediction-test]\nname=\"Local fixture\"\nbase_url=%q\nwire_api=\"responses\"\nrequires_openai_auth=false\n", server.URL+"/v1")
	if err := os.WriteFile(filepath.Join(home, "config.toml"), []byte(cfg), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("RUST_LOG", "off")
	start := time.Now()
	text, err := (ACP{Executable: exe, CodexHome: home}).Predict(context.Background(), FixedSample())
	if err != nil {
		t.Fatalf("%v (generation requests %d, sample matches %d)", err, calls.Load(), samples.Load())
	}
	if text != "补充取消测试。" || calls.Load() != 1 || samples.Load() != 1 {
		t.Fatalf("suggestion %q, generation requests %d, sample matches %d", text, calls.Load(), samples.Load())
	}
	t.Logf("generation requests %d, elapsed %v, suggestion %q", calls.Load(), time.Since(start), text)
}

func BenchmarkMockPrediction(b *testing.B) {
	for i := 0; i < b.N; i++ {
		text, err := (Mock{}).Predict(context.Background(), FixedSample())
		if err != nil || ValidateText(text) != nil {
			b.Fatal(text, err)
		}
	}
}
