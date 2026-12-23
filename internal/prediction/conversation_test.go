package prediction

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestManagedACPConversation(t *testing.T) {
	for _, mode := range []string{"conversation", "permission", "mode-after-turn", "wrong-id", "unsafe-start"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			exe, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			cwd := t.TempDir()
			cmd := exec.CommandContext(ctx, exe)
			cmd.Dir, cmd.Env = cwd, []string{"ASD_TEST_PREDICTION_CHILD=managed-" + mode}
			c, err := openConversation(ctx, cmd, cwd, false, cancel)
			if mode == "unsafe-start" {
				if err == nil {
					t.Fatal("accepted a session in an unsafe mode")
				}
				return
			}
			if err != nil || c.ID() != "prediction-only" {
				t.Fatalf("open: %v", err)
			}
			defer c.Close()
			got, err := c.Prompt(ctx, "t1")
			if mode == "permission" || mode == "wrong-id" {
				if err == nil || got != "" {
					t.Fatalf("invalid turn reported as ready: %q, %v", got, err)
				}
				return
			}
			if got != "t1 reply" || err != nil {
				t.Fatalf("first reply: %q, %v", got, err)
			}
			if mode == "mode-after-turn" {
				select {
				case <-c.Done():
				case <-ctx.Done():
					t.Fatal("mode downgrade while idle did not close the session")
				}
				if _, err = c.Prompt(ctx, "forbidden"); err == nil {
					t.Fatal("prompt written following mode downgrade")
				}
				return
			}
			if got, err := c.Prompt(ctx, "t2"); got != "t2 reply" || err != nil {
				t.Fatalf("second reply: %q, %v", got, err)
			}
		})
	}
}

func runManagedACPChild(mode string) int {
	r := bufio.NewScanner(os.Stdin)
	for i, method := range []string{"initialize", "session/new", "session/prompt", "session/prompt"} {
		var m acpMessage
		if !r.Scan() || json.Unmarshal(r.Bytes(), &m) != nil || m.Method != method || string(m.ID) != fmt.Sprint(i+1) {
			return 1
		}
		switch method {
		case "initialize":
			fmt.Println(acpInitialized)
		case "session/new":
			if mode == "managed-unsafe-start" {
				fmt.Println(strings.Replace(acpOpened, "read-only", "agent", 1))
				return 0
			}
			fmt.Println(acpOpened)
		case "session/prompt":
			var p struct {
				SessionID string
				Prompt    []struct{ Text string }
			}
			if json.Unmarshal(m.Params, &p) != nil || p.SessionID != "prediction-only" || len(p.Prompt) != 1 || p.Prompt[0].Text != fmt.Sprintf("t%d", i-1) {
				return 2
			}
			if mode == "managed-permission" {
				fmt.Println(`{"jsonrpc":"2.0","id":1,"method":"session/request_permission","params":{}}`)
				return 0
			}
			fmt.Println(strings.Replace(acpChunk, "prediction-only", "elsewhere", 1))
			fmt.Println(strings.Replace(acpChunk, "补充取消测试。", p.Prompt[0].Text+" reply", 1))
			if mode == "managed-wrong-id" {
				fmt.Println(strings.Replace(acpDone, `"id":3`, `"id":42`, 1))
				return 0
			}
			fmt.Println(strings.Replace(acpDone, `"id":3`, fmt.Sprintf(`"id":%d`, i+1), 1))
			if mode == "managed-mode-after-turn" {
				fmt.Println(`{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"prediction-only","update":{"sessionUpdate":"current_mode_update","currentModeId":"agent"}}}`)
				return 0
			}
		}
	}
	if r.Scan() {
		return 3
	}
	return 0
}
