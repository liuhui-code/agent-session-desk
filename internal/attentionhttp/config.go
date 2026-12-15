// Package attentionhttp observes explicitly configured question APIs. It never
// submits answers, permissions or terminal input, and has no vendor defaults.
package attentionhttp

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strings"
	"unicode"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

type Fields struct {
	EventType    string `json:"event_type"` // Empty: use the SSE event name.
	EventData    string `json:"event_data"`
	RequestID    string `json:"request_id"`
	EndRequestID string `json:"end_request_id"`
	SessionID    string `json:"session_id"`
	PendingItems string `json:"pending_items"` // Empty: root array.
}
type BindingConfig struct {
	AgentSession   string `json:"agent_session"`
	CredentialFile string `json:"credential_file"`
}
type Config struct {
	Version          int             `json:"schema_version"`
	Instance         string          `json:"instance"` // Stable server identity, not its temporary port.
	EventsURL        string          `json:"events_url"`
	PendingURL       string          `json:"pending_url"`
	CompleteSnapshot bool            `json:"complete_snapshot"`
	Fields           Fields          `json:"fields"`
	Bindings         []BindingConfig `json:"bindings"`
}
type Binding struct {
	AgentSession string
	Credential   session.AgentCredential
}

func Load(r io.Reader) (Config, error) {
	var c Config
	data, err := io.ReadAll(io.LimitReader(r, 65537))
	if err != nil || len(data) > 65536 {
		return c, fmt.Errorf("HTTP attention config exceeds 64 KiB or cannot be read")
	}
	d := json.NewDecoder(strings.NewReader(string(data)))
	d.DisallowUnknownFields()
	if err = d.Decode(&c); err != nil {
		return c, fmt.Errorf("invalid HTTP attention config")
	}
	if d.Decode(new(any)) != io.EOF {
		return c, fmt.Errorf("one HTTP attention config required")
	}
	return c, c.validate()
}
func validExternal(s string) bool {
	return s != "" && len(s) <= 256 && strings.IndexFunc(s, unicode.IsControl) < 0
}
func (c Config) validate() error {
	if c.Version != 1 || !validExternal(c.Instance) || !c.CompleteSnapshot {
		return fmt.Errorf("HTTP attention requires schema 1, stable instance and complete_snapshot=true")
	}
	var origin string
	for _, address := range []string{c.EventsURL, c.PendingURL} {
		u, err := url.Parse(address)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.Fragment != "" {
			return fmt.Errorf("invalid HTTP attention endpoint")
		}
		here := u.Scheme + "://" + u.Host
		if origin != "" && origin != here {
			return fmt.Errorf("HTTP attention endpoints must share an origin")
		}
		origin = here
	}
	for _, p := range []string{c.Fields.EventType, c.Fields.EventData, c.Fields.RequestID, c.Fields.EndRequestID, c.Fields.SessionID, c.Fields.PendingItems} {
		if p != "" && !strings.HasPrefix(p, "/") {
			return fmt.Errorf("HTTP attention fields use JSON pointers")
		}
	}
	if c.Fields.RequestID == "" || c.Fields.EndRequestID == "" || c.Fields.SessionID == "" {
		return fmt.Errorf("HTTP attention request/session field mappings required")
	}
	return nil
}
