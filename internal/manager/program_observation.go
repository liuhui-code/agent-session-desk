package manager

import (
	"context"
	"errors"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type programObserver interface {
	SupportsProgramObservation() bool
	ObserveProgram(context.Context, session.Session) (terminal.ProgramObservation, error)
}

func (m *Manager) SupportsProgramObservation() bool {
	b, ok := m.Terminal.(programObserver)
	return ok && b.SupportsProgramObservation()
}
func (m *Manager) ObserveProgram(ctx context.Context, s session.Session) (terminal.ProgramObservation, error) {
	b, ok := m.Terminal.(programObserver)
	if !ok || !b.SupportsProgramObservation() {
		return terminal.ProgramObservation{}, errors.New("native program observation unavailable")
	}
	return b.ObserveProgram(ctx, s)
}
