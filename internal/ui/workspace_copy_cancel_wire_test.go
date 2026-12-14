package ui

import (
	"context"
	"io"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func copyCancelWireHarness(t *testing.T) (*workspaceHarness, *uiV2Service) {
	s := &uiV2Service{copy: true, copyPointer: true, subscribeOnly: true, workspaceFixture: &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}, t: t, budgets: make(map[string]*wirev2.ViewBudget)}
	h := newWorkspaceHarnessObserved(t, s, func(m *Model) { m.ObserveHostOutput(io.Discard) })
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.screen.CopyMode })
	return h, s
}
func TestWorkspaceCopyCancelUsesOriginalWireWithoutSyntheticRelease(t *testing.T) {
	for _, action := range []string{"no-button", "modified", "management-key", "paste", "resize"} {
		t.Run(action, func(t *testing.T) {
			h, s := copyCancelWireHarness(t)
			g := h.m.workspaceGeometry()
			h.send(tea.MouseClickMsg{X: g.x, Y: g.y, Button: tea.MouseLeft})
			h.until(func() bool { return h.m.workspace.pending == 0 })
			switch action {
			case "no-button":
				h.send(tea.MouseMotionMsg{X: g.x + 2, Y: g.y, Button: tea.MouseNone})
			case "modified":
				h.send(tea.MouseMotionMsg{X: g.x + 2, Y: g.y, Button: tea.MouseLeft, Mod: tea.ModAlt})
			case "management-key":
				h.send(tea.KeyPressMsg{Code: tea.KeyF6})
			case "paste":
				h.send(tea.PasteMsg{Content: "public"})
			case "resize":
				h.send(tea.WindowSizeMsg{Width: 94, Height: 25})
			}
			h.send(tea.MouseReleaseMsg{X: g.x + 2, Y: g.y, Button: tea.MouseLeft})
			h.until(func() bool { return h.m.workspace.pending == 0 })
			s.mu.Lock()
			seen := append([]uiV2Input(nil), s.seen...)
			s.mu.Unlock()
			if len(seen) < 2 || seen[0].operation != "copy:pointer-down" || seen[1].operation != "copy:pointer-cancel" {
				t.Fatal("original gesture not explicitly retired", seen)
			}
			for _, v := range seen {
				if v.operation == "copy:pointer-up" || v.run != "first-run" {
					t.Fatal("cancel synthesized release or changed Run", seen)
				}
			}
			if h.m.workspace.err != nil {
				t.Fatal(h.m.workspace.err)
			}
		})
	}
}

func TestWorkspaceCopyCancelDrainsQueuedMotionBeforeRunSwitch(t *testing.T) {
	h, s := copyCancelWireHarness(t)
	gate := make(chan struct{})
	started := make(chan struct{}, 1)
	// The fixture reads these once on the original peer, before this first input.
	// Set before its Go writer can send a pointer; guard peer reads below.
	s.mu.Lock()
	s.inputGate = gate
	s.inputStarted = started
	s.mu.Unlock()
	g := h.m.workspaceGeometry()
	h.send(tea.MouseClickMsg{X: g.x, Y: g.y, Button: tea.MouseLeft})
	select {
	case <-started:
	case <-time.After(time.Second):
		close(gate)
		t.Fatal("original press did not enter fixture")
	}
	h.send(tea.MouseMotionMsg{X: g.x + 3, Y: g.y, Button: tea.MouseLeft})
	h.send(tea.KeyPressMsg{Code: tea.KeyPgDown, Mod: tea.ModCtrl})
	h.send(tea.MouseReleaseMsg{X: g.x + 3, Y: g.y, Button: tea.MouseLeft})
	h.send(tea.KeyPressMsg{Code: 'z', Text: "z"})
	close(gate)
	h.until(func() bool {
		return h.m.workspace.active == 1 && h.m.workspace.conn != nil && h.m.workspace.pending == 0
	})
	s.mu.Lock()
	seen := append([]uiV2Input(nil), s.seen...)
	budget := s.budgets["first-run"]
	s.mu.Unlock()
	want := []uiV2Input{{"first-run", "copy:pointer-down", ""}, {"first-run", "copy:pointer-drag", ""}, {"first-run", "copy:pointer-cancel", ""}, {"second-run", "copy:text", "z"}}
	if len(seen) != len(want) {
		t.Fatal("old input lost or replayed on switch", seen)
	}
	for i := range want {
		if seen[i] != want[i] {
			t.Fatal("original FIFO or independent new input changed", seen)
		}
	}
	if h.m.workspace.err != nil {
		t.Fatal(h.m.workspace.err)
	}
	if len(h.m.workspace.warm) != 1 || budget.Used() == 0 {
		t.Fatal("drained original client was not retained")
	}
	h.m.Close()
	h.until(func() bool { return budget.Used() == 0 })
}
