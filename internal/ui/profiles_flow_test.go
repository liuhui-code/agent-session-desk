package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/profiles"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func profileFixture(t *testing.T, items ...profiles.Profile) (*workspaceHarness, *attentionFixture) {
	t.Helper()
	h, s := attentionUIFixture(t)
	h.m.profiles.path = filepath.Join(t.TempDir(), "terminal-profiles.toml")
	if err := profiles.Save(h.m.profiles.path, profiles.Library{Version: 1, Profiles: items}); err != nil {
		t.Fatal(err)
	}
	h.m.workspace.focused = false
	h.send(tea.KeyPressMsg{Code: 'P', Text: "P"})
	h.until(func() bool { return h.m.profiles.dialog != nil && h.m.profiles.dialog.ready })
	return h, s
}
func profileStartCount(s *attentionFixture) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.starts)
}

func TestProfilesSaveEditDeleteAndCancelNeverLaunch(t *testing.T) {
	h, s := profileFixture(t)
	h.send(tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl})
	h.send(tea.PasteMsg{Content: "开发 shell"})
	h.send(tea.KeyPressMsg{Code: tea.KeyTab})
	dir := t.TempDir()
	h.send(tea.PasteMsg{Content: dir})
	h.send(tea.KeyPressMsg{Code: tea.KeyTab})
	h.send(tea.PasteMsg{Content: "npm run dev"})
	h.send(tea.PasteMsg{Content: "bad\nline"})
	if h.m.profiles.dialog.editor.fields[2].Value() != "npm run dev" {
		t.Fatal("multiline changed command")
	}
	h.send(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	h.until(func() bool { return !h.m.profiles.dialog.busy })
	lib, err := profiles.Load(h.m.profiles.path)
	if err != nil || len(lib.Profiles) != 1 || lib.Profiles[0].Dir != dir || lib.Profiles[0].Command != "npm run dev" {
		t.Fatal(lib, err)
	}
	id := lib.Profiles[0].ID
	h.send(tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl})
	h.send(tea.PasteMsg{Content: "UNSAVED"})
	h.send(tea.KeyPressMsg{Code: tea.KeyEsc})
	again, _ := profiles.Load(h.m.profiles.path)
	if !reflect.DeepEqual(again, lib) {
		t.Fatal("cancel saved changes")
	}
	h.send(tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl})
	h.send(tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
	h.send(tea.PasteMsg{Content: "Renamed"})
	h.send(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	h.until(func() bool { return !h.m.profiles.dialog.busy })
	edited, _ := profiles.Load(h.m.profiles.path)
	if edited.Profiles[0].Name != "Renamed" || edited.Profiles[0].ID != id {
		t.Fatal(edited)
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyDelete})
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter}) // removal defaults to cancel
	if h.m.profiles.dialog.deleting {
		t.Fatal("default cancel failed")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyDelete})
	h.send(tea.KeyPressMsg{Code: 'y', Text: "y"})
	h.until(func() bool { return !h.m.profiles.dialog.busy })
	removed, _ := profiles.Load(h.m.profiles.path)
	if len(removed.Profiles) != 0 || profileStartCount(s) != 0 || len(h.m.sessions) != len(sampleSessions()) {
		t.Fatal("preset edit touched Runs")
	}
}

func TestProfilesFilterLaunchesOneNewTabAndKeepsOriginalInput(t *testing.T) {
	h, s := profileFixture(t, profiles.Profile{ID: "one", Name: "Shell"}, profiles.Profile{ID: "two", Name: "开发", Command: `printf '%s' '$literal'`})
	before := len(h.m.workspace.tabs)
	dir := t.TempDir()
	h.m.profiles.dialog.group = session.Group{ID: strings.Repeat("a", 32), DefaultDir: dir}
	h.m.loadDefaultLaunch = func(context.Context) (session.Launch, error) {
		return session.Launch{Executable: "old-program", Args: []string{"old-arg"}, Env: []string{"SYNTHETIC=one"}}, nil
	}
	gate := make(chan struct{})
	s.mu.Lock()
	s.startGate = gate
	s.mu.Unlock()
	h.send(tea.PasteMsg{Content: "开发"})
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	h.send(tea.PasteMsg{Content: "unwanted-input"})
	close(gate)
	h.until(func() bool { return h.m.profiles.dialog == nil && h.m.workspace.conn != nil && !h.m.workspace.busy })
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.starts) != 1 || s.starts[0].Name != "开发" || s.starts[0].Dir != dir || firstCommandText(t, profileUnresolved(s.starts[0])) != `printf '%s' '$literal'` || !reflect.DeepEqual(s.starts[0].Env, []string{"SYNTHETIC=one"}) {
		t.Fatal(s.starts)
	}
	if len(h.m.workspace.tabs) != before+1 || h.m.workspace.tabs[h.m.workspace.active].session.ID != "created-1" {
		t.Fatal("not one new active Tab")
	}
	for _, stream := range s.streams {
		stream.mu.Lock()
		n := len(stream.writes)
		stream.mu.Unlock()
		if n != 0 {
			t.Fatal("startup was injected as terminal input")
		}
	}
}

func TestProfilesChangedOnDiskAndInvalidConfigNeverLaunchOrOverwrite(t *testing.T) {
	for _, operation := range []string{"launch", "save", "invalid"} {
		t.Run(operation, func(t *testing.T) {
			p := profiles.Profile{ID: "one", Name: "Original", Command: "synthetic-command"}
			h, s := profileFixture(t, p)
			p.Name = "External edit"
			external := profiles.Library{Version: 1, Profiles: []profiles.Profile{p}}
			if err := profiles.Save(h.m.profiles.path, external); err != nil {
				t.Fatal(err)
			}
			switch operation {
			case "launch":
				h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
			case "save":
				h.send(tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl})
				h.send(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
			case "invalid":
				if err := os.WriteFile(h.m.profiles.path, []byte("schema_version=99"), 0600); err != nil {
					t.Fatal(err)
				}
				h.send(tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl})
				h.send(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
			}
			h.until(func() bool { return !h.m.profiles.dialog.busy })
			if profileStartCount(s) != 0 {
				t.Fatal("changed preset launched")
			}
			if operation != "invalid" {
				got, err := profiles.Load(h.m.profiles.path)
				if err != nil || !reflect.DeepEqual(got, external) {
					t.Fatal(got, err)
				}
			} else {
				raw, _ := os.ReadFile(h.m.profiles.path)
				if string(raw) != "schema_version=99" {
					t.Fatal("invalid config overwritten")
				}
			}
		})
	}
}
func TestProfilesUncertainCreationCannotRetryAfterReopen(t *testing.T) {
	h, s := profileFixture(t, profiles.Profile{ID: "one", Name: "Shell"})
	s.mu.Lock()
	s.startErr = fmt.Errorf("synthetic-private-error")
	s.startResult = sampleSessions()[0]
	s.mu.Unlock()
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	h.until(func() bool { return h.m.profiles.uncertain })
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	h.send(tea.KeyPressMsg{Code: tea.KeyEsc})
	h.m.workspace.focused = false
	h.send(tea.KeyPressMsg{Code: 'P', Text: "P"})
	h.until(func() bool { return h.m.profiles.dialog != nil && h.m.profiles.dialog.ready })
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	if profileStartCount(s) != 1 || strings.Contains(h.m.View().Content, "synthetic-private-error") {
		t.Fatal("uncertain launch retried or leaked backend error")
	}
}
func TestProfilesDirectoryPrecedenceAndOrdinaryShell(t *testing.T) {
	root := t.TempDir()
	for _, tc := range []struct{ p, group, base, want string }{{"", "", "base", "base"}, {"", "group", "base", "group"}, {"project", "group", "base", filepath.Join(root, "project")}, {root, "group", "base", root}} {
		got, err := buildProfileLaunch(profiles.Profile{Name: "Shell", Dir: tc.p}, session.Launch{Dir: tc.base, Args: []string{"forbidden"}}, session.Group{DefaultDir: tc.group}, root)
		ordinary, _ := session.DefaultTerminalLaunch()
		if err != nil || got.Dir != tc.want || got.Executable != ordinary.Executable || !reflect.DeepEqual(got.Args, ordinary.Args) {
			t.Fatal(got, err)
		}
	}
}
func TestProfilesTerminalPStaysNative(t *testing.T) {
	h, s := attentionUIFixture(t)
	h.send(tea.KeyPressMsg{Code: 'P', Text: "P"})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	if h.m.profiles.dialog != nil {
		t.Fatal("native P opened presets")
	}
	s.mu.Lock()
	stream := s.streams["first"]
	s.mu.Unlock()
	stream.mu.Lock()
	defer stream.mu.Unlock()
	if strings.Join(stream.writes, ",") != "text:P" {
		t.Fatal(stream.writes)
	}
}
func TestProfilesRenderBoundsMouseAndHiddenLaunch(t *testing.T) {
	for _, size := range [][2]int{{120, 32}, {63, 20}, {49, 12}, {28, 12}, {12, 4}, {2, 1}} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			h, s := profileFixture(t, profiles.Profile{ID: "one", Name: strings.Repeat("中1️⃣", 15), Command: "public-command"}, profiles.Profile{ID: "two", Name: "Second"})
			h.send(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			for _, edit := range []bool{false, true} {
				if edit {
					// Open at a usable size, then resize the live draft. A tiny
					// panel intentionally exposes only its resize/escape path.
					h.send(tea.WindowSizeMsg{Width: 120, Height: 32})
					h.send(tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl})
					h.send(tea.KeyPressMsg{Code: tea.KeyTab})
					h.send(tea.KeyPressMsg{Code: tea.KeyTab})
					h.send(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
				}
				v := h.m.View()
				if len(strings.Split(v.Content, "\n")) > size[1] {
					t.Fatal("height overflow")
				}
				for _, line := range strings.Split(v.Content, "\n") {
					if ansi.StringWidth(line) > size[0] {
						t.Fatal("width overflow")
					}
				}
				if v.Cursor != nil && (v.Cursor.X < 0 || v.Cursor.Y < 0 || v.Cursor.X >= size[0] || v.Cursor.Y >= size[1]) {
					t.Fatal("cursor overflow")
				}
				if edit {
					h.send(tea.KeyPressMsg{Code: tea.KeyEsc})
				}
			}
			if size[0] < 28 || size[1] < 12 {
				h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
				if profileStartCount(s) != 0 || h.m.profiles.dialog.busy {
					t.Fatal("invisible preset launched")
				}
				return
			}
			frame := h.m.profilesFrame()
			found := false
			for _, hit := range frame.hits {
				if hit.action == "select" {
					h.send(tea.MouseClickMsg{X: frame.left + 1, Y: hit.y, Button: tea.MouseLeft})
					if h.m.profiles.dialog.cursor != hit.index {
						t.Fatal("mouse selected wrong row")
					}
					found = true
					break
				}
			}
			if !found {
				t.Fatal("no visible rows")
			}
		})
	}
}
func TestProfilesCancelledLoadCannotReopenDialog(t *testing.T) {
	h, _ := attentionUIFixture(t)
	h.m.profiles.path = filepath.Join(t.TempDir(), "terminal-profiles.toml")
	h.run(h.m.openProfiles())
	old := h.m.profiles.dialog
	h.send(tea.KeyPressMsg{Code: tea.KeyEsc})
	h.send(profilesLoaded{dialog: old, library: profiles.Library{Version: 1}})
	if h.m.profiles.dialog != nil {
		t.Fatal("late load reopened presets")
	}
}

func profileUnresolved(l session.Launch) session.Launch {
	l.Executable = filepath.Base(l.Executable)
	return l
}
