package ui

import (
	tea "charm.land/bubbletea/v2"
	"testing"
)

type negotiatedCopyStream struct {
	*workspaceStream
	copyReady, programReady bool
}

func (s negotiatedCopyStream) CopyPointerAvailable() bool  { return s.copyReady }
func (s negotiatedCopyStream) ProgramMouseAvailable() bool { return s.programReady }

func TestCopyPointerStaticInterfaceDoesNotGrantOldRuntimeCapability(t *testing.T) {
	h, _ := newCopyPointerHarness(t)
	stream := h.m.workspace.conn.(*workspaceStream)
	h.m.workspace.conn = negotiatedCopyStream{workspaceStream: stream}
	if h.m.copyPointerReady() {
		t.Fatal("static Pointer interface bypassed negotiation")
	}
	g := h.m.workspaceGeometry()
	if _, handled := h.m.startCopyPointer(tea.MouseClickMsg{X: g.x, Y: g.y, Button: tea.MouseLeft}); handled {
		t.Fatal("unavailable pointer claimed a press")
	}
}

func TestNegotiatedCopyPointerNeverGrantsLegacyProgramFallback(t *testing.T) {
	h, _ := newCopyPointerHarness(t)
	stream := h.m.workspace.conn.(*workspaceStream)
	h.m.workspace.conn = negotiatedCopyStream{workspaceStream: stream, copyReady: true}
	h.m.workspace.screen.CopyMode = false
	h.m.workspace.screen.WantsMouse = true
	if h.m.programPointerReady() {
		t.Fatal("copy-only Pointer interface granted program mouse fallback")
	}
}
