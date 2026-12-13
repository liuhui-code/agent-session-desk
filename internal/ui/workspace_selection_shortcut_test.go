package ui

import (
	tea "charm.land/bubbletea/v2"
	"strings"
	"testing"
)

func TestSelectionCtrlCAlwaysReachesNativeSelectionEngine(t *testing.T) {
	h, s := newDirectDragHarness(t)
	g := h.m.workspaceGeometry()
	h.send(tea.MouseClickMsg{X: g.x + 3, Y: g.y + 2, Button: tea.MouseLeft})
	h.send(tea.MouseMotionMsg{X: g.x + 8, Y: g.y + 2, Button: tea.MouseLeft})
	h.send(tea.MouseReleaseMsg{X: g.x + 8, Y: g.y + 2, Button: tea.MouseLeft})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	for _, repeat := range []bool{false, true, false} {
		h.send(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl, IsRepeat: repeat})
	}
	h.until(func() bool { return h.m.workspace.pending == 0 })
	if got := directDragWrites(s, "first"); strings.Count(got, "key:C-c") != 3 {
		t.Fatal("copy key was swallowed instead of native selection copy", got)
	}
}
