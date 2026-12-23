package prediction

import "errors"

const (
	claudePredictionAgent   = "@agentclientprotocol/claude-agent-acp"
	claudePredictionRelease = "0.119.2"
)

type acpHello struct {
	ProtocolVersion   int
	AgentInfo         struct{ Name, Version string }
	AgentCapabilities struct {
		SessionCapabilities struct{ Title, Options *struct{} }
	}
}

type acpModeValue struct {
	Value   string
	Options []acpModeValue
}

type acpConfigOption struct {
	ID, Type, CurrentValue string
	Options                []acpModeValue
}

type acpOpenedSession struct {
	SessionID string
	Modes     struct {
		CurrentModeID  string
		AvailableModes []struct{ ID string }
	}
	ConfigOptions []acpConfigOption
}

// Only the explicitly supported Claude release has a verified mapping from
// these tool restrictions and the declared ACP mode to this prediction profile.
func predictionSessionConfig(cwd string, claude bool, hello acpHello) (map[string]any, string, error) {
	params := map[string]any{"cwd": cwd, "mcpServers": []any{}}
	if !claude {
		return params, "read-only", nil
	}
	if hello.AgentInfo.Name != claudePredictionAgent || hello.AgentInfo.Version != claudePredictionRelease ||
		hello.AgentCapabilities.SessionCapabilities.Options == nil {
		return nil, "", errors.New("Claude ACP did not declare the supported restricted-session profile")
	}
	const mode = "plan"
	params["configOptions"] = []map[string]string{{"configId": "mode", "value": mode}}
	params["_meta"] = map[string]any{"claudeCode": map[string]any{"options": map[string]any{
		"permissionMode":                  mode,
		"tools":                           []string{},
		"disallowedTools":                 []string{"*"},
		"strictMcpConfig":                 true,
		"settingSources":                  []string{},
		"allowDangerouslySkipPermissions": false,
		"promptSuggestions":               false,
		"persistSession":                  false,
		"extraArgs":                       map[string]string{"disable-slash-commands": ""},
	}}}
	return params, mode, nil
}

func predictionModeConfirmed(opened acpOpenedSession, want string, requireDeclared bool) bool {
	if opened.SessionID == "" {
		return false
	}
	current, declared := opened.Modes.CurrentModeID, false
	for _, mode := range opened.Modes.AvailableModes {
		declared = declared || mode.ID == want
	}
	if requireDeclared && len(opened.Modes.AvailableModes) != 0 && !declared {
		return false
	}
	var configMode bool
	for _, option := range opened.ConfigOptions {
		if option.ID != "mode" {
			continue
		}
		if configMode || (requireDeclared && option.Type != "select") || (current != "" && current != option.CurrentValue) {
			return false
		}
		configMode = true
		current = option.CurrentValue
		offered := modeAvailable(option.Options, want)
		if requireDeclared && len(option.Options) != 0 && !offered {
			return false
		}
		declared = declared || offered
	}
	return current == want && (!requireDeclared || declared)
}

func modeAvailable(options []acpModeValue, want string) bool {
	for _, option := range options {
		if option.Value == want || modeAvailable(option.Options, want) {
			return true
		}
	}
	return false
}
