package prediction

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func runCodexHistoryTestChild(mode string) int {
	if len(os.Args) != 2 || os.Args[1] != "app-server" {
		return 1
	}
	reader := bufio.NewScanner(os.Stdin)
	for _, method := range []string{"initialize", "initialized", "thread/read", "thread/turns/list"} {
		var msg acpMessage
		if !reader.Scan() || json.Unmarshal(reader.Bytes(), &msg) != nil || msg.Method != method {
			return 2
		}
		switch method {
		case "initialize":
			fmt.Println(`{"id":1,"result":{"userAgent":"fixed fixture"}}`)
		case "thread/read":
			if !strings.Contains(string(msg.Params), `"includeTurns":false`) || !strings.Contains(string(msg.Params), `"threadId":"fixture-thread"`) {
				return 3
			}
			id := "fixture-thread"
			if mode == "history-foreign" {
				id = "foreign"
			}
			fmt.Printf("{\"id\":2,\"result\":{\"thread\":{\"id\":%q,\"status\":{\"type\":\"notLoaded\"}}}}\n", id)
			if mode == "history-foreign" {
				if reader.Scan() {
					return 4
				}
				return 0
			}
		case "thread/turns/list":
			if !strings.Contains(string(msg.Params), `"threadId":"fixture-thread"`) || !strings.Contains(string(msg.Params), `"itemsView":"full"`) || !strings.Contains(string(msg.Params), `"limit":1`) || !strings.Contains(string(msg.Params), `"sortDirection":"desc"`) {
				return 5
			}
			page := codexCompletedPage
			if mode == "history-busy" {
				page = strings.ReplaceAll(page, `"status":"completed"`, `"status":"inProgress"`)
			}
			fmt.Printf("{\"id\":3,\"result\":%s}\n", page)
		}
	}
	if reader.Scan() {
		return 6
	}
	return 0
}

func TestCodexHistoryChildUsesOnlyScopedReads(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"history-completed", "history-foreign", "history-busy"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("ASD_TEST_PREDICTION_CHILD", mode)
			start := time.Now()
			snapshot, err := (CodexHistory{Executable: exe, Home: t.TempDir()}).Read(context.Background(), "fixture-thread")
			t.Logf("one history subprocess: %v", time.Since(start))
			if mode == "history-completed" {
				if err != nil || snapshot.Stamp.TurnID != "turn-A" || snapshot.Transcript != "用户：检查取消功能\n助手：取消场景还没有测试。" {
					t.Fatalf("got %+v, %v", snapshot, err)
				}
			} else if err == nil || snapshot != (HistorySnapshot{}) {
				t.Fatalf("accepted %+v, %v", snapshot, err)
			}
		})
	}
}

func TestCodexHistoryExternalPrediction(t *testing.T) {
	thread := os.Getenv("ASD_TEST_CODEX_HISTORY_THREAD")
	if thread == "" {
		t.Skip("requires a synthetic thread and isolated source/prediction homes")
	}
	source := CodexHistory{Executable: os.Getenv("ASD_TEST_CODEX_PATH"), Home: os.Getenv("ASD_TEST_CODEX_HISTORY_HOME")}
	provider := ACP{Executable: os.Getenv("ASD_TEST_PREDICTION_ACP"), CodexHome: os.Getenv("ASD_TEST_CODEX_PREDICTION_HOME")}
	if source.Home == "" || provider.CodexHome == "" || source.Home == provider.CodexHome {
		t.Fatal("distinct synthetic homes required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	h := BoundHistory{SessionID: "fixture-session", RunID: "fixture-run", ThreadID: thread, Reader: source}
	start := time.Now()
	text, stamp, err := h.Predict(ctx, Target{SessionID: "fixture-session", RunID: "fixture-run"}, provider)
	if err != nil {
		t.Fatal(err)
	}
	if stamp.ThreadID != thread || stamp.TurnID == "" || text != "补充取消测试。" {
		t.Fatalf("unexpected synthetic result: %q, stamp verified %v", text, stamp.ThreadID == thread)
	}
	t.Logf("two real history reads plus one prediction: %v", time.Since(start))
}
