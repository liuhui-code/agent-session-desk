package manager

import (
	"context"
	"errors"
	"os/exec"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type interactiveTerminal interface {
	OpenTerminal(context.Context, session.Session, int, int) (terminal.Connection, error)
}

func (m *Manager) SupportsTerminal() bool {
	if capability, ok := m.Terminal.(interface{ SupportsTerminal() bool }); ok {
		return capability.SupportsTerminal()
	}
	_, ok := m.Terminal.(interactiveTerminal)
	return ok
}

// OpenTerminal opens a view of the exact existing Run. The backend revalidates
// the live target; metadata history is never a source of control authority.
func (m *Manager) OpenTerminal(ctx context.Context, s session.Session, width, height int) (terminal.Connection, error) {
	backend, ok := m.Terminal.(interactiveTerminal)
	if !ok {
		return nil, errors.New("this backend does not provide a Tab terminal transport")
	}
	if m.metadata != nil {
		if err := m.metadata.CheckSessionNotDeleted(ctx, s.ID); err != nil {
			return nil, err
		}
	}
	conn, err := backend.OpenTerminal(ctx, s, width, height)
	if err != nil {
		return nil, err
	}
	return m.validateOpenedTerminal(ctx, s, conn)
}

// Attach also refuses a stale app identity before preparing any native client.
func (m *Manager) Attach(ctx context.Context, s session.Session) (*exec.Cmd, error) {
	if m.metadata != nil {
		if err := m.metadata.CheckSessionNotDeleted(ctx, s.ID); err != nil {
			return nil, err
		}
	}
	return m.Terminal.Attach(ctx, s)
}

// A bind can finish after deletion/cancellation. Revalidate the original
// identity before any ordinary UI caller receives authority to use the view.
func (m *Manager) validateOpenedTerminal(ctx context.Context, s session.Session, conn terminal.Connection) (terminal.Connection, error) {
	err := ctx.Err()
	if err == nil && m.metadata != nil {
		err = m.metadata.CheckSessionNotDeleted(ctx, s.ID)
	}
	if err != nil {
		if conn != nil {
			if c, ok := conn.(terminal.ViewTargetConnection); ok {
				c.RevokeViewTarget()
			}
			_ = conn.Close()
		}
		return nil, err
	}
	return conn, nil
}
