package prediction

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestACPClaudeExternalNoTools(t *testing.T) {
	executable := os.Getenv("ASD_TEST_CLAUDE_ACP")
	if executable == "" {
		t.Skip("set ASD_TEST_CLAUDE_ACP to the pinned adapter entry")
	}
	var completed, withTools, withSample atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"data":[],"has_more":false}`)
			return
		}
		var body struct {
			Model    string
			Messages json.RawMessage
			Tools    []struct{ Name string }
		}
		if r.URL.Path != "/v1/messages" || json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body) != nil {
			http.Error(w, "unexpected synthetic endpoint request", http.StatusBadRequest)
			return
		}
		completed.Add(1)
		if len(body.Tools) != 0 {
			withTools.Add(1)
		}
		if strings.Contains(string(body.Messages), "给本地搜索增加取消功能") {
			withSample.Add(1)
		}
		writeClaudePredictionFixture(w, body.Model)
	}))
	defer server.Close()
	t.Setenv("ANTHROPIC_BASE_URL", server.URL)
	t.Setenv("ANTHROPIC_API_KEY", "asd-local-test-only")
	t.Setenv("ANTHROPIC_AUTH_TOKEN", "")
	t.Setenv("CLAUDE_CODE_USE_BEDROCK", "")
	t.Setenv("CLAUDE_CODE_USE_VERTEX", "")
	t.Setenv("CLAUDE_CODE_USE_FOUNDRY", "")
	t.Setenv("DISABLE_TELEMETRY", "1")
	t.Setenv("CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC", "1")
	start := time.Now()
	text, err := (ACP{Executable: executable, ClaudeHome: t.TempDir()}).Predict(context.Background(), FixedSample())
	if err != nil || text != "补充取消测试。" || completed.Load() != 1 || withSample.Load() != 1 || withTools.Load() != 0 {
		t.Fatalf("text=%q err=%v generation=%d with sample=%d with tools=%d", text, err, completed.Load(), withSample.Load(), withTools.Load())
	}
	t.Logf("one authentic Claude ACP generation with an empty model tool list in %v", time.Since(start))

	managed, err := ManagedACP("claude", executable, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	text, err = managed.Predict(context.Background(), FixedSample())
	if err != nil || text != "补充取消测试。" || completed.Load() != 2 || withSample.Load() != 2 || withTools.Load() != 0 {
		t.Fatalf("managed Claude prediction: text=%q err=%v generation=%d with sample=%d with tools=%d", text, err, completed.Load(), withSample.Load(), withTools.Load())
	}

	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	before := completed.Load()
	text, err = (ACP{Executable: executable}).Predict(context.Background(), FixedSample())
	if text != "" || err == nil || !strings.Contains(err.Error(), "did not confirm read-only mode") || completed.Load() != before {
		t.Fatalf("unmatched real adapter leaked a request: text=%q err=%v new requests=%d", text, err, completed.Load()-before)
	}
	t.Log("authentic Claude session without the restricted profile refused before any model request")
}

func writeClaudePredictionFixture(w http.ResponseWriter, model string) {
	w.Header().Set("Content-Type", "text/event-stream")
	emit := func(kind string, fields map[string]any) {
		fields["type"] = kind
		payload, _ := json.Marshal(fields)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, payload)
	}
	emit("message_start", map[string]any{"message": map[string]any{
		"id": "msg_asd_fixture", "type": "message", "role": "assistant", "model": model, "content": []any{},
		"stop_reason": nil, "stop_sequence": nil, "usage": map[string]int{"input_tokens": 7, "output_tokens": 1},
	}})
	emit("content_block_start", map[string]any{"index": 0, "content_block": map[string]string{"type": "text", "text": ""}})
	emit("content_block_delta", map[string]any{"index": 0, "delta": map[string]string{"type": "text_delta", "text": "补充取消测试。"}})
	emit("content_block_stop", map[string]any{"index": 0})
	emit("message_delta", map[string]any{"delta": map[string]any{"stop_reason": "end_turn", "stop_sequence": nil}, "usage": map[string]int{"output_tokens": 8}})
	emit("message_stop", map[string]any{})
}
