package session

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
	"unicode"
	"unicode/utf8"
)

const MaxAttentionItems = 256
const MaxAttentionEventBytes = 16384

type AttentionEvent struct {
	ID      string           `json:"attention_id"`
	Version int64            `json:"version"`
	Kind    string           `json:"kind"`
	State   string           `json:"state"`
	Title   string           `json:"title"`
	Detail  string           `json:"detail,omitempty"`
	Origin  *AttentionOrigin `json:"origin,omitempty"`
}

// AttentionOrigin retains adapter identity without exposing transport metadata
// as the user-facing question detail. It is not an authorization credential.
type AttentionOrigin struct {
	Adapter      string `json:"adapter"`
	Instance     string `json:"instance"`
	AgentSession string `json:"agent_session"`
	RequestID    string `json:"request_id"`
}

func (e AttentionEvent) Fingerprint() (string, error) {
	if o := e.Origin; o != nil {
		for _, s := range []string{o.Adapter, o.Instance, o.AgentSession, o.RequestID} {
			if s == "" || len(s) > 256 || !utf8.ValidString(s) {
				return "", fmt.Errorf("invalid attention origin")
			}
			for _, r := range s {
				if unicode.IsControl(r) {
					return "", fmt.Errorf("invalid attention origin")
				}
			}
		}
	}
	if !ValidID(e.ID) || e.Version < 1 || (e.Kind != "approval" && e.Kind != "question") || (e.State != "pending" && e.State != "resolved" && e.State != "withdrawn") {
		return "", fmt.Errorf("invalid attention identity, version, kind or state")
	}
	if e.Title == "" || len(e.Title) > 256 || !utf8.ValidString(e.Title) {
		return "", fmt.Errorf("attention title must be 1-256 UTF-8 bytes")
	}
	for _, r := range e.Title {
		if unicode.IsControl(r) {
			return "", fmt.Errorf("attention title must be one line without controls")
		}
	}
	if len(e.Detail) > 8192 {
		return "", fmt.Errorf("attention detail exceeds 8 KiB")
	}
	if e.Detail != "" {
		if err := ValidateMessageBody(e.Detail); err != nil {
			return "", err
		}
	}
	data, err := json.Marshal(e)
	if err != nil || len(data) > MaxAttentionEventBytes {
		return "", fmt.Errorf("attention event exceeds 16 KiB")
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

type AttentionItem struct {
	// TerminalReported is ephemeral native evidence, never a trusted producer event.
	TerminalReported bool `json:"terminal_reported,omitempty"`
	// Inferred is an ephemeral presentation hint, never a trusted producer event.
	Inferred bool `json:"inferred,omitempty"`
	AttentionEvent
	EventID           string     `json:"event_id"`
	Source            Session    `json:"source"`
	ViewedAt          *time.Time `json:"viewed_at,omitempty"`
	SnoozedUntil      *time.Time `json:"snoozed_until,omitempty"`
	ReminderRevision  int64      `json:"reminder_revision,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	TerminalAvailable bool       `json:"terminal_available"`
}

// ReminderDue controls presentation; only trusted stored pending blocks delivery.
func (i AttentionItem) ReminderDue(now time.Time) bool {
	return i.State == "pending" && (i.SnoozedUntil == nil || !i.SnoozedUntil.After(now))
}
