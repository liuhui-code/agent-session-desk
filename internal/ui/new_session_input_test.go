package ui

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/profiles"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func newSessionInputs(s *workspaceStream) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var inputs []string
	for _, v := range s.writes {
		if strings.HasPrefix(v, "key:") || strings.HasPrefix(v, "text:") || strings.HasPrefix(v, "paste:") {
			inputs = append(inputs, v)
		}
	}
	return inputs
}

func createdSessionStream(t *testing.T, h *workspaceHarness, s *attentionFixture) *workspaceStream {
	t.Helper()
	h.until(func() bool {
		w := h.m.workspace
		return h.m.launch == nil && h.m.profiles.dialog == nil && h.m.quickCreate == nil && w.conn != nil && !w.busy && w.pending == 0 && w.tabs[w.active].session.ID == "created-1"
	})
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.streams["created-1"]
}

func beginNewSessionInput(t *testing.T, h *workspaceHarness, entry string) {
	t.Helper()
	h.m.workspace.focused = false
	switch entry {
	case "list-only-model":
		requestListedSession(t, h)
	case "N":
		h.send(tea.KeyPressMsg{Code: 'N', Text: "N"})
	case "P":
		path := filepath.Join(t.TempDir(), "terminal-profiles.toml")
		if err := profiles.Save(path, profiles.Library{Version: 1, Profiles: []profiles.Profile{{ID: "one", Name: "Public preset", Command: "echo FIRST_ONCE"}}}); err != nil {
			t.Fatal(err)
		}
		h.m.profiles.path = path
		h.send(tea.KeyPressMsg{Code: 'P', Text: "P"})
		h.until(func() bool { return h.m.profiles.dialog != nil && h.m.profiles.dialog.ready })
		return
	}
	h.until(func() bool { return h.m.launch != nil })
	h.send(tea.KeyPressMsg{Code: tea.KeyTab})
	h.send(tea.PasteMsg{Content: "echo FIRST_ONCE"})
	h.send(tea.KeyPressMsg{Code: tea.KeyTab})
}

func TestNewSessionConfirmationRepeatDoesNotBecomeTerminalInput(t *testing.T) {
	for _, entry := range []string{"list-only-model", "N", "P"} {
		t.Run(entry, func(t *testing.T) {
			h, s := attentionUIFixture(t)
			gate := make(chan struct{})
			s.startGate = gate
			beginNewSessionInput(t, h, entry)
			h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
			h.until(func() bool { return profileStartCount(s) == 1 })
			// Repeated confirmation events while Start is in flight are modal input.
			h.send(tea.KeyPressMsg{Code: tea.KeyEnter, IsRepeat: true})
			close(gate)
			if entry == "list-only-model" {
				h.until(func() bool { return h.m.launch == nil && !h.m.workspace.busy })
				h.send(tea.KeyReleaseMsg{Code: tea.KeyEnter})
				h.send(tea.KeyPressMsg{Code: tea.KeyEnter}) // explicit list-open
			}
			stream := createdSessionStream(t, h, s)
			for range 3 {
				h.send(tea.KeyPressMsg{Code: tea.KeyEnter, IsRepeat: true})
			}
			h.until(func() bool { return h.m.workspace.pending == 0 })
			if got := newSessionInputs(stream); len(got) != 0 {
				t.Fatalf("creation/open confirmation leaked into new Run: %q", got)
			}
			h.send(tea.KeyReleaseMsg{Code: tea.KeyEnter})
			h.send(tea.KeyPressMsg{Code: 'x', Text: "PUBLIC_INPUT"})
			h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
			h.until(func() bool { return h.m.workspace.pending == 0 })
			if got := strings.Join(newSessionInputs(stream), "|"); got != "text:PUBLIC_INPUT|key:Enter" {
				t.Fatal("normal input after confirmation", got)
			}
			if profileStartCount(s) != 1 {
				t.Fatal("confirmation restarted shell")
			}
		})
	}
}

func TestNewSessionIdleRefreshAndReconnectDoNotReplayInput(t *testing.T) {
	for _, entry := range []string{"list-only-model", "N", "n", "P"} {
		t.Run(entry, func(t *testing.T) {
			h, s := attentionUIFixture(t)
			if entry == "n" {
				h.m.loadQuickLaunch = func(context.Context) (session.Launch, error) { return session.InitialCommandLaunch("echo FIRST_ONCE") }
				h.m.workspace.focused = false
				h.send(tea.KeyPressMsg{Code: 'n', Text: "n"})
			} else {
				beginNewSessionInput(t, h, entry)
				if entry == "P" {
					h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
				} else {
					h.send(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
				}
				if entry == "list-only-model" {
					h.until(func() bool { return h.m.launch == nil && !h.m.workspace.busy })
					h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
				}
			}
			stream := createdSessionStream(t, h, s)
			for range 3 {
				h.run(h.m.refreshWorkspace())
				h.send(tea.WindowSizeMsg{Width: 120, Height: 32})
				h.run(h.m.loadSessions())
				h.until(func() bool { return h.m.workspace.pending == 0 && !h.m.listBusy })
			}
			if got := newSessionInputs(stream); len(got) != 0 {
				t.Fatal("passive refresh sent terminal input", got)
			}
			h.m.failWorkspace(errors.New("synthetic disconnect"))
			h.send(tea.KeyPressMsg{Code: 'r', Text: "r"})
			reopened := createdSessionStream(t, h, s)
			if reopened == stream || len(newSessionInputs(reopened)) != 0 || profileStartCount(s) != 1 {
				t.Fatal("reconnect restarted or replayed input")
			}
			if !h.m.workspace.focused {
				h.send(tea.KeyPressMsg{Code: tea.KeyF6})
			}
			h.send(tea.KeyPressMsg{Code: 'x', Text: "AFTER_RECONNECT"})
			h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
			h.until(func() bool { return h.m.workspace.pending == 0 })
			if got := strings.Join(newSessionInputs(reopened), "|"); got != "text:AFTER_RECONNECT|key:Enter" {
				t.Fatal("normal input after reconnect", got)
			}
			s.mu.Lock()
			launch := s.starts[0]
			s.mu.Unlock()
			// Quick-new and profiles resolve the executable before Start.
			ordinary, _ := session.DefaultTerminalLaunch()
			if filepath.Base(launch.Executable) == filepath.Base(ordinary.Executable) {
				launch.Executable = ordinary.Executable
			}
			if firstCommandText(t, launch) != "echo FIRST_ONCE" {
				t.Fatal("initial command changed")
			}
		})
	}
}

func TestConfirmationGuardPreservesNativeEnterAndFreshPressWithoutRelease(t *testing.T) {
	for _, navigation := range []bool{false, true} {
		t.Run(map[bool]string{false: "native-repeat", true: "legacy-fresh-press"}[navigation], func(t *testing.T) {
			h, s := attentionUIFixture(t)
			h.until(func() bool { return h.m.workspace.pending == 0 })
			if navigation {
				h.m.workspace.focused = false
				h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
				h.until(func() bool { return h.m.workspace.focused && h.m.workspace.pending == 0 })
			}
			h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
			want := "key:Enter"
			if !navigation {
				h.send(tea.KeyPressMsg{Code: tea.KeyEnter, IsRepeat: true})
				h.send(tea.KeyPressMsg{Code: tea.KeyEnter, IsRepeat: true})
				want = "key:Enter|key:Enter|key:Enter"
			}
			h.until(func() bool { return h.m.workspace.pending == 0 })
			s.mu.Lock()
			stream := s.streams["first"]
			s.mu.Unlock()
			if got := strings.Join(newSessionInputs(stream), "|"); got != want {
				t.Fatalf("legitimate Enter changed: got %q want %q", got, want)
			}
		})
	}
}
