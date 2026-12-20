package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestGraphiteWorkspaceShowsStableChromeWithoutCoveringTerminal(t *testing.T) {
	h := newWorkspaceHarness(t, directDragFixture())
	h.until(func() bool {
		return h.m.workspace.conn != nil && strings.Contains(h.m.View().Content, "shell marker first")
	})
	before := h.m.workspaceGeometry()
	lines := strings.Split(ansi.Strip(h.m.View().Content), "\n")
	if !strings.Contains(lines[before.bodyY], h.m.workspace.tabs[0].session.Title) || strings.Contains(lines[before.bodyY], "Sessions") ||
		!strings.Contains(lines[before.bodyY], "shell marker first") {
		t.Fatalf("missing aligned workspace contents: %q", lines[before.bodyY])
	}
	if strings.TrimSpace(lines[len(lines)-1]) != "Terminal" {
		t.Fatalf("terminal mode missing from the feedback row: %q", lines[len(lines)-1])
	}
	if strings.Contains(strings.Join(lines, "\n"), "Terminal Input") {
		t.Fatal("obsolete input label remains")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	after := h.m.workspaceGeometry()
	if h.m.workspace.focused || before.left != after.left || before.width != after.width || before.height != after.height {
		t.Fatalf("focus changed wide geometry: before=%+v after=%+v", before, after)
	}
	if bottom := strings.Split(ansi.Strip(h.m.View().Content), "\n")[after.noticeY]; !strings.HasPrefix(strings.TrimSpace(bottom), "Navigation") {
		t.Fatalf("F6 did not make navigation mode clear: %q", bottom)
	}
}

func writeGraphiteFrame(t *testing.T, name string, data []byte) {
	t.Helper()
	dir := os.Getenv("ASD_GRAPHITE_EVIDENCE_DIR")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%s.json", name)), data, 0644); err != nil {
		t.Fatal(err)
	}
}

func TestGraphiteWorkspaceNativeKeysAndNarrowFrames(t *testing.T) {
	fixture := directDragFixture()
	h := newWorkspaceHarness(t, fixture)
	h.until(func() bool {
		return h.m.workspace.conn != nil && strings.Contains(h.m.View().Content, "shell marker first")
	})
	for _, size := range [][2]int{{120, 40}, {80, 24}, {63, 20}, {49, 12}, {12, 4}, {2, 1}} {
		h.send(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		for range 2 {
			view := h.m.View()
			if rows := strings.Split(view.Content, "\n"); len(rows) != size[1] {
				t.Fatalf("size %v: %d rows", size, len(rows))
			} else {
				for _, row := range rows {
					if ansi.StringWidth(row) != size[0] {
						t.Fatalf("size %v: invalid width in %q", size, row)
					}
				}
			}
			h.send(tea.KeyPressMsg{Code: tea.KeyF6})
		}
	}
	h.send(tea.WindowSizeMsg{Width: 49, Height: 12})
	for _, key := range []tea.KeyPressMsg{{Code: 'x', Text: "graphite-draft"}, {Code: tea.KeyTab}, {Code: tea.KeyRight}, {Code: tea.KeyEnter}} {
		h.send(key)
	}
	h.until(func() bool { return h.m.workspace.pending == 0 })
	// The question mark remains native program input. Management Help is
	// reached by entering Navigate mode first, as before.
	h.send(tea.KeyPressMsg{Code: '?', Text: "?"})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	got := directDragWrites(fixture, "first")
	for _, want := range []string{"text:graphite-draft", "key:Tab", "key:Right", "key:Enter", "text:?"} {
		if strings.Count(got, want) != 1 {
			t.Fatalf("missing or repeated %q in native input %q", want, got)
		}
	}
}

func TestGraphiteWorkspaceExportDesignFrames(t *testing.T) {
	labels := []string{"Terminal", "API Review", "Regression Tests", "Docs", "Shell Tools", "Release Verification Follow-up"}
	var rows []session.Session
	for i, name := range labels {
		id := fmt.Sprintf("graphite-%d", i)
		rows = append(rows, session.Session{ID: id, RunID: id + "-run", BackendID: id + "-pane", Title: name, TerminalState: session.TerminalAvailable})
	}
	rows[0].Command = "powershell.exe"
	now := time.Now()
	m := New(context.Background(), &workspaceFixture{})
	t.Cleanup(m.Close)
	m.sessions, m.cursor, m.sidebarMode, m.sidebarDensity = rows, 0, "grouped", "compact"
	m.colorProfile = colorprofile.TrueColor
	m.restyleUI()
	w := m.workspace
	w.tabs = []workspaceTab{{viewID: 1, session: rows[0]}}
	w.active, w.focused = 0, true
	w.conn = &workspaceStream{closed: make(chan struct{})}
	m.tokens.activityFrames = []string{" ⠋"}
	m.activity.entries = map[string]activityEntry{
		activityKey(rows[0]): {seen: now},
		activityKey(rows[2]): {seen: now, changed: now},
		activityKey(rows[3]): {seen: now},
		activityKey(rows[4]): {seen: now},
		activityKey(rows[5]): {seen: now},
	}
	m.attention.items = []session.AttentionItem{{AttentionEvent: session.AttentionEvent{ID: "question", Kind: "question", State: "pending", Title: "Review input?"}, Source: rows[1], TerminalAvailable: true}}
	prompt := `PS C:\work\desk> `
	run := func(text, foreground string) terminal.Run {
		return terminal.Run{Text: text, Width: len(text), Foreground: foreground}
	}
	for _, size := range []struct {
		name, theme   string
		width, height int
		focused       bool
	}{
		{"wide", "dark", 120, 40, true}, {"navigation", "dark", 120, 40, false}, {"stacked", "dark", 63, 20, false},
		{"narrow", "dark", 49, 12, true}, {"tiny", "dark", 12, 4, true},
		{"light-navigation", "light", 120, 40, false},
	} {
		m.applyUITheme(size.theme)
		m.width, m.height, w.focused = size.width, size.height, size.focused
		g := m.workspaceGeometry()
		w.screen = terminal.Screen{Width: g.width, Height: g.height, Cursor: terminal.Cursor{X: len(prompt + "git st"), Y: 3, Visible: true, Shape: 6}, Rows: []terminal.Row{
			{Runs: []terminal.Run{run(prompt, "rgb:104,184,244"), run("git status --short", "")}},
			{Runs: []terminal.Run{run(" M internal/ui/workspace.go", "")}}, {},
			{Runs: []terminal.Run{run(prompt, "rgb:104,184,244"), run("git st", ""), run("atus --short", "rgb:118,121,126")}},
		}}
		view := m.View()
		if size.name == "stacked" && !strings.Contains(ansi.Strip(view.Content), "API Review WAIT") {
			t.Fatal("stacking displaced the second visible session and its attention marker")
		}
		if size.name == "narrow" && !strings.Contains(strings.Split(ansi.Strip(view.Content), "\n")[g.noticeY], "last observed") {
			t.Fatal("narrow bottom reminder lost its freshness qualifier")
		}
		if size.name == "wide" {
			for _, label := range []string{"Terminal ●", "API Review WAIT", "Regression Tests ⠋", "Docs ●", "Shell Tools ●", "Release Verificatio… ●"} {
				if !strings.Contains(ansi.Strip(view.Content), label) {
					t.Fatalf("missing inline %q", label)
				}
			}
			lines := strings.Split(view.Content, "\n")
			for _, line := range lines[g.listY : g.listY+g.listHeight] {
				if row := ansi.Strip(ansi.Cut(line, g.listX, g.listX+g.listWidth)); strings.Contains(row, "┃") {
					t.Fatalf("terminal focus left a competing stripe in the sidebar: %q", row)
				}
			}
			if g.left != 29 || colorHex(view.BackgroundColor) != "12151b" ||
				testBackgroundAt(lines[g.listY], g.listX+5) != "26,29,35" {
				t.Fatal("graphite sidebar surface or approved pane proportion differs")
			}
			if testForegroundAt(lines[g.y], g.x) != "104,184,244" ||
				testForegroundAt(lines[g.y+3], g.x+len(prompt+"git st")+1) != "118,121,126" {
				t.Fatal("workspace chrome changed native prompt or prediction attributes")
			}
			if view.Cursor == nil || view.Cursor.X != g.x+len(prompt+"git st") || view.Cursor.Y != g.y+3 {
				t.Fatal("native caret coordinates shifted")
			}
		}
		cell := map[string]int(nil)
		if view.Cursor != nil {
			cell = map[string]int{"x": view.Cursor.X, "y": view.Cursor.Y}
		}
		frame := map[string]any{"name": size.name, "width": size.width, "height": size.height, "content": view.Content, "cursor": cell, "foreground": "#" + colorHex(view.ForegroundColor), "background": "#" + colorHex(view.BackgroundColor)}
		data, err := json.Marshal(frame)
		if err != nil {
			t.Fatal(err)
		}
		writeGraphiteFrame(t, size.name, data)
	}
}
