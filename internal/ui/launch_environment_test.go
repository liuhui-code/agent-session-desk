package ui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"strings"
	"testing"
)

func TestFirstCommandKeepsDefaultTerminalEnvironmentWithoutOldProgramArguments(t *testing.T) {
	for _, command := range []string{"codex", "deveco", "codeagent"} {
		t.Run(command, func(t *testing.T) {
			h, s := attentionUIFixture(t)
			h.m.loadDefaultLaunch = func(context.Context) (session.Launch, error) {
				return session.Launch{Executable: "shell", Args: []string{"shell-only"}, Env: []string{"PRIVATE=old"}}, nil
			}
			h.run(h.m.openLaunchDialog())
			h.send(tea.KeyPressMsg{Code: tea.KeyTab})
			h.send(tea.PasteMsg{Content: command})
			h.send(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
			h.until(func() bool { return h.m.launch == nil })
			s.mu.Lock()
			defer s.mu.Unlock()
			if len(s.starts) != 1 || firstCommandText(t, s.starts[0]) != command || len(s.starts[0].Env) != 1 || s.starts[0].Env[0] != "PRIVATE=old" {
				t.Fatal("ordinary terminal context or first command changed", s.starts)
			}
		})
	}
}
func TestConfiguredDefaultsStillSanitizeBackendEnvironmentErrors(t *testing.T) {
	h, s := attentionUIFixture(t)
	h.m.loadDefaultLaunch = func(context.Context) (session.Launch, error) {
		return session.Launch{Executable: "shell", Env: []string{"PRIVATE=synthetic-private"}}, nil
	}
	s.startErr = fmt.Errorf("backend echoed synthetic-private")
	h.run(h.m.openLaunchDialog())
	h.send(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	h.until(func() bool { return h.m.launch.err != nil })
	if strings.Contains(h.m.launch.err.Error(), "synthetic-private") {
		t.Fatal("private default environment exposed")
	}
}
func TestCommandPasteLimitKeepsOriginalDraft(t *testing.T) {
	h, _ := attentionUIFixture(t)
	h.run(h.m.openLaunchDialog())
	h.send(tea.KeyPressMsg{Code: tea.KeyTab})
	h.send(tea.PasteMsg{Content: "codex"})
	for _, bad := range []string{"bad\nline", strings.Repeat("x", launchFieldLimit+1)} {
		h.send(tea.PasteMsg{Content: bad})
		if h.m.launch.fields[1].Value() != "codex" || h.m.launch.err == nil {
			t.Fatal("invalid paste changed draft")
		}
	}
}
