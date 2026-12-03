package manager

import (
	"context"
	"errors"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

type formObserver interface {
	SupportsFormObservation() bool
	ObserveLiveForm(context.Context, session.Session) (session.Preview, error)
}

func (m *Manager) SupportsFormObservation() bool {
	b, ok := m.Terminal.(formObserver)
	return ok && b.SupportsFormObservation()
}

// Passive observation does not use ReadRange/Record or write metadata/output.
func (m *Manager) ObserveLiveForm(ctx context.Context, s session.Session) (session.Preview, error) {
	b, ok := m.Terminal.(formObserver)
	if !ok || !b.SupportsFormObservation() {
		return session.Preview{}, errors.New("live form observation unavailable")
	}
	return b.ObserveLiveForm(ctx, s)
}
