package pet

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// Source-derived contract frames, not a recording of DevEco or Windows.
func devecoContractFrame(t *testing.T, text string) []byte {
	t.Helper()
	var rows []terminal.Row
	for _, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		rows = append(rows, terminal.Row{Runs: []terminal.Run{{Text: line, Width: ansi.StringWidth(line)}}})
	}
	b, err := json.Marshal(map[string]any{"session_name": "synthetic-form", "layout": map[string]any{"type": "leaf", "id": 7, "active": true, "rows": 32, "cols": 120, "cursor_row": 0, "cursor_col": 0, "hide_cursor": true, "rows_v2": rows}})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestDevEcoContractPollThroughNativeProtocolUIAndCompanion(t *testing.T) {
	for _, tc := range []struct {
		name string
		kind Kind
	}{{"permission", Approval}, {"permission-narrow", Approval}, {"question", Question}} {
		t.Run(tc.name, func(t *testing.T) {
			text, err := os.ReadFile("../formwatch/testdata/deveco-contract-" + tc.name + ".txt")
			if err != nil {
				t.Fatal(err)
			}
			svc := &formStreamService{waitingFrame: devecoContractFrame(t, string(text)), clearedFrame: devecoContractFrame(t, "PS> \n"), expectedKind: tc.kind}
			testFormServiceToCompanion(t, "", "", svc)
		})
	}
}
