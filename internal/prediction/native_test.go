package prediction

import (
	"encoding/json"
	"testing"
)

func TestDecodeNativeUpdate(t *testing.T) {
	for _, tc := range []struct {
		name, variant, suggestions, text string
		matched, invalid                 bool
	}{
		{"replace", "prompt_suggestions_update", `[{"prompt":[{"type":"text","text":"写"},{"type":"text","text":"测试"}]},{"prompt":[{"type":"text","text":"ignored"}]}]`, "写测试", true, false},
		{"withdraw", "prompt_suggestions_update", "[]", "", true, false},
		{"other", "session_info_update", "[]", "", false, false},
		{"rich", "prompt_suggestions_update", `[{"prompt":[{"type":"text","text":"partial"},{"type":"image"}]}]`, "", true, false},
		{"null", "prompt_suggestions_update", "null", "", true, true},
		{"shape", "prompt_suggestions_update", "{}", "", true, true},
		{"empty prompt", "prompt_suggestions_update", `[{"prompt":[]}]`, "", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := json.RawMessage(`{"sessionId":"one","update":{"sessionUpdate":"` + tc.variant + `","suggestions":` + tc.suggestions + `}}`)
			text, matched, err := DecodeNativeUpdate(raw, "one")
			if text != tc.text || matched != tc.matched || (err != nil) != tc.invalid {
				t.Fatalf("decoded %q, %v, %v", text, matched, err)
			}
			if _, matched, err := DecodeNativeUpdate(raw, "other"); err != nil || matched {
				t.Fatalf("foreign session matched: %v, %v", matched, err)
			}
		})
	}
}
