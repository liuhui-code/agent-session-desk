package prediction

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	claudeTestAgent      = "@agentclientprotocol/claude-agent-acp"
	claudeTestVersion    = "0.119.2"
	claudeTestSuggestion = "补充取消测试。"
	claudeTestSelectPlan = `"configOptions":[{"id":"mode","type":"select","category":"mode","name":"Mode","currentValue":"plan","options":[{"value":"default","name":"Default"},{"value":"plan","name":"Plan"}]}]`
	claudeTestLegacyPlan = `"modes":{"currentModeId":"plan","availableModes":[{"id":"default","name":"Default"},{"id":"plan","name":"Plan"}]}`
)

func runClaudeACPTestChild(mode string) int {
	trace, err := os.Create(os.Getenv("ASD_TEST_PREDICTION_CLAUDE_TRACE"))
	if err != nil {
		return 1
	}
	defer trace.Close()
	if os.Getenv("CLAUDE_CONFIG_DIR") != os.Getenv("ASD_TEST_PREDICTION_CLAUDE_WANT_HOME") {
		fmt.Fprintln(trace, "!invalid isolated home")
		return 1
	}

	reader := bufio.NewScanner(os.Stdin)
	for i := 1; reader.Scan(); i++ {
		var msg acpMessage
		if json.Unmarshal(reader.Bytes(), &msg) != nil || msg.JSONRPC != "2.0" || string(msg.ID) != fmt.Sprint(i) {
			fmt.Fprintln(trace, "!invalid message")
			return 2
		}
		fmt.Fprintln(trace, msg.Method)
		switch msg.Method {
		case "initialize":
			var params struct{ ProtocolVersion int }
			if i != 1 || json.Unmarshal(msg.Params, &params) != nil || params.ProtocolVersion != 1 {
				fmt.Fprintln(trace, "!invalid initialize")
				return 3
			}
			name, version := claudeTestAgent, claudeTestVersion
			capabilities := `{"options":{}}`
			switch mode {
			case "claude-other-agent":
				name = "@agentclientprotocol/codex-acp"
			case "claude-other-version":
				version = "0.119.1"
			case "claude-options-capability-absent":
				capabilities = "{}"
			}
			fmt.Printf("{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"protocolVersion\":1,\"agentInfo\":{\"name\":%q,\"version\":%q},\"agentCapabilities\":{\"sessionCapabilities\":%s}}}\n", name, version, capabilities)
		case "session/new":
			if i != 2 || !validClaudeTestSetup(msg.Params) {
				fmt.Fprintln(trace, "!invalid session/new")
				return 4
			}
			fmt.Printf("{\"jsonrpc\":\"2.0\",\"id\":2,\"result\":{\"sessionId\":\"prediction-only\"%s}}\n", claudeTestMode(mode))
		case "session/prompt":
			var params struct {
				SessionID string
				Prompt    []struct{ Type, Text string }
			}
			if i != 3 || json.Unmarshal(msg.Params, &params) != nil || params.SessionID != "prediction-only" ||
				len(params.Prompt) != 1 || params.Prompt[0].Type != "text" || !strings.Contains(params.Prompt[0].Text, FixedSample().Transcript) {
				fmt.Fprintln(trace, "!invalid session/prompt")
				return 5
			}
			fmt.Println(acpChunk)
			switch mode {
			case "claude-mode-downgrade":
				fmt.Println(`{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"prediction-only","update":{"sessionUpdate":"current_mode_update","currentModeId":"default"}}}`)
			case "claude-config-downgrade":
				opts := strings.Replace(claudeTestSelectPlan, `"currentValue":"plan"`, `"currentValue":"default"`, 1)
				writeClaudeTestConfigUpdate(opts)
			case "claude-config-mode-missing":
				writeClaudeTestConfigUpdate(`"configOptions":[{"id":"model","type":"select","category":"model","name":"Model","currentValue":"default","options":[{"value":"default","name":"Default"}]}]`)
			case "claude-config-plan-not-offered":
				opts := strings.Replace(claudeTestSelectPlan, `,{"value":"plan","name":"Plan"}`, "", 1)
				writeClaudeTestConfigUpdate(opts)
			case "claude-foreign-mode-change":
				fmt.Println(`{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"other","update":{"sessionUpdate":"current_mode_update","currentModeId":"default"}}}`)
			}
			fmt.Println(acpDone)
		default:
			return 6
		}
	}
	return 0
}

func writeClaudeTestConfigUpdate(opts string) {
	fmt.Printf("{\"jsonrpc\":\"2.0\",\"method\":\"session/update\",\"params\":{\"sessionId\":\"prediction-only\",\"update\":{\"sessionUpdate\":\"config_option_update\",%s}}}\n", opts)
}

func validClaudeTestSetup(raw json.RawMessage) bool {
	var params struct {
		Cwd           string
		MCPServers    []json.RawMessage
		ConfigOptions []struct{ ConfigID, Value string }
		Meta          struct {
			ClaudeCode struct {
				Options struct {
					Tools                           []string
					DisallowedTools                 []string
					SettingSources                  []string
					StrictMCPConfig                 bool
					PermissionMode                  string
					PersistSession                  *bool
					AllowDangerouslySkipPermissions *bool
				}
			}
		} `json:"_meta"`
	}
	if json.Unmarshal(raw, &params) != nil || !filepath.IsAbs(params.Cwd) ||
		params.MCPServers == nil || len(params.MCPServers) != 0 || len(params.ConfigOptions) != 1 ||
		params.ConfigOptions[0].ConfigID != "mode" || params.ConfigOptions[0].Value != "plan" {
		return false
	}
	options := params.Meta.ClaudeCode.Options
	return options.Tools != nil && len(options.Tools) == 0 &&
		slices.Equal(options.DisallowedTools, []string{"*"}) &&
		options.SettingSources != nil && len(options.SettingSources) == 0 &&
		options.StrictMCPConfig && options.PermissionMode == "plan" &&
		options.PersistSession != nil && !*options.PersistSession &&
		options.AllowDangerouslySkipPermissions != nil && !*options.AllowDangerouslySkipPermissions
}

func claudeTestMode(mode string) string {
	switch mode {
	case "claude-legacy":
		return "," + claudeTestLegacyPlan
	case "claude-mode-absent":
		return ""
	case "claude-legacy-plan-not-offered":
		return "," + strings.Replace(claudeTestLegacyPlan, `{"id":"plan","name":"Plan"}`, `{"id":"acceptEdits","name":"Accept edits"}`, 1)
	case "claude-plan-not-offered", "claude-select-plan-missing-with-legacy":
		selectOption := strings.Replace(claudeTestSelectPlan, `{"value":"plan","name":"Plan"}`, `{"value":"acceptEdits","name":"Accept edits"}`, 1)
		if mode == "claude-select-plan-missing-with-legacy" {
			return "," + selectOption + "," + claudeTestLegacyPlan
		}
		return "," + selectOption
	case "claude-mode-not-select":
		return "," + strings.Replace(claudeTestSelectPlan, `"type":"select"`, `"type":"unknown"`, 1)
	case "claude-current-unsafe":
		return "," + strings.Replace(claudeTestSelectPlan, `"currentValue":"plan"`, `"currentValue":"default"`, 1)
	case "claude-current-conflict":
		return "," + claudeTestSelectPlan + "," + strings.Replace(claudeTestLegacyPlan, `"currentModeId":"plan"`, `"currentModeId":"default"`, 1)
	default:
		return "," + claudeTestSelectPlan
	}
}

func TestACPClaudeProfileFailsClosed(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name    string
		methods int
		success bool
	}{
		{"select", 3, true},
		{"legacy", 3, true},
		{"other-agent", 1, false},
		{"other-version", 1, false},
		{"options-capability-absent", 1, false},
		{"mode-absent", 2, false},
		{"plan-not-offered", 2, false},
		{"select-plan-missing-with-legacy", 2, false},
		{"legacy-plan-not-offered", 2, false},
		{"mode-not-select", 2, false},
		{"current-unsafe", 2, false},
		{"current-conflict", 2, false},
		{"mode-downgrade", 3, false},
		{"config-downgrade", 3, false},
		{"config-mode-missing", 3, false},
		{"config-plan-not-offered", 3, false},
		{"foreign-mode-change", 3, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			trace := filepath.Join(t.TempDir(), "requests.log")
			t.Setenv("ASD_TEST_PREDICTION_CHILD", "claude-"+tc.name)
			t.Setenv("ASD_TEST_PREDICTION_CLAUDE_TRACE", trace)
			home := t.TempDir()
			t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
			t.Setenv("ASD_TEST_PREDICTION_CLAUDE_WANT_HOME", home)
			text, err := (ACP{Executable: exe, ClaudeHome: home}).Predict(context.Background(), FixedSample())
			wire, readErr := os.ReadFile(trace)
			if readErr != nil {
				t.Fatalf("fixture trace missing: %v (prediction: %v)", readErr, err)
			}
			want := []string{"initialize", "session/new", "session/prompt"}
			if methods := strings.Fields(string(wire)); !slices.Equal(methods, want[:tc.methods]) {
				t.Fatalf("requests %q, want %v (prediction: %v)", wire, want[:tc.methods], err)
			}
			if tc.success {
				if err != nil || text != claudeTestSuggestion {
					t.Fatalf("got %q, %v", text, err)
				}
			} else if err == nil || text != "" {
				t.Fatalf("unexpected suggestion %q, %v", text, err)
			}
		})
	}
}
