package ui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func TestDisconnectedWorkspaceCtrlCDoesNotQuitOrReplay(t *testing.T) {
	for _, inputFailure := range []bool{false, true} {
		name := "stream"
		if inputFailure {
			name = "input"
		}
		t.Run(name, func(t *testing.T) {
			service := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}
			h := newWorkspaceHarness(t, service)
			h.until(func() bool { return h.m.workspace.conn != nil && h.m.workspace.pending == 0 })
			w := h.m.workspace
			tab, generation := w.tabs[w.active], w.generation
			service.mu.Lock()
			stream := service.streams["first"]
			service.mu.Unlock()
			stream.mu.Lock()
			before := len(stream.writes)
			stream.mu.Unlock()
			failure := errors.New("native input outcome unknown")
			if inputFailure {
				h.send(workspaceInputDone{generation: generation, err: failure})
			} else {
				h.send(workspaceFrame{generation: generation, err: failure})
			}
			for n := 0; n < 30; n++ {
				h.send(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl, IsRepeat: n > 0})
			}
			if h.m.closed || w.transition == workspaceQuit {
				t.Fatal("Ctrl+C on disconnected terminal quit the manager")
			}
			if w.conn != nil || w.err != failure || w.focused || w.tabs[w.active] != tab || w.generation != generation+1 {
				t.Fatal("Ctrl+C changed failed view authority or identity")
			}
			stream.mu.Lock()
			after := len(stream.writes)
			stream.mu.Unlock()
			if after != before || len(w.buffered) != 0 {
				t.Fatal("Ctrl+C wrote/replayed input to failed terminal")
			}
			if !strings.Contains(h.m.View().Content, "disconnected") {
				t.Fatal("failed view must show why terminal input is unavailable")
			}
			h.send(tea.KeyPressMsg{Code: 'q', Text: "q"})
			if !h.m.closed {
				t.Fatal("explicit q no longer quits failed view")
			}
		})
	}
}
