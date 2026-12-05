package ui

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func ownedWorkspaceScreen(t *testing.T) (terminal.Screen, *wirev2.ViewBudget) {
	t.Helper()
	b := new(wirev2.ViewBudget)
	s := wirev2.ViewScope{Binding: [16]byte{1}, BackendEpoch: [16]byte{2}, PaneEpoch: [16]byte{3}, Session: "owned"}
	data := []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint","binding":"%x","backend_epoch":"%x","pane_epoch":"%x","session_name":"owned","pane_id":0,"view_epoch":1,"seq":1,"base_seq":0,"cols":4,"rows":1,"cursor_row":0,"cursor_col":0,"hide_cursor":false,"cursor_shape":255,"alternate_screen":false,"wants_mouse":false,"copy_mode":false,"scroll_offset":0,"rows_v2":[{"runs":[{"text":"test","fg":"default","bg":"default","flags":0,"width":4}]}]}`, s.Binding, s.BackendEpoch, s.PaneEpoch))
	v, e := wirev2.DecodeView(data, s, b)
	if e != nil {
		t.Fatal(e)
	}
	screen, e := terminal.ProjectV2Screen(v)
	v.Release()
	if e != nil {
		t.Fatal(e)
	}
	return screen, b
}
func TestWorkspaceStaleFrameReturnsItsOwnedScreenBudget(t *testing.T) {
	f := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}
	h := newWorkspaceHarness(t, f)
	h.until(func() bool { return h.m.workspace.conn != nil })
	s, b := ownedWorkspaceScreen(t)
	h.m.Update(workspaceFrame{generation: h.m.workspace.generation - 1, screen: s})
	if b.Used() != 0 {
		t.Fatal("stale frame retained budget", b.Used())
	}
}

func TestWorkspaceReplacementAndCacheOwnTheirScreenStorage(t *testing.T) {
	f := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}
	h := newWorkspaceHarness(t, f)
	h.until(func() bool { return h.m.workspace.conn != nil })
	w := h.m.workspace
	s, b := ownedWorkspaceScreen(t)
	w.screen = s
	h.m.Update(workspaceFrame{generation: w.generation, screen: terminal.Screen{Width: 4, Height: 1}})
	if b.Used() != 0 {
		t.Fatal("replaced screen retained budget", b.Used())
	}
	s, b = ownedWorkspaceScreen(t)
	w.screen = s
	w.rememberScreen()
	w.screen.Release()
	if len(w.snapshots) != 1 || b.Used() == 0 {
		t.Fatal("cache has no independently paid owner", b.Used())
	}
	cached := w.lastScreen()
	if cached.Rows[0].Runs[0].Text != "test" {
		t.Fatal("cache lost visible content")
	}
	cached.Release()
	w.closeViews()
	if b.Used() != 0 {
		t.Fatal("closed workspace retained cache budget", b.Used())
	}
}

type targetAwareConnection struct {
	terminal.Connection
	target                  terminal.ViewTarget
	bound, applied, revoked bool
}

func (c *targetAwareConnection) BindViewTarget(v terminal.ViewTarget) error {
	c.target = v
	c.bound = true
	return nil
}
func (c *targetAwareConnection) ApplyViewTarget(_ terminal.Screen, v terminal.ViewTarget) error {
	if !c.bound || c.revoked || v != c.target {
		return fmt.Errorf("wrong local target")
	}
	c.applied = true
	return nil
}
func (c *targetAwareConnection) RevokeViewTarget() { c.revoked = true }

type targetAwareService struct {
	*workspaceFixture
	last *targetAwareConnection
}

func (s *targetAwareService) OpenTerminal(ctx context.Context, v session.Session, w, h int) (terminal.Connection, error) {
	c, e := s.workspaceFixture.OpenTerminal(ctx, v, w, h)
	if e != nil {
		return nil, e
	}
	s.last = &targetAwareConnection{Connection: c}
	return s.last, nil
}
func TestWorkspaceBindsOriginalRunAndRevokesBeforeDeletedViewCleanup(t *testing.T) {
	s := &targetAwareService{workspaceFixture: &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}}
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil })
	c := s.last
	if !c.bound || !c.applied || c.target.SessionID != "first" || c.target.RunID != string(h.m.workspace.streamSource.RunID) || c.target.Generation != h.m.workspace.generation {
		t.Fatal("UI did not bind/apply original target", c.target)
	}
	h.m.forgetDeletedSessions([]string{"first"})
	if !c.revoked {
		t.Fatal("deleted connection retained local target authority")
	}
}

func TestKnownInputRefusalDoesNotBecomeUnsupportedKeyOrDisconnect(t *testing.T) {
	m := &Model{}
	if m.failWorkspaceInput(terminal.ErrInputNotSent) {
		t.Fatal("known refusal disconnected view")
	}
	if strings.Contains(m.status, "Key combination unsupported") {
		t.Fatal("mode/capacity refusal was mislabeled as keyboard encoding failure")
	}
}
