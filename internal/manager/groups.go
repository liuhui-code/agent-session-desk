package manager

import (
	"context"
	"errors"
	"fmt"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
)

// Workspace records immutable discovery before projecting mutable names and
// membership together. No terminal callback runs inside a metadata transaction.
func (m *Manager) Workspace(ctx context.Context) (session.Workspace, error) {
	rows, err := m.Terminal.List(ctx)
	if err != nil {
		return session.Workspace{}, err
	}
	for _, v := range rows {
		if err = m.metadata.Save(ctx, v); errors.Is(err, store.ErrSessionDeleted) {
			continue
		} else if err != nil {
			return session.Workspace{}, fmt.Errorf("record backend discovery: %w", err)
		}
	}
	view, err := m.metadata.Workspace(ctx, rows)
	if err != nil {
		return session.Workspace{}, err
	}
	view.Attention, err = m.metadata.PendingAttention(ctx)
	if err != nil {
		return session.Workspace{}, err
	}
	for i := range view.Attention {
		item := &view.Attention[i]
		for _, live := range view.Sessions {
			if item.Source.ID == live.ID && item.Source.RunID == live.RunID && item.Source.BackendID == live.BackendID && item.Source.Command == live.Command {
				item.Source = live
				item.TerminalAvailable = live.TerminalState == session.TerminalAvailable
				break
			}
		}
	}
	return view, nil
}

func (m *Manager) CreateGroup(ctx context.Context, parentID, name, dir string) (session.Group, error) {
	return m.metadata.CreateGroup(ctx, parentID, name, dir)
}

func (m *Manager) RenameGroup(ctx context.Context, expected session.Group, name string) (session.Group, error) {
	return m.metadata.RenameGroup(ctx, expected, name)
}

func (m *Manager) ReorderGroup(ctx context.Context, expected session.GroupOrder, delta int) ([]session.Group, error) {
	return m.metadata.ReorderGroup(ctx, expected, delta)
}

func (m *Manager) PreviewGroupRemoval(ctx context.Context, id string) (session.GroupRemoval, error) {
	return m.metadata.PreviewGroupRemoval(ctx, id)
}

func (m *Manager) RemoveGroup(ctx context.Context, expected session.GroupRemoval, observed []session.Session) (session.Workspace, error) {
	return m.metadata.RemoveGroup(ctx, expected, observed)
}

func (m *Manager) MoveToGroup(ctx context.Context, expected session.Session, target string) (session.Session, error) {
	view, err := m.Workspace(ctx)
	if err != nil {
		return session.Session{}, err
	}
	for _, v := range view.Sessions {
		if v.ID == expected.ID && v.RunID == expected.RunID && v.BackendID == expected.BackendID && v.Command == expected.Command {
			// Name edits are independent; retain their current value while the
			// original membership revision still governs this move's CAS.
			v.GroupID, v.GroupRevision = expected.GroupID, expected.GroupRevision
			return m.metadata.MoveToGroup(ctx, v, target)
		}
	}
	return session.Session{}, fmt.Errorf("original Session/Run is no longer discovered; no move applied")
}
