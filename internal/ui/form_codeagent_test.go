package ui

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func TestCodeAgentQuestionFromLiveScreenPublishesAndClears(t *testing.T) {
	data, err := os.ReadFile("../formwatch/testdata/codeagent-question-synthetic.txt")
	if err != nil {
		t.Fatal(err)
	}
	h, svc := newDirectDragHarness(t)
	w := h.m.workspace
	var view session.AttentionSnapshot
	h.m.attentionObserver = func(v session.AttentionSnapshot) { view = v }
	// A discovery result can omit the original Run while its stream stays
	// bound and continues receiving accepted live screens.
	h.send(sessionsMsg{generation: h.m.listGeneration, sessions: sampleSessions()[1:]})
	h.send(workspaceFrame{generation: w.generation, screen: devecoUIFrame(string(data))})
	now := time.Now()
	h.m.pollForms(now)
	if len(view.Items) != 0 {
		t.Fatal("single observation produced an unstable form reminder")
	}
	h.m.pollForms(now.Add(time.Second))
	if len(view.Items) != 1 || view.Items[0].Kind != "question" || !view.Items[0].Inferred || view.Items[0].Source.RunID != "first-run" {
		t.Fatalf("visible CodeAgent question did not publish on original Run: %+v", view)
	}
	if h.m.attention.read.httpEnabled || directDragWrites(svc, "first") != "" {
		t.Fatal("question observation enabled HTTP or touched terminal input")
	}
	h.send(sessionsMsg{generation: h.m.listGeneration, sessions: sampleSessions()})
	h.m.pollForms(now.Add(2 * time.Second))
	if !strings.Contains(h.m.attentionNotice(100), "1 need attention") || !h.m.sessionNeedsAttention(sampleSessions()[0]) {
		t.Fatal("question did not appear in the existing workspace reminders")
	}
	h.send(workspaceFrame{generation: w.generation, screen: devecoUIFrame(string(data) + "│ > Anything I can assist you with? │\n")})
	h.m.pollForms(now.Add(3 * time.Second))
	h.m.pollForms(now.Add(4 * time.Second))
	if len(view.Items) != 0 {
		t.Fatal("old question above the current input prompt was retained")
	}
}
