package ui

import (
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type suspendedDocumentConnection struct{ terminal.Connection }

func (*suspendedDocumentConnection) FrameSynchronized(terminal.FrameIdentity) bool { return false }

func TestSyncingFrameCannotAuthorizeDocumentClick(t *testing.T) {
	h, s, opened := documentHarness(t, nil)
	h.m.workspace.conn = &suspendedDocumentConnection{h.m.workspace.conn}
	g := h.m.workspaceGeometry()
	cmd, hit := h.m.startDocumentClick(tea.MouseClickMsg{X: g.x + 6, Y: g.y, Button: tea.MouseLeft, Mod: tea.ModCtrl})
	if cmd != nil || hit || opened.Load() != 0 {
		t.Fatal("stale frame authorized external opening")
	}
	s.docMu.Lock()
	defer s.docMu.Unlock()
	if len(s.refs) != 0 {
		t.Fatal("stale frame reached resolver")
	}
}

func TestSyncingFrameCannotCreateOrClearInferredForm(t *testing.T) {
	h, _ := attentionUIFixture(t)
	w := h.m.workspace
	original := w.conn
	w.conn = &suspendedDocumentConnection{original}
	w.screen = syntheticConfirmation()
	now := time.Now()
	h.m.pollForms(now)
	h.m.pollForms(now.Add(2 * time.Second))
	if len(h.m.attention.forms.Items(h.m.sessions)) != 0 {
		t.Fatal("stale frame created form")
	}
	w.conn = original
	h.m.pollForms(now.Add(3 * time.Second))
	h.m.pollForms(now.Add(5 * time.Second))
	if len(h.m.attention.forms.Items(h.m.sessions)) != 1 {
		t.Fatal("live form not observed")
	}
	w.conn = &suspendedDocumentConnection{original}
	w.screen = terminal.Screen{Width: 100, Height: 24}
	h.m.pollForms(now.Add(6 * time.Second))
	h.m.pollForms(now.Add(8 * time.Second))
	if len(h.m.attention.forms.Items(h.m.sessions)) != 1 {
		t.Fatal("uncertain frame resolved existing form")
	}
}

func documentEpochScreen(t *testing.T, epoch uint64) terminal.Screen {
	t.Helper()
	scope := wirev2.ViewScope{Binding: [16]byte{1}, BackendEpoch: [16]byte{2}, PaneEpoch: [16]byte{3}, Session: "owned", PaneID: 0}
	data := []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint","binding":"%x","backend_epoch":"%x","pane_epoch":"%x","session_name":"owned","pane_id":0,"view_epoch":%d,"seq":%d,"base_seq":0,"cols":100,"rows":1,"cursor_row":0,"cursor_col":0,"hide_cursor":true,"cursor_shape":255,"alternate_screen":false,"wants_mouse":false,"copy_mode":false,"scroll_offset":0,"rows_v2":[{"runs":[{"text":"docs/plan.md","fg":"default","bg":"default","flags":0,"width":12}]}]}`, scope.Binding, scope.BackendEpoch, scope.PaneEpoch, epoch, epoch))
	v, e := wirev2.DecodeView(data, scope, new(wirev2.ViewBudget))
	if e != nil {
		t.Fatal(e)
	}
	defer v.Release()
	s, e := terminal.ProjectV2Screen(v)
	if e != nil {
		t.Fatal(e)
	}
	return s
}

func TestRecoveredEpochCannotOpenPreviouslyResolvedDocument(t *testing.T) {
	h, _, opened := documentHarness(t, nil)
	h.m.workspace.screen.Release()
	h.m.workspace.screen = documentEpochScreen(t, 1)
	g := h.m.workspaceGeometry()
	cmd, hit := h.m.startDocumentClick(tea.MouseClickMsg{X: g.x + 6, Y: g.y, Button: tea.MouseLeft, Mod: tea.ModCtrl})
	if !hit || cmd == nil {
		t.Fatal("initial live link unavailable")
	}
	result := cmd()
	h.m.workspace.screen.Release()
	h.m.workspace.screen = documentEpochScreen(t, 2)
	next, handled := h.m.documentEvent(result)
	if !handled || next != nil || opened.Load() != 0 {
		t.Fatal("old epoch resolver authorized opening")
	}
}

func (*suspendedDocumentConnection) Synchronizing() bool { return true }
func TestRecoveryProjectsSyncWithoutInventingFailedConnection(t *testing.T) {
	h, _, _ := documentHarness(t, nil)
	w := h.m.workspace
	w.conn = &suspendedDocumentConnection{w.conn}
	snapshot := h.m.attentionSnapshotAt(time.Now())
	if snapshot.Stream.Health != session.StreamSynchronizing {
		t.Fatal("recovery not projected separately")
	}
	w.screen.Cursor = terminal.Cursor{Visible: true}
	if h.m.workspaceCursor() != nil {
		t.Fatal("old frame still advertises input cursor")
	}
}

func TestSyncingViewRejectsNewInputButRetainsReleaseAdmission(t *testing.T) {
	h, _, _ := documentHarness(t, nil)
	w := h.m.workspace
	w.conn = &suspendedDocumentConnection{w.conn}
	before := w.pending
	for _, action := range []workspaceInput{{kind: "text", text: "x"}, {kind: "key-event", key: terminal.KeyEvent{Text: "x"}}, {kind: "paste", text: "public"}, {kind: "clipboard-paste"}, {kind: "program-mouse", text: "down", button: "left"}, {kind: "program-mouse", text: "drag", button: "left"}, {kind: "scroll", x: 0, y: 1}} {
		cmd, accepted := h.m.queueWorkspaceInput(action)
		if cmd != nil || accepted || w.pending != before {
			t.Fatal("sync view accepted new input", action.kind)
		}
	}
	cmd, accepted := h.m.queueWorkspaceInput(workspaceInput{kind: "copy-cancel"})
	if cmd == nil || accepted || w.pending != before+1 {
		t.Fatal("original owner cancellation lost admission")
	}
	h.run(cmd)
	h.until(func() bool { return w.pending == before })
}
func TestSyncingCopyMotionCannotReplacePreviouslyAcceptedPosition(t *testing.T) {
	h, _, _ := documentHarness(t, nil)
	w := h.m.workspace
	w.conn = &suspendedDocumentConnection{w.conn}
	op := &workspaceCopyPointer{width: 100, height: 24, geometry: workspaceGeometry{width: 100, height: 24}}
	slot := &copyMotionSlot{gesture: op, x: 2, y: 2}
	w.copyPointer, w.copyMotion = op, slot
	cmd, accepted, reserved := h.m.writeCopyMotion(workspaceInput{kind: "pointer", text: "drag", x: 3, y: 3})
	if cmd != nil || accepted || !reserved || slot.x != 2 || slot.y != 2 {
		t.Fatal("unauthorized sync move replaced accepted position")
	}
	w.copyPointer, w.copyMotion = nil, nil
}
