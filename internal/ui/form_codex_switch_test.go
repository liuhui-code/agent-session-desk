package ui

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func codexUIFrame(t *testing.T, name string) terminal.Screen {
	t.Helper()
	b, err := os.ReadFile("../formwatch/testdata/codex-0.173.0-" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Layout struct {
			Width  int            `json:"cols"`
			Height int            `json:"rows"`
			X      int            `json:"cursor_col"`
			Y      int            `json:"cursor_row"`
			Hidden bool           `json:"hide_cursor"`
			Rows   []terminal.Row `json:"rows_v2"`
		} `json:"layout"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	p := f.Layout
	return terminal.Screen{Width: p.Width, Height: p.Height, Rows: p.Rows, Cursor: terminal.Cursor{X: min(p.X, p.Width-1), Y: p.Y, Visible: !p.Hidden}}
}

func TestRealCodexFormRemainsBoundAcrossSwitchAndLateFrame(t *testing.T) {
	h, _ := attentionUIFixture(t)
	now := time.Now()
	generation := h.m.workspace.generation
	h.send(workspaceFrame{generation: generation, screen: codexUIFrame(t, "approval")})
	h.m.pollForms(now)
	h.m.pollForms(now.Add(time.Second))
	if len(h.m.attention.items) != 1 {
		t.Fatal("active real form not published")
	}
	item := h.m.attention.items[0]
	h.send(tea.KeyPressMsg{Code: 'j', Mod: tea.ModAlt})
	h.until(func() bool { return h.m.workspace.active == 1 && h.m.workspace.conn != nil && !h.m.workspace.busy })
	h.send(workspaceFrame{generation: generation, screen: codexUIFrame(t, "question")})
	h.m.pollForms(now.Add(2 * time.Second))
	h.m.pollForms(now.Add(3 * time.Second))
	if len(h.m.attention.items) != 1 || h.m.attention.items[0].ID != item.ID || h.m.attention.items[0].Source.ID != sampleSessions()[0].ID {
		t.Fatal("late frame/switch moved the inference", h.m.attention.items)
	}
	h.send(tea.KeyPressMsg{Code: 'k', Mod: tea.ModAlt})
	h.until(func() bool { return h.m.workspace.active == 0 && h.m.workspace.conn != nil && !h.m.workspace.busy })
	h.send(workspaceFrame{generation: h.m.workspace.generation, screen: codexUIFrame(t, "after")})
	h.m.pollForms(now.Add(4 * time.Second))
	h.m.pollForms(now.Add(5 * time.Second))
	if len(h.m.attention.items) != 0 {
		t.Fatal("original answered/canceled form not cleared")
	}
}
