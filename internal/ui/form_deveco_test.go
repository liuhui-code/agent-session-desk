package ui

import (
	"os"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func devecoVisible(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("../formwatch/testdata/deveco-contract-" + name + ".txt")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func devecoUIFrame(text string) terminal.Screen {
	s := terminal.Screen{Width: 120, Height: 32}
	for _, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		s.Rows = append(s.Rows, terminal.Row{Runs: []terminal.Run{{Text: line}}})
	}
	return s
}

func TestDevEcoForegroundPublishesOriginalRunAcrossSwitchAndLateFrames(t *testing.T) {
	h, _ := attentionUIFixture(t)
	var view session.AttentionSnapshot
	h.m.attentionObserver = func(v session.AttentionSnapshot) { view = v }
	now, generation := time.Now(), h.m.workspace.generation
	h.send(workspaceFrame{generation: generation, screen: devecoUIFrame(devecoVisible(t, "permission"))})
	h.m.pollForms(now)
	h.m.pollForms(now.Add(time.Second))
	if len(view.Items) != 1 || view.Items[0].Kind != "approval" || !view.Items[0].Inferred {
		t.Fatal("DevEco approval not published", view)
	}
	id := view.Items[0].ID
	h.send(tea.KeyPressMsg{Code: 'j', Mod: tea.ModAlt})
	h.until(func() bool { return h.m.workspace.active == 1 && h.m.workspace.conn != nil && !h.m.workspace.busy })
	h.send(workspaceFrame{generation: generation, screen: devecoUIFrame(devecoVisible(t, "question"))})
	h.m.pollForms(now.Add(2 * time.Second))
	if len(view.Items) != 1 || view.Items[0].ID != id || view.Items[0].Source.RunID != sampleSessions()[0].RunID {
		t.Fatal("late frame changed original source", view)
	}
	h.send(tea.KeyPressMsg{Code: 'k', Mod: tea.ModAlt})
	h.until(func() bool { return h.m.workspace.active == 0 && h.m.workspace.conn != nil && !h.m.workspace.busy })
	h.send(workspaceFrame{generation: h.m.workspace.generation, screen: devecoUIFrame("PS> \n")})
	h.m.pollForms(now.Add(3 * time.Second))
	h.m.pollForms(now.Add(4 * time.Second))
	if len(view.Items) != 0 {
		t.Fatal("completed form retained", view)
	}
}

func TestDevEcoUnopenedBackgroundPublishesWithoutHTTPOrTerminalInput(t *testing.T) {
	for _, name := range []string{"permission", "question"} {
		t.Run(name, func(t *testing.T) {
			h, base := attentionUIFixture(t)
			s := &passiveFormFixture{attentionFixture: base, text: devecoVisible(t, name)}
			h.m.service = s
			var view session.AttentionSnapshot
			h.m.attentionObserver = func(v session.AttentionSnapshot) { view = v }
			active, conn := h.m.workspace.active, h.m.workspace.conn
			h.until(func() bool { return len(view.Items) == 1 })
			want := "question"
			if name == "permission" {
				want = "approval"
			}
			item := view.Items[0]
			if item.Kind != want || !item.Inferred || item.Source.RunID != sampleSessions()[1].RunID || h.m.workspace.active != active || h.m.workspace.conn != conn || h.m.attention.read.httpEnabled {
				t.Fatal("wrong background reminder", view)
			}
			s.cleared.Store(true)
			h.until(func() bool { return len(view.Items) == 0 })
			base.mu.Lock()
			defer base.mu.Unlock()
			for _, stream := range base.streams {
				stream.mu.Lock()
				defer stream.mu.Unlock()
				for _, w := range stream.writes {
					if strings.HasPrefix(w, "text:") || strings.HasPrefix(w, "key:") || strings.HasPrefix(w, "paste:") {
						t.Fatal("form observation injected input", w)
					}
				}
			}
		})
	}
}
