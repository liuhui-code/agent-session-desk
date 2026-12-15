package ui

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/profiles"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func TestProfilesWaitsForAcceptedInputBeforeOpening(t *testing.T) {
	h, s := attentionUIFixture(t)
	h.m.profiles.path = filepath.Join(t.TempDir(), "terminal-profiles.toml")
	s.mu.Lock()
	stream := s.streams["first"]
	s.mu.Unlock()
	gate := make(chan struct{})
	stream.mu.Lock()
	stream.gate = gate
	stream.mu.Unlock()
	h.send(tea.PasteMsg{Content: "accepted draft"})
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.send(tea.KeyPressMsg{Code: 'P', Text: "P"})
	if h.m.profiles.dialog != nil {
		t.Fatal("opened before input drained")
	}
	h.send(tea.PasteMsg{Content: "must not enter old Run"})
	close(gate)
	h.until(func() bool { return h.m.profiles.dialog != nil && h.m.profiles.dialog.ready })
	stream.mu.Lock()
	defer stream.mu.Unlock()
	var input []string
	for _, w := range stream.writes {
		if !strings.HasPrefix(w, "size:") {
			input = append(input, w)
		}
	}
	if strings.Join(input, ",") != "paste:accepted draft" {
		t.Fatal(stream.writes)
	}
	if profileStartCount(s) != 0 {
		t.Fatal("navigation launched shell")
	}
}
func TestProfilesMouseOpenAndSave(t *testing.T) {
	h, s := profileFixture(t, profiles.Profile{ID: "one", Name: "One"}, profiles.Profile{ID: "two", Name: "Two"})
	click := func(action string, index int) {
		t.Helper()
		f := h.m.profilesFrame()
		for _, hit := range f.hits {
			if hit.action == action && (index < 0 || hit.index == index) {
				h.send(tea.MouseClickMsg{X: f.left + 1, Y: hit.y, Button: tea.MouseLeft})
				return
			}
		}
		t.Fatal("hit missing", action)
	}
	click("select", 1)
	h.send(tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl})
	click("field", 0)
	h.send(tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
	h.send(tea.PasteMsg{Content: "Mouse renamed"})
	click("save", -1)
	h.until(func() bool { return !h.m.profiles.dialog.busy })
	p, ok := h.m.selectedProfile()
	if !ok || p.ID != "two" || p.Name != "Mouse renamed" || profileStartCount(s) != 0 {
		t.Fatal(p)
	}
	click("open", -1)
	h.until(func() bool { return h.m.profiles.dialog == nil })
	if profileStartCount(s) != 1 {
		t.Fatal("click did not start exactly once")
	}
}
func TestProfilesInvalidLoadDisablesEditingAndQuitCancelsLoad(t *testing.T) {
	h, _ := attentionUIFixture(t)
	h.m.profiles.path = filepath.Join(t.TempDir(), "terminal-profiles.toml")
	if err := os.WriteFile(h.m.profiles.path, []byte("schema_version=999"), 0600); err != nil {
		t.Fatal(err)
	}
	h.run(h.m.openProfiles())
	h.until(func() bool { return !h.m.profiles.dialog.loading })
	h.send(tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl})
	if h.m.profiles.dialog.ready || h.m.profiles.dialog.editor != nil {
		t.Fatal("invalid file editable")
	}
	old := h.m.profiles.dialog
	h.m.prepareQuit()
	h.send(profilesLoaded{dialog: old, library: profiles.Library{Version: 1}})
	if h.m.profiles.dialog != nil || !h.m.closed {
		t.Fatal("quit restored dialog")
	}
}
func TestProfilesRealUnixShellRunsFirstCommandOnceAndAcceptsLaterInput(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix shell fixture; Windows native acceptance is separate")
	}
	root := t.TempDir()
	l, err := buildProfileLaunch(profiles.Profile{Name: "Synthetic shell", Dir: root, Command: `printf 'first\n' >> first.txt`}, session.Launch{}, session.Group{}, root)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, l.Executable, l.Args...)
	cmd.Dir = l.Dir
	cmd.Stdin = strings.NewReader("printf 'later\\n' > later.txt\nexit\n")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("shell failed: %v %s", err, out)
	}
	first, err := os.ReadFile(filepath.Join(root, "first.txt"))
	if err != nil || string(first) != "first\n" {
		t.Fatal(string(first), err)
	}
	later, err := os.ReadFile(filepath.Join(root, "later.txt"))
	if err != nil || string(later) != "later\n" {
		t.Fatal(string(later), err)
	}
}

func TestProfilesRemovalConfirmationKeepsReviewedIdentity(t *testing.T) {
	h, _ := profileFixture(t, profiles.Profile{ID: "one", Name: "One"}, profiles.Profile{ID: "two", Name: "Two"})
	h.send(tea.KeyPressMsg{Code: tea.KeyDown})
	h.send(tea.KeyPressMsg{Code: tea.KeyDelete})
	h.send(tea.PasteMsg{Content: "One"})
	h.send(tea.MouseWheelMsg{Button: tea.MouseWheelUp})
	h.send(tea.KeyPressMsg{Code: 'y', Text: "y"})
	h.until(func() bool { return !h.m.profiles.dialog.busy })
	lib, err := profiles.Load(h.m.profiles.path)
	if err != nil || len(lib.Profiles) != 1 || lib.Profiles[0].ID != "one" {
		t.Fatal("confirmation removed another preset", lib, err)
	}
}
