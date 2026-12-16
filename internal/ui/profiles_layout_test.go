package ui

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/profiles"
)

func profileRenderData() []profiles.Profile {
	var items []profiles.Profile
	for i := 0; i < 14; i++ {
		items = append(items, profiles.Profile{
			ID:      fmt.Sprintf("preset-%02d", i),
			Name:    fmt.Sprintf("开发 %02d · %s", i, strings.Repeat("长中文项目名称", 7)),
			Dir:     `C:\工作区\` + strings.Repeat(`团队项目\很长的目录\`, 12),
			Command: "codex " + strings.Repeat("--add-dir ./long-project-path ", 12) + "--model example-model",
		})
	}
	return items
}

// Opt-in exports contain only the synthetic fixture and the actual Model.View,
// not a hand-authored mockup or a capture of the developer's terminal.
func TestProfilesExportRenderedFrames(t *testing.T) {
	dir := os.Getenv("ASD_PROFILES_RENDER_DIR")
	if dir == "" {
		t.Skip("set ASD_PROFILES_RENDER_DIR to export synthetic View frames")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	data := profileRenderData()
	encoded, _ := json.MarshalIndent(data, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "fixture.json"), encoded, 0644); err != nil {
		t.Fatal(err)
	}
	for _, size := range [][2]int{{120, 32}, {80, 24}, {63, 20}, {49, 12}, {40, 12}, {28, 12}, {12, 4}, {2, 1}} {
		h, _ := profileFixture(t, data...)
		h.send(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		capture := func(state string) {
			v := h.m.View()
			frame := struct {
				Width, Height         int
				State, Content, Plain string
				Cursor                *tea.Cursor
			}{size[0], size[1], state, v.Content, ansi.Strip(v.Content), v.Cursor}
			b, err := json.MarshalIndent(frame, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			name := fmt.Sprintf("%03dx%02d-%s", size[0], size[1], state)
			if err := os.WriteFile(filepath.Join(dir, name+".json"), b, 0644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, name+".txt"), []byte(frame.Plain), 0644); err != nil {
				t.Fatal(err)
			}
		}
		h.send(tea.PasteMsg{Content: "开发"})
		capture("list")
		for i := 0; i < 13; i++ {
			h.send(tea.KeyPressMsg{Code: tea.KeyDown})
		}
		capture("list-last")
		h.send(tea.WindowSizeMsg{Width: 120, Height: 32})
		h.send(tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl})
		h.send(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		for i := 0; i < 4; i++ {
			capture(fmt.Sprintf("edit-%d", i))
			h.send(tea.KeyPressMsg{Code: tea.KeyTab})
		}
		h.m.profiles.dialog.notice = "Presets changed on disk; reopen before saving"
		capture("save-error")
		h.send(tea.KeyPressMsg{Code: tea.KeyEsc})
		h.send(tea.WindowSizeMsg{Width: 120, Height: 32})
		h.send(tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl})
		h.send(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		capture("new")
	}
}

func TestProfilesSearchCursorSharesRenderedInputRow(t *testing.T) {
	for _, size := range [][2]int{{120, 32}, {49, 12}, {28, 12}} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			h, _ := profileFixture(t, profileRenderData()...)
			h.send(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			h.send(tea.PasteMsg{Content: "开发"})
			v := h.m.View()
			if v.Cursor == nil {
				t.Fatal("focused search has no cursor")
			}
			row := strings.Split(ansi.Strip(v.Content), "\n")[v.Cursor.Y]
			if !strings.Contains(row, "> 开发") {
				t.Fatalf("search cursor overlays another row: %q\n%s", row, ansi.Strip(v.Content))
			}
		})
	}
}

func TestProfilesLayoutKeepsSelectionFooterAndFocusedPairVisible(t *testing.T) {
	for _, size := range [][2]int{{120, 32}, {80, 24}, {63, 20}, {49, 12}, {40, 12}, {28, 12}} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			h, _ := profileFixture(t, profileRenderData()...)
			h.send(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			for i := 0; i < 13; i++ {
				h.send(tea.KeyPressMsg{Code: tea.KeyDown})
			}
			f := h.m.profilesFrame()
			plain := ansi.Strip(f.content)
			for _, text := range []string{"› 开发 13", "Enter Open", "Esc", "^N"} {
				if text == "^N" && size[0] >= 63 {
					text = "Ctrl+N"
				}
				if !strings.Contains(plain, text) {
					t.Fatalf("missing visible %q\n%s", text, plain)
				}
			}
			for _, line := range strings.Split(plain, "\n") {
				if strings.Contains(line, "cwd ") || strings.Contains(line, "cmd ") {
					if !strings.HasSuffix(strings.TrimSpace(ansi.Cut(line, f.left, f.right)), "…") {
						t.Fatal("long detail silently clipped", line)
					}
				}
			}
			h.send(tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl})
			d := h.m.profiles.dialog
			original := []string{d.editor.fields[0].Value(), d.editor.fields[1].Value(), d.editor.fields[2].Value()}
			for focus := 0; focus < 4; focus++ {
				f = h.m.profilesFrame()
				lines := strings.Split(ansi.Strip(f.content), "\n")
				if len(lines) > size[1] {
					t.Fatal("physical height overflow")
				}
				for _, line := range lines {
					if ansi.StringWidth(line) > size[0] {
						t.Fatal("physical width overflow")
					}
				}
				if !strings.Contains(strings.Join(lines, "\n"), "Edit preset") {
					t.Fatal("title scrolled away")
				}
				saveVisible := false
				for _, hit := range f.hits {
					if hit.action == "save" {
						saveVisible = strings.Contains(lines[hit.y], "Save preset")
					}
					if hit.y < 0 || hit.y >= size[1] || hit.left < f.left || hit.right > f.right {
						t.Fatal("hit outside content")
					}
				}
				if !saveVisible {
					t.Fatal("Save button scrolled away")
				}
				if focus < 3 {
					if f.cursor == nil {
						t.Fatal("focused field caret missing")
					}
					labels := []string{"Name *", "Working directory", "First command"}
					if !strings.Contains(lines[f.cursor.Y-1], "› "+labels[focus]) || !strings.Contains(lines[f.cursor.Y], "> ") {
						t.Fatal("caret left the focused label/input pair")
					}
				} else if f.cursor != nil {
					t.Fatal("text caret on Save button")
				}
				h.send(tea.KeyPressMsg{Code: tea.KeyTab})
			}
			for i, value := range original {
				if d.editor.fields[i].Value() != value {
					t.Fatal("layout mutated field value")
				}
			}
		})
	}
}

func TestProfilesEmptyAndFilteredEmptyHaveNoOpenHit(t *testing.T) {
	for _, empty := range []bool{false, true} {
		items := []profiles.Profile{{ID: "one", Name: "One"}}
		if empty {
			items = nil
		}
		h, s := profileFixture(t, items...)
		if !empty {
			h.send(tea.PasteMsg{Content: "not found"})
		}
		want := "No matching presets"
		if empty {
			want = "No presets"
		}
		if !strings.Contains(ansi.Strip(h.m.View().Content), want) {
			t.Fatal("incorrect empty state")
		}
		for _, hit := range h.m.profilesFrame().hits {
			if hit.action == "open" {
				t.Fatal("empty state has open action")
			}
		}
		h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
		if profileStartCount(s) != 0 {
			t.Fatal("empty selection launched")
		}
	}
}

func TestProfilesNarrowChromeDoesNotTruncateLabels(t *testing.T) {
	items := profileRenderData()
	for i := range items {
		items[i].Name, items[i].Dir, items[i].Command = fmt.Sprintf("Preset %02d", i), "", ""
	}
	h, _ := profileFixture(t, items...)
	h.send(tea.WindowSizeMsg{Width: 28, Height: 12})
	view := ansi.Strip(h.m.View().Content)
	if !strings.Contains(view, "1/14 · 14 presets") {
		t.Fatal("narrow list loses its complete selection/count label")
	}
	for _, line := range strings.Split(view, "\n") {
		// The search placeholder deliberately ends in an ellipsis; it is not
		// truncated chrome. Inspect the non-input labels independently.
		if !strings.Contains(line, "> ") && strings.Contains(line, "…") {
			t.Fatal("narrow list truncates fixed labels", line)
		}
	}
	h.send(tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl})
	for focus := 0; focus < 4; focus++ {
		for _, line := range strings.Split(ansi.Strip(h.m.View().Content), "\n") {
			if !strings.Contains(line, "> ") && strings.Contains(line, "…") {
				t.Fatal("narrow editor truncates a fixed label", line)
			}
		}
		h.send(tea.KeyPressMsg{Code: tea.KeyTab})
	}
	h.send(tea.WindowSizeMsg{Width: 12, Height: 4})
	v := ansi.Strip(h.m.View().Content)
	if !strings.Contains(v, "28×12") || !strings.Contains(v, "Esc Back") {
		t.Fatal("tiny resize guidance hides minimum or escape")
	}
}
