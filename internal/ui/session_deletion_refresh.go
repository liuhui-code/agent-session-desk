package ui

import (
	"context"
	"strings"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

type deletionObservationService interface {
	DeletedSessions(context.Context, []string) ([]string, error)
}

func (m *Model) deletionReferences() []string {
	var ids []string
	for _, s := range m.sessions {
		ids = append(ids, s.ID)
	}
	if w := m.workspace; w != nil {
		if w.streamSource.ID != "" {
			ids = append(ids, w.streamSource.ID)
		}
		for _, t := range w.tabs {
			ids = append(ids, t.session.ID)
		}
		for _, s := range w.snapshots {
			id, _, _ := strings.Cut(s.key, ":")
			ids = append(ids, id)
		}
		for _, key := range w.recent {
			id, _, _ := strings.Cut(key, ":")
			ids = append(ids, id)
		}
	}
	for key := range m.activity.entries {
		id, _, _ := strings.Cut(key, ":")
		ids = append(ids, id)
	}
	for _, entry := range m.program.entries {
		ids = append(ids, entry.source.ID)
	}
	if item := m.attention.opening; item != nil {
		ids = append(ids, item.Source.ID)
	}
	for _, item := range m.attention.items {
		ids = append(ids, item.Source.ID)
	}
	if d := m.recoveryUI.center; d != nil {
		for _, s := range d.rows {
			ids = append(ids, s.ID)
		}
	}
	for _, r := range m.history.rows {
		if !r.Deleted {
			ids = append(ids, r.Session.ID)
		}
	}
	return ids
}
func readSessions(ctx context.Context, svc Service, generation uint64, references []string) sessionsMsg {
	msg := sessionsMsg{generation: generation}
	if service, ok := svc.(groupService); ok {
		view, err := service.Workspace(ctx)
		msg.err = err
		msg.attention = view.Attention
		msg.sessions = view.Sessions
		msg.groups = view.Groups
		msg.orderStamps = view.OrderStamps
	} else {
		msg.sessions, msg.err = svc.List(ctx)
	}
	if msg.err == nil {
		if service, ok := svc.(deletionObservationService); ok {
			for _, s := range msg.sessions {
				references = append(references, s.ID)
			}
			msg.deleted, msg.err = service.DeletedSessions(ctx, references)
		}
	}
	msg.observedAt = time.Now()
	return msg
}
func withoutDeletedRows(rows []session.Session, ids []string) []session.Session {
	if len(ids) == 0 {
		return rows
	}
	out := make([]session.Session, 0, len(rows))
	for _, s := range rows {
		if !deletedID(ids, s.ID) {
			out = append(out, s)
		}
	}
	return out
}
func withoutDeletedAttention(rows []session.AttentionItem, ids []string) []session.AttentionItem {
	if len(ids) == 0 {
		return rows
	}
	out := make([]session.AttentionItem, 0, len(rows))
	for _, s := range rows {
		if !deletedID(ids, s.Source.ID) {
			out = append(out, s)
		}
	}
	return out
}
func deletedID(ids []string, id string) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}

// A deletion invalidates old creation authority. An unrelated receipt may still
// open only when a newer scoped discovery already confirms that exact live Run.
func (m *Model) deletionReceiptCurrent(epoch uint64, target session.Session) bool {
	if epoch == m.deletionEpoch {
		return true
	}
	for _, live := range m.sessions {
		if sameRun(live, target) && live.BackendID == target.BackendID && live.Command == target.Command && live.TerminalState == session.TerminalAvailable && live.PaneExit == nil {
			return true
		}
	}
	return false
}
