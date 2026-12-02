package ui

import (
	"context"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/keybindings"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestWorkspaceKeyboardPunctuationWire(t *testing.T) {
	s := &keyboardWireService{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}, lines: make(chan string, 8)}
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil && h.m.workspace.pending == 0 })
	h.send(tea.KeyPressMsg{Code: '/', Mod: tea.ModCtrl})
	if strings.Contains(h.m.status, "unsupported") {
		t.Fatal("Ctrl+/ was rejected before reaching the terminal:", h.m.status)
	}
	select {
	case line := <-s.lines:
		if line != "send-keys -t %7 C-/\n" {
			t.Fatalf("wire=%q", line)
		}
	case <-time.After(time.Second):
		t.Fatal("no terminal input")
	}
}

func TestWorkspaceKeyboardModeAndBindingIsolation(t *testing.T) {
	s := &keyboardWireService{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}, lines: make(chan string, 32)}
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil && h.m.workspace.pending == 0 })
	// Same key in either observed copy state uses the same mode-aware named
	// request. The backend decides its *current* mode when processing it.
	for _, copyMode := range []bool{false, true} {
		h.m.workspace.screen.CopyMode = copyMode
		h.send(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
		h.until(func() bool { return h.m.workspace.pending == 0 })
		if got := <-s.lines; got != "send-keys -t %7 C-c\n" {
			t.Fatal(got)
		}
	}
	h.m.workspace.bindings = keybindings.Map{Overrides: map[string]string{"workspace.toggle_sidebar": "ctrl+c"}}
	h.send(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	h.until(func() bool { return !h.m.workspace.busy && h.m.workspace.conn != nil && h.m.workspace.pending == 0 })
	if h.m.closed {
		t.Fatal("binding unexpectedly quit")
	}
	if len(s.lines) != 0 {
		t.Fatal("consumed binding also reached terminal")
	}
	h.m.workspace.bindings = keybindings.Map{}
	h.send(tea.KeyReleaseMsg{Code: 'c', Mod: tea.ModCtrl})
	h.send(tea.KeyPressMsg{Code: 'a', Text: "a", Mod: tea.ModSuper})
	if !strings.Contains(h.m.status, "unsupported") || len(s.lines) != 0 || h.m.workspace.err != nil {
		t.Fatal("lossy modifier rejection failed", h.m.status)
	}
	// Management focus and help must consume keys rather than turn a release
	// or a modal-close operation into a terminal press.
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.send(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	h.send(tea.KeyPressMsg{Code: tea.KeyTab})
	h.send(tea.KeyPressMsg{Code: '?', Text: "?"})
	h.until(func() bool { return h.m.help })
	h.send(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	h.until(func() bool { return !h.m.help })
	if len(s.lines) != 0 || h.m.closed {
		t.Fatal("modal/management input leaked")
	}
}

func TestWorkspaceKeyboardRetainsHostFieldsInConnectingBuffer(t *testing.T) {
	h, _ := attentionUIFixture(t)
	w := h.m.workspace
	w.busy = true
	key := tea.KeyPressMsg{Code: 'b', ShiftedCode: 'B', BaseCode: 'q', Mod: tea.ModAlt | tea.ModShift | tea.ModCapsLock, IsRepeat: true}
	h.send(key)
	if len(w.buffered) != 1 {
		t.Fatal("host event wasn't buffered", h.m.status)
	}
	e := w.buffered[0].key
	if e.Identity != terminal.IdentityCharacter || e.SourceCode != 'b' || e.Location != terminal.LocationStandard || e.Key != "b" || e.ShiftedCode != 'B' || e.BaseCode != 'q' || e.Phase != terminal.KeyRepeat || e.Mod != terminal.KeyAlt|terminal.KeyShift|terminal.KeyCapsLock {
		t.Fatalf("host information discarded before adapter: %+v", e)
	}
	for range workspaceInputCapacity {
		h.send(key)
	}
	if len(w.buffered) != workspaceInputCapacity || !strings.Contains(h.m.status, "buffer full") {
		t.Fatal("unbounded key buffer", len(w.buffered), h.m.status)
	}
	w.busy = false
	w.buffered = nil
}

func TestWorkspaceKeyboardShiftControlUsesSingleKeyHandler(t *testing.T) {
	s := &keyboardWireService{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}, lines: make(chan string, 8)}
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil && h.m.workspace.pending == 0 })
	h.send(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl | tea.ModShift})
	select {
	case got := <-s.lines:
		if got != "send-key -t %7 C-S-c\n" {
			t.Fatalf("Ctrl+Shift+C must not use the fixed generic Ctrl arm (which emits Ctrl+S): %q", got)
		}
	case <-time.After(time.Second):
		t.Fatal("missing single key command")
	}
	if strings.Contains(h.m.status, "unsupported") {
		t.Fatal(h.m.status)
	}
}

type keyCaptureService struct {
	workspaceFixture
	events chan terminal.KeyEvent
}

type keyCaptureConnection struct {
	terminal.Connection
	events chan terminal.KeyEvent
}

func (c *keyCaptureConnection) SendKeyEvent(ctx context.Context, e terminal.KeyEvent) error {
	c.events <- e
	return c.Connection.SendKeyEvent(ctx, e)
}

func (s *keyCaptureService) OpenTerminal(ctx context.Context, v session.Session, w, h int) (terminal.Connection, error) {
	c, err := s.workspaceFixture.OpenTerminal(ctx, v, w, h)
	if err != nil {
		return nil, err
	}
	return &keyCaptureConnection{Connection: c, events: s.events}, nil
}

func TestWorkspaceKeyboardRetainsObservedFieldsThroughFIFO(t *testing.T) {
	s := &keyCaptureService{workspaceFixture: workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}, events: make(chan terminal.KeyEvent, 8)}
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	h.send(tea.KeyPressMsg{Code: '1', Text: "!", ShiftedCode: '!', BaseCode: '1', Mod: tea.ModShift | tea.ModCapsLock, IsRepeat: true})
	select {
	case got := <-s.events:
		want := terminal.KeyEvent{Identity: terminal.IdentityCharacter, SourceCode: '1', Key: "1", Text: "!", ShiftedCode: '!', BaseCode: '1', Mod: terminal.KeyShift | terminal.KeyCapsLock, Phase: terminal.KeyRepeat}
		if got != want {
			t.Fatalf("FIFO lost observed key fields: %+v want %+v", got, want)
		}
	case <-time.After(time.Second):
		t.Fatal("event did not reach terminal boundary")
	}
	h.until(func() bool { return h.m.workspace.pending == 0 })
	h.send(tea.KeyPressMsg{Code: 'q', Text: "q", Mod: tea.ModSuper})
	if !strings.Contains(h.m.status, "unsupported") || len(s.events) != 0 || h.m.workspace.err != nil {
		t.Fatal("unsupported modifier leaked text or disconnected the original Run")
	}
}
