package prediction

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"
)

// DecodeNativeUpdate decodes the opt-in ACP text-only suggestion update.
// A matched empty result withdraws the previous suggestion.
func DecodeNativeUpdate(params json.RawMessage, sessionID string) (string, bool, error) {
	if len(params) > maxACPFrame || !utf8.Valid(params) {
		return "", false, errors.New("invalid ACP suggestion frame")
	}
	var update struct {
		SessionID string
		Update    struct {
			SessionUpdate string
			Suggestions   json.RawMessage
		}
	}
	if err := json.Unmarshal(params, &update); err != nil {
		return "", false, err
	}
	if sessionID == "" || update.SessionID != sessionID || update.Update.SessionUpdate != "prompt_suggestions_update" {
		return "", false, nil
	}
	var suggestions []struct {
		Prompt []struct {
			Type string
			Text *string
		}
	}
	raw := update.Update.Suggestions
	if len(raw) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) || json.Unmarshal(raw, &suggestions) != nil {
		return "", true, errors.New("invalid ACP suggestions list")
	}
	if len(suggestions) == 0 {
		return "", true, nil
	}
	if len(suggestions[0].Prompt) == 0 {
		return "", true, errors.New("ACP suggestion has no prompt")
	}
	var text strings.Builder
	for _, part := range suggestions[0].Prompt {
		switch {
		case part.Type == "" || (part.Type == "text" && part.Text == nil):
			return "", true, errors.New("invalid ACP suggestion content")
		case part.Type != "text":
			return "", true, nil
		default:
			text.WriteString(*part.Text)
		}
	}
	return text.String(), true, nil
}
