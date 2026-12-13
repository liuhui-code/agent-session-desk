package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type workspaceCopyPointer struct {
	generation              uint64
	geometry                workspaceGeometry
	width, height           int
	anchorX, anchorY        int
	direct, begun, observed bool
}

func (m *Model) copyPointerReady() bool {
	w := m.workspace
	_, capable := w.conn.(terminal.PointerConnection)
	if available, ok := w.conn.(terminal.CopyPointerAvailability); ok {
		capable = capable && available.CopyPointerAvailable()
	}
	return capable && w.focused && !w.busy && w.err == nil && w.transition == workspaceIdle && w.screen.CopyPrompt == nil
}

func (m *Model) startCopyPointer(msg tea.MouseClickMsg) (tea.Cmd, bool) {
	w := m.workspace
	if !m.copyPointerReady() || msg.Mod != 0 || msg.Button != tea.MouseLeft {
		w.copyPointer = nil
		return nil, false
	}
	if !w.screen.CopyMode {
		if _, ok := w.conn.(terminal.CopyDragConnection); !ok || w.screen.WantsMouse {
			w.copyPointer = nil
			return nil, false
		}
	}
	if w.copyPointer != nil {
		return nil, true // A repeated press is not another selection.
	}
	g := m.workspaceGeometry()
	width, height := min(g.width, w.screen.Width), min(g.height, w.screen.Height)
	if msg.X < g.x || msg.X >= g.x+width || msg.Y < g.y || msg.Y >= g.y+height {
		return nil, false
	}
	if m.pauseSynchronizingInput(workspaceInput{kind: "pointer", text: "down"}) {
		return nil, true
	}
	w.copyPointer = &workspaceCopyPointer{generation: w.generation, geometry: g, width: w.screen.Width, height: w.screen.Height, anchorX: msg.X - g.x, anchorY: msg.Y - g.y, direct: !w.screen.CopyMode, observed: w.screen.CopyMode}
	if w.copyPointer.direct {
		return nil, true // A click/jitter alone must not open copy mode.
	}
	return m.writeCopyPointer("down", msg.X, msg.Y), true
}

func (m *Model) copyPointerCurrent() bool {
	w := m.workspace
	op := w.copyPointer
	if op == nil || op.generation != w.generation || op.geometry != m.workspaceGeometry() || op.width != w.screen.Width || op.height != w.screen.Height || !m.copyPointerReady() {
		return false
	}
	if !op.direct {
		return w.screen.CopyMode
	}
	if !op.begun {
		return !w.screen.CopyMode && !w.screen.WantsMouse
	}
	return w.screen.CopyMode || (!op.observed && !w.screen.WantsMouse)
}

func (m *Model) writeCopyPointer(action string, x, y int) tea.Cmd {
	w := m.workspace
	g := w.copyPointer.geometry
	x, y = x-g.x, y-g.y
	if x < -terminal.MaxWidth || x >= terminal.MaxWidth || y < -terminal.MaxHeight || y >= terminal.MaxHeight {
		cancel := m.finishCopyPointer()
		m.status = "Pointer outside terminal bounds; gesture cancelled"
		return cancel
	}
	input := workspaceInput{kind: "pointer", text: action, x: x, y: y}
	if action == "begin" {
		input = workspaceInput{kind: "copy-drag", anchorX: w.copyPointer.anchorX, anchorY: w.copyPointer.anchorY, x: x, y: y}
	}
	cmd, accepted, reserved := m.writeCopyMotion(input)
	if action == "up" && accepted {
		w.selectionShortcut = workspaceSelectionShortcut{generation: w.generation, pending: true}
	}
	if !accepted { // A refused queue write cannot start/continue a drag.
		// Preserve a known hold only when the bounded FIFO reserved its release
		// slot. Edge scroll events are never coalesced; excess work stays refused.
		if action != "drag" || !reserved {
			return tea.Batch(cmd, m.finishCopyPointer())
		}
	}
	return cmd
}

func (m *Model) moveCopyPointer(msg tea.MouseMotionMsg) (tea.Cmd, bool) {
	w := m.workspace
	if w.copyPointer == nil {
		return nil, false
	}
	if !m.copyPointerCurrent() || msg.Mod != 0 || msg.Button != tea.MouseLeft {
		return m.finishCopyPointer(), true
	}
	op := w.copyPointer
	if op.direct && !op.begun {
		if msg.X-op.geometry.x == op.anchorX && msg.Y-op.geometry.y == op.anchorY {
			return nil, true
		}
		cmd := m.writeCopyPointer("begin", msg.X, msg.Y)
		if w.copyPointer == op {
			op.begun = true
		}
		return cmd, true
	}
	return m.writeCopyPointer("drag", msg.X, msg.Y), true
}

func (m *Model) releaseCopyPointer(msg tea.MouseReleaseMsg) (tea.Cmd, bool) {
	w := m.workspace
	if w.copyPointer == nil {
		return nil, false
	}
	defer func() { w.copyPointer = nil }()
	if !m.copyPointerCurrent() || msg.Mod != 0 || (msg.Button != tea.MouseLeft && msg.Button != tea.MouseNone) {
		return m.finishCopyPointer(), true
	}
	if w.copyPointer.direct && !w.copyPointer.begun {
		return nil, true
	}
	return m.writeCopyPointer("up", msg.X, msg.Y), true
}

// Seal motion and enqueue only an explicit original-owner cancellation. Legacy
// pointer connections keep their existing boundary; no fake release is sent.
func (m *Model) finishCopyPointer() tea.Cmd {
	w := m.workspace
	op := w.copyPointer
	if op == nil {
		return nil
	}
	defer func() { w.copyPointer = nil }()
	w.sealCopyMotion()
	if op.generation != w.generation || (op.direct && !op.begun) {
		return nil
	}
	if _, ok := w.conn.(terminal.CopyPointerCancellation); !ok {
		return nil
	}
	return m.workspaceWrite(workspaceInput{kind: "copy-cancel"})
}
