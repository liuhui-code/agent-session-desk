package ui

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/profiles"
)

func TestProfilesImportedFileManualAndUIEditsUseOneLibrary(t *testing.T) {
	h, s := profileFixture(t)
	path := h.m.profiles.path
	source := filepath.Join(filepath.Dir(path), "old-profiles.toml")
	lib := profiles.Library{Version: 1, Profiles: []profiles.Profile{{ID: "b", Name: "开发", Dir: "relative", Command: `Write-Output 'one "two"'`}, {ID: "a", Name: "Plain shell"}}}
	if err := profiles.Save(source, lib); err != nil {
		t.Fatal(err)
	}
	if _, err := profiles.Import(path, source); err != nil {
		t.Fatal(err)
	}
	sourceBytes, _ := os.ReadFile(source)
	reopen := func() {
		h.send(tea.KeyPressMsg{Code: tea.KeyEsc})
		h.m.workspace.focused = false
		h.send(tea.KeyPressMsg{Code: 'P', Text: "P"})
		h.until(func() bool { return h.m.profiles.dialog != nil && !h.m.profiles.dialog.loading })
	}
	reopen()
	if !reflect.DeepEqual(h.m.profiles.dialog.library, lib) {
		t.Fatal("UI did not read imported canonical file")
	}
	h.send(tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl})
	h.send(tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
	h.send(tea.PasteMsg{Content: "UI 更名"})
	h.send(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	h.until(func() bool { return !h.m.profiles.dialog.busy })
	lib.Profiles[0].Name = "UI 更名"
	got, err := profiles.Load(path)
	if err != nil || !reflect.DeepEqual(got, lib) {
		t.Fatal("UI save changed identities/order/command or wrote another file", got, err)
	}
	lib.Profiles[1].Command = "echo manually-edited"
	if err := profiles.Save(path, lib); err != nil {
		t.Fatal(err)
	}
	reopen()
	if !reflect.DeepEqual(h.m.profiles.dialog.library, lib) {
		t.Fatal("manual edit not visible in UI")
	}
	after, _ := os.ReadFile(source)
	if !bytes.Equal(sourceBytes, after) || profileStartCount(s) != 0 {
		t.Fatal("editing changed legacy source or launched a Run")
	}
}

func TestProfilesUnsupportedFileIsPreservedReadOnlyAndExplained(t *testing.T) {
	h, s := profileFixture(t, profiles.Profile{ID: "a", Name: "Old"})
	path := h.m.profiles.path
	raw := []byte("schema_version=99\n# original future file\n")
	h.send(tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl})
	h.send(tea.PasteMsg{Content: " draft"})
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	h.send(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	h.until(func() bool { return !h.m.profiles.dialog.busy })
	d := h.m.profiles.dialog
	if d.editor == nil || d.editor.fields[0].Value() != "Old draft" || !strings.Contains(d.notice, "version") {
		t.Fatal("failed save lost draft or explanation")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyEsc})
	h.send(tea.KeyPressMsg{Code: tea.KeyEsc})
	h.m.workspace.focused = false
	h.send(tea.KeyPressMsg{Code: 'P', Text: "P"})
	h.until(func() bool { return h.m.profiles.dialog != nil && !h.m.profiles.dialog.loading })
	view := h.m.View()
	if h.m.profiles.dialog.ready || view.Cursor != nil || !strings.Contains(ansi.Strip(view.Content), "Unsupported Profiles version") {
		t.Fatal("future version not explained as read only")
	}
	for _, key := range []tea.KeyPressMsg{{Code: 'n', Mod: tea.ModCtrl}, {Code: 'e', Mod: tea.ModCtrl}, {Code: tea.KeyDelete}, {Code: tea.KeyEnter}} {
		h.send(key)
	}
	after, _ := os.ReadFile(path)
	if !bytes.Equal(raw, after) || profileStartCount(s) != 0 {
		t.Fatal("unsupported file overwritten or launched")
	}
}
