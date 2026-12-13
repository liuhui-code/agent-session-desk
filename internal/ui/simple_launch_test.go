package ui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"encoding/base64"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"os"
	"runtime"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestNewSessionOffersOnlyNameAndOptionalCommand(t *testing.T) {
	h, _ := attentionUIFixture(t)
	h.run(h.m.openLaunchDialog())
	if len(h.m.launch.fields) != 2 {
		t.Fatalf("new session has %d fields; want name and optional command", len(h.m.launch.fields))
	}
	if h.m.launch.fields[0].Value() != "tab_1" || h.m.launch.fields[1].Value() != "" {
		t.Fatal("unexpected defaults")
	}
	text := h.m.View().Content
	for _, removed := range []string{"Program / CLI", "Working directory", "Arguments", "Environment", "cmd.exe", "pwsh.exe"} {
		if strings.Contains(text, removed) {
			t.Fatal("advanced field still visible", removed)
		}
	}
}

func firstCommandText(t *testing.T, l session.Launch) string {
	t.Helper()
	shell, _ := session.DefaultTerminalLaunch()
	if l.Executable != shell.Executable || len(l.Args) == 0 {
		t.Fatalf("not an ordinary terminal: %#v", l)
	}
	if runtime.GOOS != "windows" {
		return l.Args[len(l.Args)-1]
	}
	body, err := base64.StdEncoding.DecodeString(l.Args[len(l.Args)-1])
	if err != nil {
		t.Fatal(err)
	}
	var units []uint16
	for i := 0; i < len(body); i += 2 {
		units = append(units, uint16(body[i])|uint16(body[i+1])<<8)
	}
	return string(utf16.Decode(units))
}

func TestOptionalFirstCommandPreservesShellSyntaxAndTerminalContext(t *testing.T) {
	load := func(context.Context) (session.Launch, error) {
		return session.Launch{Executable: "old-agent", Args: []string{"agent-only"}, Env: []string{"PRESET=kept"}}, nil
	}
	command := `$value = 'model name'; missing-command --label "" | Select-Object -First 1`
	got, err := simpleLaunch(context.Background(), load, nil, "", "", "tab_1", command)
	if err != nil || firstCommandText(t, got) != command || len(got.Env) != 1 || got.Env[0] != "PRESET=kept" {
		t.Fatalf("first command/context changed: %#v %v", got, err)
	}
}

func TestCreationFormRunsFirstCommandInsideOrdinaryShell(t *testing.T) {
	h, s := attentionUIFixture(t)
	h.run(h.m.openLaunchDialog())
	h.send(tea.KeyPressMsg{Code: tea.KeyTab})
	command := `codeagent --model "model name" ""`
	h.send(tea.PasteMsg{Content: command})
	h.send(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	h.until(func() bool { return h.m.launch == nil })
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.starts) != 1 || firstCommandText(t, s.starts[0]) != command {
		t.Fatal(s.starts)
	}
}

func TestQuickNewUsesSequentialNamesInsteadOfRememberedName(t *testing.T) {
	exe, _ := os.Executable()
	h, s := attentionUIFixture(t)
	h.m.loadQuickLaunch = func(context.Context) (session.Launch, error) {
		return session.Launch{Name: "old reused name", Executable: exe, Dir: t.TempDir()}, nil
	}
	for i, want := range []string{"tab_1", "tab_2"} {
		h.send(tea.KeyPressMsg{Code: tea.KeyF6})
		h.send(tea.KeyPressMsg{Code: 'n', Text: "n"})
		h.until(func() bool {
			s.mu.Lock()
			started := len(s.starts) == i+1
			s.mu.Unlock()
			return started && h.m.quickCreate == nil && h.m.workspace.conn != nil && !h.m.workspace.busy
		})
		s.mu.Lock()
		if len(s.starts) != i+1 || s.starts[i].Name != want {
			t.Fatal("quick creation reused name", s.starts)
		}
		s.mu.Unlock()
	}
}

func TestBlankCommandUsesConfiguredTerminalWithoutExtraFields(t *testing.T) {
	h, s := attentionUIFixture(t)
	h.m.loadDefaultLaunch = func(context.Context) (session.Launch, error) {
		return session.Launch{Name: "ignored", Executable: "default-shell", Args: []string{"default-only"}, Dir: "/configured"}, nil
	}
	h.run(h.m.openLaunchDialog())
	h.send(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	h.until(func() bool { return h.m.launch == nil })
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.starts) != 1 || s.starts[0].Name != "tab_1" || s.starts[0].Executable != "default-shell" || s.starts[0].Dir != "/configured" || len(s.starts[0].Args) != 1 {
		t.Fatal(s.starts)
	}
}

func TestClearingRecoveryCommandUsesDefaultsInsteadOfOldAgent(t *testing.T) {
	seed := session.Launch{Executable: "old-agent", Args: []string{"old"}, Env: []string{"PRIVATE=old"}}
	load := func(context.Context) (session.Launch, error) { return session.Launch{Executable: "default-shell"}, nil }
	got, err := simpleLaunch(context.Background(), load, &seed, "", "", "tab_1", "")
	if err != nil || got.Executable != "default-shell" || len(got.Args) != 0 || len(got.Env) != 0 {
		t.Fatal("empty command still launched old agent", got, err)
	}
}
