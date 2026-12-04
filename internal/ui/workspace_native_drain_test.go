package ui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type workspaceDrainProbe struct {
	armed        atomic.Bool
	entered      chan struct{}
	enterOnce    sync.Once
	release      chan struct{}
	once         sync.Once
	err          error
	ignoreCancel bool
}

func (p *workspaceDrainProbe) unblock() { p.once.Do(func() { close(p.release) }) }
func (p *workspaceDrainProbe) drain(ctx context.Context) error {
	if !p.armed.Load() {
		return nil
	}
	p.enterOnce.Do(func() { close(p.entered) })
	if p.ignoreCancel {
		<-p.release
		return p.err
	}
	select {
	case <-p.release:
		return p.err
	case <-ctx.Done():
		return ctx.Err()
	}
}

type workspaceDrainingConnection struct {
	terminal.Connection
	probe *workspaceDrainProbe
}

func (c *workspaceDrainingConnection) DrainInputs(ctx context.Context) error {
	return c.probe.drain(ctx)
}

type workspaceDrainingFixture struct {
	*workspaceFixture
	probe *workspaceDrainProbe
}

func (s *workspaceDrainingFixture) OpenTerminal(ctx context.Context, v session.Session, w, h int) (terminal.Connection, error) {
	c, e := s.workspaceFixture.OpenTerminal(ctx, v, w, h)
	if e != nil || v.ID != "first" {
		return c, e
	}
	return &workspaceDrainingConnection{c, s.probe}, nil
}
func newWorkspaceDrainHarness(t *testing.T, err error, ignore bool) (*workspaceHarness, *workspaceDrainingFixture) {
	t.Helper()
	p := &workspaceDrainProbe{release: make(chan struct{}), entered: make(chan struct{}), err: err, ignoreCancel: ignore}
	s := &workspaceDrainingFixture{workspaceFixture: &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}, probe: p}
	h := newWorkspaceHarness(t, s)
	t.Cleanup(p.unblock)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.pending == 0 })
	p.armed.Store(true)
	return h, s
}
func awaitWorkspaceDrain(t *testing.T, h *workspaceHarness, p *workspaceDrainProbe) {
	t.Helper()
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	for {
		select {
		case <-p.entered:
			return
		case msg := <-h.messages:
			h.send(msg)
		case <-timer.C:
			t.Fatal("native drain capability was not called before UI input receipt")
		}
	}
}
func TestWorkspaceNativeDrainKeepsOriginalViewUntilInputFinal(t *testing.T) {
	h, s := newWorkspaceDrainHarness(t, nil, false)
	h.send(tea.KeyPressMsg{Code: 'x', Text: "x"})
	awaitWorkspaceDrain(t, h, s.probe)
	w := h.m.workspace
	if w.pending != 1 || !strings.Contains(directDragWrites(s.workspaceFixture, "first"), "text:x") {
		t.Fatal("fixture did not return from original send before native completion")
	}
	h.send(tea.KeyPressMsg{Code: 'j', Mod: tea.ModAlt})
	h.send(tea.KeyPressMsg{Code: 'z', Text: "z"})
	if w.transition != workspaceSwitch || w.active != 0 || len(w.buffered) != 1 {
		t.Fatal("pending native completion did not hold original target and next-view input")
	}
	old := s.streams["first"]
	select {
	case <-old.closed:
		t.Fatal("view closed before native drain")
	default:
	}
	s.probe.unblock()
	h.until(func() bool { return w.active == 1 && w.conn != nil && !w.busy && w.pending == 0 })
	if strings.Contains(directDragWrites(s.workspaceFixture, "first"), "text:z") || !strings.Contains(directDragWrites(s.workspaceFixture, "second"), "text:z") {
		t.Fatal("buffered input crossed original Session/Run boundary")
	}
}

func TestWorkspaceNativeDrainFailureCannotBecomeRecoverableOrSwitchTargets(t *testing.T) {
	const private = "private drain fixture details"
	h, s := newWorkspaceDrainHarness(t, fmt.Errorf("%s: %w", private, terminal.ErrUnsupportedKey), false)
	h.send(tea.KeyPressMsg{Code: 'x', Text: "x"})
	awaitWorkspaceDrain(t, h, s.probe)
	h.send(tea.KeyPressMsg{Code: 'j', Mod: tea.ModAlt})
	h.send(tea.KeyPressMsg{Code: 'z', Text: "z"})
	s.probe.unblock()
	h.until(func() bool { return h.m.workspace.err != nil || h.m.workspace.active == 1 })
	w := h.m.workspace
	if w.err == nil || w.active != 0 || w.conn != nil || len(w.buffered) != 0 || recoverableInputError(w.err) {
		t.Fatal("native completion uncertainty was treated as a harmless unsupported key and switched targets")
	}
	if !errors.Is(w.err, terminal.ErrUnsupportedKey) {
		t.Fatal("native completion cause lost typed classification")
	}
	if strings.Contains(fmt.Sprintf("%v %#v %q", w.err, w.err, w.err), private) {
		t.Fatal("native drain diagnostic exposed private cause text")
	}
	if strings.Contains(directDragWrites(s.workspaceFixture, "first"), "text:z") || directDragWrites(s.workspaceFixture, "second") != "" {
		t.Fatal("uncertain input or buffered target was replayed")
	}
}

func TestWorkspaceNavigationStopsNewPasteBeforeOriginalPendingInputFinishes(t *testing.T) {
	s := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.pending == 0 })
	gate := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(gate) }) }
	defer release()
	old := s.streams["first"]
	old.mu.Lock()
	old.gate = gate
	old.mu.Unlock()
	h.send(tea.KeyPressMsg{Code: 'x', Text: "x"})
	h.run(h.m.navigateWorkspace(workspaceHelp))
	h.send(tea.PasteMsg{Content: "late paste"})
	if h.m.workspace.pending != 1 || len(h.m.workspace.buffered) != 0 {
		t.Fatal("navigation accepted new terminal paste after its drain boundary")
	}
	var read atomic.Bool
	h.run(h.m.workspaceWrite(workspaceInput{kind: "clipboard-paste", clipboard: func(context.Context) (string, error) { read.Store(true); return "late clipboard", nil }}))
	if h.m.workspace.pending != 1 || read.Load() {
		t.Fatal("navigation read or admitted a new clipboard paste")
	}
	release()
	h.until(func() bool { return h.m.help && h.m.workspace.conn == nil })
	if read.Load() || strings.Contains(directDragWrites(s, "first"), "paste:") || !strings.Contains(directDragWrites(s, "first"), "text:x") {
		t.Fatal("rejected navigation paste was replayed or original input lost")
	}
}
