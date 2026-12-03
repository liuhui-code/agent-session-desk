package manager

import (
	"context"
	"fmt"
	"reflect"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func (m *Manager) PreviewSessionDeletion(ctx context.Context, id string) (session.Deletion, error) {
	rows, err := m.Terminal.List(ctx)
	if err != nil {
		return session.Deletion{}, fmt.Errorf("backend observation required before deletion: %w", err)
	}
	review, err := m.metadata.PreviewSessionDeletion(ctx, id)
	if err != nil {
		return review, err
	}
	review.Target.TerminalState = session.TerminalUnknown
	matches := 0
	for _, v := range rows {
		if v.ID != id {
			continue
		}
		matches++
		if v.RunID != review.Target.RunID || v.BackendID != review.Target.BackendID || v.Command != review.Target.Command || (v.TerminalState != session.TerminalAvailable && v.TerminalState != session.TerminalExited) {
			return review, fmt.Errorf("Session terminal identity or state is ambiguous; no deletion allowed")
		}
		review.Target.TerminalState = v.TerminalState
		review.StopRequired = true
	}
	if matches > 1 {
		return review, fmt.Errorf("multiple backend terminals for Session; no deletion allowed")
	}
	return review, nil
}

// DeleteSession deliberately has two outcomes: the terminal may be stopped
// even when a later check/commit fails. Never retry either effect automatically.
func (m *Manager) DeleteSession(ctx context.Context, expected session.Deletion) error {
	fresh, err := m.PreviewSessionDeletion(ctx, expected.Target.ID)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(fresh, expected) {
		return fmt.Errorf("deletion review changed; refresh and review again; no stop attempted")
	}
	if err = m.metadata.CheckWritable(ctx); err != nil {
		return fmt.Errorf("metadata not writable; no stop or deletion attempted: %w", err)
	}
	if expected.StopRequired {
		if err = m.StopReviewed(ctx, expected.Target); err != nil {
			return fmt.Errorf("stop outcome uncertain; deletion not committed; refresh before reviewing again: %w", err)
		}
	}
	rows, err := m.Terminal.List(ctx)
	if err != nil {
		return fmt.Errorf("could not verify backend absence; original Run may be stopped, deletion not committed: %w", err)
	}
	for _, v := range rows {
		if v.ID == expected.Target.ID {
			return fmt.Errorf("backend terminal still present; deletion not committed; refresh and review again")
		}
	}
	if err = m.metadata.DeleteSession(ctx, expected); err != nil {
		return fmt.Errorf("deletion unconfirmed; original Run may already be stopped; refresh before reviewing again: %w", err)
	}
	return nil
}

// DeletedSessions supplies explicit scoped revocation to an already-open UI.
func (m *Manager) DeletedSessions(ctx context.Context, ids []string) ([]string, error) {
	return m.metadata.DeletedSessions(ctx, ids)
}
