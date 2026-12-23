package prediction

import (
	"os"
	"strings"
)

// Keep model authentication/environment configuration available to an
// explicitly trusted adapter, but do not hand it the workbench's binding
// or carry ambient Codex storage overrides across the two homes.
func predictionChildEnvironment() []string {
	env := os.Environ()
	result := make([]string, 0, len(env))
	for _, entry := range env {
		key, _, _ := strings.Cut(entry, "=")
		key = strings.ToUpper(key)
		switch key {
		case "CODEX_HOME", "CODEX_SQLITE_HOME", "CODEX_THREAD_ID", "CODEX_SESSION_ID",
			"CLAUDE_CONFIG_DIR", "CLAUDE_CODE_EXECUTABLE", "CLAUDE_AGENT_ACP_PROTOCOL":
			continue
		}
		if key == "ASD_PREDICTION" || strings.HasPrefix(key, "ASD_PREDICTION_") {
			continue
		}
		result = append(result, entry)
	}
	return result
}
