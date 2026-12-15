package attentionhttp

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func (l *Listener) binding(sid string) (Binding, bool) {
	for _, b := range l.bindings {
		if b.AgentSession == sid {
			return b, true
		}
	}
	return Binding{}, false
}
func (l *Listener) document(b Binding, r request) (string, session.AttentionOrigin) {
	p := session.AttentionOrigin{Adapter: "http-question-v1", Instance: l.config.Instance, AgentSession: r.Session, RequestID: r.ID}
	key, _ := json.Marshal([]string{p.Adapter, p.Instance, b.Credential.SessionID, b.Credential.RunID, r.Session, r.ID})
	hash := sha256.Sum256(key)
	return hex.EncodeToString(hash[:16]), p
}
func (l *Listener) apply(ctx context.Context, r request, state string) error {
	b, ok := l.binding(r.Session)
	if !ok {
		return nil
	}
	id, origin := l.document(b, r)
	for range 3 {
		old, err := l.sink.Attention(ctx, id)
		version := int64(1)
		if err == nil {
			if old.Source.ID != b.Credential.SessionID || old.Source.RunID != b.Credential.RunID || old.Origin == nil || *old.Origin != origin || old.Kind != "question" {
				return fmt.Errorf("HTTP question identity conflict")
			}
			if old.State != "pending" || old.State == state {
				return nil
			}
			if old.Version == math.MaxInt64 {
				return fmt.Errorf("HTTP question version exhausted")
			}
			version = old.Version + 1
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		_, err = l.sink.ReportAttention(ctx, b.Credential, session.AttentionEvent{ID: id, Version: version, Kind: "question", State: state, Title: "Agent question", Detail: "Answer or dismiss this question in the original terminal.", Origin: &origin})
		if err == nil {
			return nil
		}
		// Re-read after a competing observer's commit; do not invent a new ID.
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	return fmt.Errorf("HTTP question persistence unconfirmed")
}

func (l *Listener) reconcile(ctx context.Context) error {
	resp, err := l.get(ctx, l.config.PendingURL, false)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1048577))
	if err != nil || len(data) > 1048576 {
		return fmt.Errorf("HTTP pending snapshot exceeds 1 MiB or cannot be read")
	}
	var v any
	if json.Unmarshal(data, &v) != nil {
		return fmt.Errorf("invalid HTTP pending JSON")
	}
	list, ok := pointer(v, l.config.Fields.PendingItems)
	if !ok {
		return fmt.Errorf("HTTP pending array missing")
	}
	items, ok := list.([]any)
	if !ok || len(items) > session.MaxAttentionItems {
		return fmt.Errorf("HTTP pending snapshot must be an array of at most 256 requests")
	}
	// Validate the entire snapshot before changing anything. A malformed/partial
	// response must never masquerade as an empty, authoritative pending list.
	requests := make([]request, 0, len(items))
	seen := map[request]bool{}
	for _, item := range items {
		r, e := l.decodeRequest(item, false)
		if e != nil {
			return e
		}
		if seen[r] {
			return fmt.Errorf("duplicate request in HTTP pending snapshot")
		}
		seen[r] = true
		requests = append(requests, r)
	}
	old, err := l.sink.PendingAttention(ctx)
	if err != nil {
		return err
	}
	for _, r := range requests {
		if err = l.apply(ctx, r, "pending"); err != nil {
			return err
		}
	}
	for _, item := range old {
		p := item.Origin
		if p == nil || p.Adapter != "http-question-v1" || p.Instance != l.config.Instance {
			continue
		}
		b, ok := l.binding(p.AgentSession)
		if !ok {
			continue
		}
		r := request{p.RequestID, p.AgentSession}
		id, origin := l.document(b, r)
		if item.ID != id || *p != origin || item.Source.ID != b.Credential.SessionID || item.Source.RunID != b.Credential.RunID || seen[r] {
			continue
		}
		// Absence proves it is no longer pending, not whether it was approved,
		// answered, rejected or cancelled. Preserve that distinction as withdrawn.
		if err = l.apply(ctx, r, "withdrawn"); err != nil {
			return err
		}
	}
	return nil
}
