package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestCtrlCAfterMouseSelectionCopiesWithoutInterruptingRun(t *testing.T) {
	h, s := newDirectDragHarness(t)
	g := h.m.workspaceGeometry()
	h.send(tea.MouseClickMsg{X: g.x + 3, Y: g.y + 2, Button: tea.MouseLeft})
	h.send(tea.MouseMotionMsg{X: g.x + 8, Y: g.y + 2, Button: tea.MouseLeft})
	h.send(tea.MouseReleaseMsg{X: g.x + 8, Y: g.y + 2, Button: tea.MouseLeft})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	h.send(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	h.send(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl, IsRepeat: true})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	if got := directDragWrites(s, "first"); strings.Contains(got, "key:C-c") {
		t.Fatal("copy shortcut interrupted original Run", got)
	}
	h.send(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	if got := directDragWrites(s, "first"); strings.Count(got, "key:C-c") != 1 {
		t.Fatal("second distinct CtrlC did not resume ordinary interrupt", got)
	}
}

func TestSelectionCopyShortcutEndsOnNewInputOrTarget(t *testing.T) {
	for _, next := range []string{"paste", "click", "navigation"} {
		t.Run(next, func(t *testing.T) {
			h, s := newDirectDragHarness(t)
			g := h.m.workspaceGeometry()
			h.send(tea.MouseClickMsg{X: g.x + 3, Y: g.y + 2, Button: tea.MouseLeft})
			h.send(tea.MouseMotionMsg{X: g.x + 8, Y: g.y + 2, Button: tea.MouseLeft})
			h.send(tea.MouseReleaseMsg{X: g.x + 8, Y: g.y + 2, Button: tea.MouseLeft})
			h.until(func() bool { return h.m.workspace.pending == 0 })
			id := "first"
			switch next {
			case "paste":
				h.send(tea.PasteMsg{Content: "PUBLIC_DRAFT"})
			case "click":
				h.send(tea.MouseClickMsg{X: g.x + 2, Y: g.y + 1, Button: tea.MouseLeft})
				h.send(tea.MouseReleaseMsg{X: g.x + 2, Y: g.y + 1, Button: tea.MouseLeft})
			case "navigation":
				h.send(tea.KeyPressMsg{Code: tea.KeyPgDown, Mod: tea.ModCtrl})
				id = "second"
				h.until(func() bool {
					return h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.tabs[h.m.workspace.active].session.ID == id
				})
			}
			h.send(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
			h.until(func() bool { return h.m.workspace.pending == 0 })
			if got := directDragWrites(s, id); strings.Count(got, "key:C-c") != 1 {
				t.Fatal("stale selection swallowed normal CtrlC", next, got)
			}
		})
	}
}
