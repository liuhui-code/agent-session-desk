package ui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"io"
	"testing"
)

func TestWorkspaceCopyPointerUsesActualGoWireAndRevokesDeletedGesture(t *testing.T) {
	service := &uiV2Service{copy: true, copyPointer: true, subscribeOnly: true, workspaceFixture: &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}, t: t, budgets: make(map[string]*wirev2.ViewBudget)}
	h := newWorkspaceHarnessObserved(t, service, func(m *Model) { m.ObserveHostOutput(io.Discard) })
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.screen.CopyMode })
	g := h.m.workspaceGeometry()
	for _, msg := range []tea.Msg{
		tea.MouseClickMsg{X: g.x, Y: g.y, Button: tea.MouseLeft},
		tea.MouseMotionMsg{X: g.x + 3, Y: g.y, Button: tea.MouseLeft},
		tea.MouseReleaseMsg{X: g.x + 3, Y: g.y, Button: tea.MouseLeft},
	} {
		h.send(msg)
	}
	h.until(func() bool { return h.m.workspace.pending == 0 })
	service.mu.Lock()
	seen := append([]uiV2Input(nil), service.seen...)
	budget := service.budgets["first-run"]
	service.mu.Unlock()
	if len(seen) != 3 || seen[0].operation != "copy:pointer-down" || seen[1].operation != "copy:pointer-drag" || seen[2].operation != "copy:pointer-cancel" {
		t.Fatal("copy gesture escaped finite wire route", seen)
	}
	old := h.m.workspace.conn
	h.send(tea.MouseClickMsg{X: g.x, Y: g.y, Button: tea.MouseLeft})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	h.m.forgetDeletedSessions([]string{"first"})
	if old.SendKey(context.Background(), "Enter") == nil {
		t.Fatal("deleted gesture kept input authority")
	}
	h.run(h.m.activateWorkspaceNow(0))
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	h.until(func() bool { return budget.Used() == 0 })
	service.mu.Lock()
	seen = append([]uiV2Input(nil), service.seen...)
	service.mu.Unlock()
	if len(seen) != 4 || seen[3].run != "first-run" || seen[3].operation != "copy:pointer-down" {
		t.Fatal("deletion synthesized release or replayed old input", seen)
	}
}
