package ui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"testing"
)

func TestAltNavigationSkipsRetainedNoninteractiveViews(t *testing.T) {
	rows := sampleSessions()
	c := rows[0]
	c.ID = "third"
	c.RunID = "third-run"
	c.BackendID = "third-backend"
	c.Title = "Third"
	rows = append(rows, c)
	service := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return rows, nil }}}
	h := newWorkspaceHarness(t, service)
	h.until(func() bool { return h.m.workspace.conn != nil && h.m.workspace.pending == 0 })
	// A retained view can outlive its list row; it must not steal a shortcut
	// position from the remaining interactive Sessions or be implicitly reopened.
	h.send(sessionsMsg{generation: h.m.listGeneration, sessions: []session.Session{rows[0], rows[2]}})
	h.send(tea.KeyPressMsg{Code: '2', Mod: tea.ModAlt})
	if h.m.workspace.tabs[h.m.workspace.active].session.ID == rows[1].ID {
		t.Fatal("Alt+2 reactivated retained noninteractive Session")
	}
	h.until(func() bool { return !h.m.workspace.busy && h.m.workspace.conn != nil && h.m.workspace.pending == 0 })
	if h.m.workspace.tabs[h.m.workspace.active].session.ID != c.ID {
		t.Fatal("Alt+2 did not use second interactive position")
	}
	for _, key := range []rune{'j', 'k', '1', '2', '3', 'p'} {
		h.send(tea.KeyPressMsg{Code: key, Mod: tea.ModAlt})
		h.until(func() bool { return !h.m.workspace.busy && h.m.workspace.conn != nil && h.m.workspace.pending == 0 })
		if h.m.workspace.tabs[h.m.workspace.active].session.ID == rows[1].ID {
			t.Fatalf("Alt+%c reached retained noninteractive Session", key)
		}
	}
}
