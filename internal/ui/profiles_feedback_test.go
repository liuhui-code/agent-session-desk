package ui

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/profiles"
)

func TestProfilesEditorValidationFocusAndFailureKeepsDraft(t *testing.T) {
	h, s := profileFixture(t, profiles.Profile{ID: "one", Name: "One"})
	h.send(tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl})
	d := h.m.profiles.dialog
	h.send(tea.KeyPressMsg{Code: tea.KeyTab})
	h.send(tea.PasteMsg{Content: `C:\synthetic\draft`})
	h.send(tea.KeyPressMsg{Code: tea.KeyTab})
	h.send(tea.PasteMsg{Content: "echo draft"})
	h.send(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	if d.busy || d.editor.focus != 0 || d.notice == "" {
		t.Fatal("invalid name must focus its field without saving")
	}
	h.send(tea.PasteMsg{Content: "Draft"})
	before := []string{d.editor.fields[0].Value(), d.editor.fields[1].Value(), d.editor.fields[2].Value()}
	d.busy = true
	h.send(profilesSaved{dialog: d, err: errors.New("Synthetic save refused; reopen before saving")})
	after := []string{d.editor.fields[0].Value(), d.editor.fields[1].Value(), d.editor.fields[2].Value()}
	if d.busy || !reflect.DeepEqual(before, after) || !strings.Contains(ansi.Strip(h.m.View().Content), "Synthetic save refused") {
		t.Fatal("save failure lost draft or feedback")
	}
	if profileStartCount(s) != 0 {
		t.Fatal("editing started a Run")
	}
}

func TestProfilesEditorKeyboardCancelPreservesFilterAndSelection(t *testing.T) {
	h, s := profileFixture(t, profiles.Profile{ID: "a", Name: "开发 A"}, profiles.Profile{ID: "b", Name: "开发 B"})
	h.send(tea.PasteMsg{Content: "开发"})
	h.send(tea.KeyPressMsg{Code: tea.KeyDown})
	h.send(tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl})
	d := h.m.profiles.dialog
	h.send(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	if d.editor.focus != 3 || h.m.View().Cursor != nil {
		t.Fatal("Shift+Tab must focus Save without a text caret")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyTab})
	for focus := 1; focus <= 3; focus++ {
		h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
		if d.editor.focus != focus || d.busy {
			t.Fatal("field Enter must advance without saving")
		}
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyEsc})
	selected, ok := h.m.selectedProfile()
	if d.editor != nil || d.input.Value() != "开发" || !ok || selected.ID != "b" || profileStartCount(s) != 0 {
		t.Fatal("cancel lost list position or launched")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyDelete})
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	if d.deleting || d.notice != "" {
		t.Fatal("cancelled removal left an active warning")
	}
}

func TestProfilesSaveMouseRectangleExcludesHelpAndPadding(t *testing.T) {
	h, _ := profileFixture(t, profiles.Profile{ID: "one", Name: "One"})
	h.send(tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl})
	f := h.m.profilesFrame()
	for _, hit := range f.hits {
		if hit.action != "save" {
			continue
		}
		for _, point := range [][2]int{{hit.right, hit.y}, {hit.left, hit.y + 1}, {f.left - 1, hit.y}} {
			h.send(tea.MouseClickMsg{X: point[0], Y: point[1], Button: tea.MouseLeft})
			if h.m.profiles.dialog.busy || h.m.profiles.dialog.editor == nil {
				t.Fatal("non-button click submitted the draft")
			}
		}
		return
	}
	t.Fatal("no visible Save button")
}

func TestProfilesTinyResizeRetainsDraftAndCannotSubmit(t *testing.T) {
	h, s := profileFixture(t, profiles.Profile{ID: "one", Name: "One"})
	h.send(tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl})
	d := h.m.profiles.dialog
	before := d.editor.fields[0].Value()
	h.send(tea.WindowSizeMsg{Width: 20, Height: 5})
	for _, key := range []tea.KeyPressMsg{{Code: 's', Mod: tea.ModCtrl}, {Code: tea.KeyEnter}, {Code: 'y', Text: "y"}} {
		h.send(key)
	}
	h.send(tea.PasteMsg{Content: "invisible"})
	v := h.m.View()
	if d.busy || d.editor.fields[0].Value() != before || len(h.m.profilesFrame().hits) != 0 || v.Cursor != nil || profileStartCount(s) != 0 {
		t.Fatal("hidden panel accepted input, save or launch")
	}
	h.send(tea.WindowSizeMsg{Width: 49, Height: 12})
	if d.editor.fields[0].Value() != before || !strings.Contains(ansi.Strip(h.m.View().Content), "Edit preset") {
		t.Fatal("resize lost draft")
	}
}

func TestProfilesThemeChangeRestylesLiveInputsWithoutChangingDraft(t *testing.T) {
	h, _ := profileFixture(t, profiles.Profile{ID: "one", Name: "One"})
	h.m.applyUITheme("light")
	d := h.m.profiles.dialog
	c := inputCursor(d.input)
	if c == nil || colorHex(c.Color) != colorHex(h.m.tokens.colors.cyan) {
		t.Fatal("search retained the old theme")
	}
	h.send(tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl})
	h.m.applyUITheme("dark")
	c = inputCursor(d.editor.fields[0])
	if c == nil || colorHex(c.Color) != colorHex(h.m.tokens.colors.cyan) || d.editor.fields[0].Value() != "One" {
		t.Fatal("editor retained the old theme or lost draft")
	}
}

func TestProfilesEnterSavesOnlyFromButtonAndShowsRemovalOutcome(t *testing.T) {
	h, s := profileFixture(t, profiles.Profile{ID: "one", Name: "One"})
	h.send(tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl})
	h.send(tea.PasteMsg{Content: " edited"})
	d := h.m.profiles.dialog
	for i := 0; i < 3; i++ {
		h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
		if d.busy || d.editor == nil || d.editor.focus != i+1 {
			t.Fatal("Enter submitted from a text field")
		}
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	h.until(func() bool { return !d.busy })
	if d.editor != nil || d.notice != "Preset saved" || profileStartCount(s) != 0 {
		t.Fatal("Save launched or did not confirm success")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyDelete})
	h.send(tea.KeyPressMsg{Code: 'y', Text: "y"})
	if !strings.Contains(ansi.Strip(h.m.View().Content), "Removing preset") || strings.Contains(ansi.Strip(h.m.View().Content), "Opening terminal") {
		t.Fatal("removal displayed launch progress")
	}
	h.until(func() bool { return !d.busy })
	if d.notice != "Preset removed" || len(d.library.Profiles) != 0 || profileStartCount(s) != 0 {
		t.Fatal("incorrect removal result")
	}
}

func TestProfilesUnicodeCaretResizeRetainsValuesAndPositions(t *testing.T) {
	h, _ := profileFixture(t, profiles.Profile{ID: "one", Name: strings.Repeat("中1️⃣é", 8), Dir: `C:\` + strings.Repeat("目录\\", 20), Command: strings.Repeat("echo 中文1️⃣ ", 20)})
	h.send(tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl})
	e := h.m.profiles.dialog.editor
	for i := range e.fields {
		h.run(h.m.focusProfileField(i))
		for _, position := range []int{0, 2, 4, len([]rune(e.fields[i].Value()))} {
			e.fields[i].SetCursor(position)
			value, pos := e.fields[i].Value(), e.fields[i].Position()
			for _, width := range []int{28, 49, 120} {
				h.send(tea.WindowSizeMsg{Width: width, Height: 12})
				v := h.m.View()
				if e.fields[i].Value() != value || e.fields[i].Position() != pos || v.Cursor == nil {
					t.Fatal("resize changed Unicode draft/caret")
				}
				row := strings.Split(ansi.Strip(v.Content), "\n")[v.Cursor.Y]
				if !strings.Contains(row, "> ") || v.Cursor.X >= width {
					t.Fatal("Unicode caret outside input")
				}
			}
		}
	}
}

func TestProfilesInactiveAreasCannotLaunchOrMoveSelection(t *testing.T) {
	t.Run("open action excludes Escape hint", func(t *testing.T) {
		h, s := profileFixture(t, profiles.Profile{ID: "one", Name: "One"})
		f := h.m.profilesFrame()
		for _, hit := range f.hits {
			if hit.action == "open" {
				h.send(tea.MouseClickMsg{X: hit.left + ansi.StringWidth("Enter Open new tab · "), Y: hit.y, Button: tea.MouseLeft})
				if h.m.profiles.dialog.busy || profileStartCount(s) != 0 {
					t.Fatal("Escape hint click launched a terminal")
				}
				return
			}
		}
		t.Fatal("missing open action")
	})
	t.Run("read only has no text caret", func(t *testing.T) {
		h, _ := profileFixture(t, profiles.Profile{ID: "one", Name: "One"})
		h.m.profiles.dialog.ready = false
		if h.m.View().Cursor != nil {
			t.Fatal("read-only input shows an editing caret")
		}
	})
	t.Run("tiny wheel preserves selection", func(t *testing.T) {
		h, _ := profileFixture(t, profiles.Profile{ID: "one", Name: "One"}, profiles.Profile{ID: "two", Name: "Two"})
		h.send(tea.WindowSizeMsg{Width: 12, Height: 4})
		h.send(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
		if h.m.profiles.dialog.cursor != 0 {
			t.Fatal("invisible list moved selection")
		}
	})
}
