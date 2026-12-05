package ui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"testing"
)

func TestWorkspaceSemanticWheelKeepsModifiersOrderAndDeletedRunBoundary(t *testing.T) {
	s := &uiV2Service{wheel: true, workspaceFixture: &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}, t: t, budgets: make(map[string]*wirev2.ViewBudget)}
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	g := h.m.workspaceGeometry()
	old := h.m.workspace.conn
	h.send(tea.MouseWheelMsg{X: g.x + 2, Y: g.y, Button: tea.MouseWheelUp, Mod: tea.ModCtrl | tea.ModAlt | tea.ModShift})
	h.send(tea.MouseWheelMsg{X: g.x + 2, Y: g.y, Button: tea.MouseWheelDown})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	s.mu.Lock()
	seen := append([]uiV2Input(nil), s.seen...)
	mods := append([]uint8(nil), s.wheelModifiers...)
	budget := s.budgets["first-run"]
	s.mu.Unlock()
	if h.m.workspace.err != nil || len(seen) != 2 || seen[0].operation != "wheel" || seen[1].operation != "wheel" || len(mods) != 2 || mods[0] != 7 || mods[1] != 0 {
		t.Fatal("UI lost wheel intent or native receipt", seen, mods, h.m.workspace.err)
	}
	h.m.forgetDeletedSessions([]string{"first"})
	if old.(terminal.WheelConnection).Wheel(context.Background(), 2, 0, true, 0) == nil {
		t.Fatal("deleted Run kept wheel route")
	}
	h.run(h.m.activateWorkspaceNow(0))
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	h.until(func() bool { return budget.Used() == 0 })
}
