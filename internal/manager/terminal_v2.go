package manager

import (
	"context"
	"errors"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type candidateTerminal interface {
	OpenTerminalV2Candidate(context.Context, session.Session, int, int) (terminal.Connection, error)
}

// OpenTerminalV2Candidate is explicit isolation entry, never the default UI
// selector. Keep the same deletion check before any backend operation.
func (m *Manager) OpenTerminalV2Candidate(ctx context.Context, s session.Session, width, height int) (terminal.Connection, error) {
	backend, ok := m.Terminal.(candidateTerminal)
	if !ok {
		return nil, errors.New("backend has no v2 candidate transport")
	}
	if m.metadata != nil {
		if e := m.metadata.CheckSessionNotDeleted(ctx, s.ID); e != nil {
			return nil, e
		}
	}
	conn, e := backend.OpenTerminalV2Candidate(ctx, s, width, height)
	if e != nil {
		return nil, e
	}
	return m.validateOpenedTerminal(ctx, s, conn)
}
