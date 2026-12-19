package ui

import (
	"io"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

const forwardedQuestion = `{"type":"question.asked","properties":{"sessionID":"agent-a","id":"q1"}}`
const forwardedQuestionReply = `{"type":"question.replied","properties":{"sessionID":"agent-a","requestID":"q1"}}`
const forwardedPermission = `{"type":"permission.asked","properties":{"sessionID":"agent-a","id":"p1"}}`
const forwardedPermissionReply = `{"type":"permission.replied","properties":{"sessionID":"agent-a","requestID":"p1"}}`

func TestForwardedAttentionReceivesValidatedV2Checkpoint(t *testing.T) {
	svc := &uiV2Service{initialText: forwardedQuestion, workspaceFixture: directDragFixture(), t: t, budgets: make(map[string]*wirev2.ViewBudget)}
	h := newWorkspaceHarnessObserved(t, svc, func(m *Model) { m.ObserveHostOutput(io.Discard) })
	h.until(func() bool { return h.m.workspace.conn != nil })
	if items := h.m.attention.items; len(items) != 1 || !items[0].Inferred || items[0].Source.RunID != "first-run" {
		t.Fatalf("application did not filter the decoded native checkpoint on arrival: %+v", items)
	}
}

func forwardedAttentionScreen(lines ...string) terminal.Screen {
	s := terminal.Screen{Width: 100, Height: 24}
	for _, line := range lines {
		s.Rows = append(s.Rows, terminal.Row{Runs: []terminal.Run{{Text: line, Width: len(line)}}})
	}
	return s
}

func TestForwardedAttentionFiltersOnFirstScreenAndOnReceipts(t *testing.T) {
	f := directDragFixture()
	f.frame = func(_ session.Session, _, _ int) terminal.Screen {
		return forwardedAttentionScreen(forwardedQuestion)
	}
	h := newWorkspaceHarness(t, f)
	w := h.m.workspace
	h.until(func() bool { return w.conn != nil })
	if items := h.m.attention.items; len(items) != 1 || items[0].Kind != "question" || !items[0].Inferred || items[0].Source.ID != "first" {
		t.Fatalf("first frame did not immediately produce the inferred request: %+v", items)
	}
	send := func(s terminal.Screen) {
		h.send(workspaceFrame{generation: w.generation, screen: s})
	}
	send(forwardedAttentionScreen("example: "+forwardedPermission, forwardedQuestion, strings.Replace(forwardedPermissionReply, "p1", "unseen", 1)))
	if len(h.m.attention.items) != 1 {
		t.Fatal("example text or unmatched approval receipt affected pending")
	}
	browsing := forwardedAttentionScreen(forwardedQuestionReply, forwardedPermission)
	browsing.CopyMode = true
	send(browsing)
	if len(h.m.attention.items) != 1 {
		t.Fatal("history copy frame changed live pending")
	}
	send(forwardedAttentionScreen(forwardedQuestionReply, forwardedPermission))
	if items := h.m.attention.items; len(items) != 1 || items[0].Kind != "approval" || !items[0].Inferred {
		t.Fatalf("live reply did not retire only the question: %+v", items)
	}
	send(forwardedAttentionScreen(forwardedPermission, forwardedPermissionReply))
	send(forwardedAttentionScreen(forwardedQuestion, forwardedPermission))
	if len(h.m.attention.items) != 0 {
		t.Fatal("previously ended requests resurfaced when a frame was replayed")
	}
}

func TestForwardedAttentionIgnoresExamplesAndPaddedHardLineBreaks(t *testing.T) {
	h, _ := newDirectDragHarness(t)
	w := h.m.workspace
	s := forwardedAttentionScreen(
		"```json",
		forwardedQuestion,
		"```",
		forwardedPermission[:45],
		forwardedPermission[45:],
	)
	s.Width, s.Height = 180, 150
	for i := range s.Height {
		var line string
		if i < s.RowCount() {
			line = s.RowAt(i).RunAt(0).Text
		}
		line += strings.Repeat(" ", s.Width-len(line))
		row := terminal.Row{Runs: []terminal.Run{{Text: line, Width: s.Width}}}
		if i < len(s.Rows) {
			s.Rows[i] = row
		} else {
			s.Rows = append(s.Rows, row)
		}
	}
	h.send(workspaceFrame{generation: w.generation, screen: s})
	if len(h.m.attention.items) != 0 {
		t.Fatal("a fenced example or two hard-ended lines were read as a single event")
	}
	s.Rows[0].Runs[0].Text = forwardedQuestion + strings.Repeat(" ", s.Width-len(forwardedQuestion))
	h.send(workspaceFrame{generation: w.generation, screen: s})
	if len(h.m.attention.items) != 1 {
		t.Fatal("blank grid padding obscured the complete event")
	}
}

func TestForwardedAttentionBindsRetainedFramesToOriginalRun(t *testing.T) {
	h, _ := newWarmHarness(t)
	w := h.m.workspace
	h.run(h.m.activateWorkspaceNow(1))
	h.until(func() bool { return w.conn != nil && !w.busy })
	h.send(workspaceFrame{generation: w.warm[0].target.Generation, screen: forwardedAttentionScreen(forwardedPermission)})
	h.send(workspaceFrame{generation: w.target.Generation, screen: forwardedAttentionScreen(forwardedPermissionReply)})
	if items := h.m.attention.items; len(items) != 1 || items[0].Source.ID != "first" {
		t.Fatalf("retained frame was not immediately observed or another Run closed it: %+v", items)
	}
	h.send(workspaceFrame{generation: w.warm[0].target.Generation, screen: forwardedAttentionScreen(forwardedPermissionReply)})
	if len(h.m.attention.items) != 0 {
		t.Fatal("the matching retained Run receipt did not retire the reminder")
	}
}

func TestForwardedAttentionAcceptsWrappedRecordButNotPartialScreen(t *testing.T) {
	h, _ := newDirectDragHarness(t)
	w := h.m.workspace
	const width = 45
	lines := []string{forwardedQuestion[:width], forwardedQuestion[width:]}
	partial := forwardedAttentionScreen(lines[0])
	partial.Width = width
	h.send(workspaceFrame{generation: w.generation, screen: partial})
	if len(h.m.attention.items) != 0 {
		t.Fatal("partial visible record was accepted")
	}
	wrapped := forwardedAttentionScreen(lines...)
	wrapped.Width = width
	h.send(workspaceFrame{generation: w.generation, screen: wrapped})
	if items := h.m.attention.items; len(items) != 1 || items[0].Kind != "question" || items[0].Origin != nil {
		t.Fatalf("complete wrapped record was missed or marked authoritative: %+v", items)
	}
}

func TestForwardedAttentionAcceptsOriginalStreamAfterListOmission(t *testing.T) {
	h, _ := newDirectDragHarness(t)
	w := h.m.workspace
	h.send(sessionsMsg{generation: h.m.listGeneration})
	h.send(workspaceFrame{generation: w.generation, screen: forwardedAttentionScreen(forwardedQuestion)})
	if items := h.m.attention.items; len(items) != 1 || items[0].Source.ID != "first" {
		t.Fatalf("list omission hid a receipt from the validated stream: %+v", items)
	}
}

func TestForwardedAttentionIgnoresReplacedRunAndClosedRequestReplays(t *testing.T) {
	h, _ := newDirectDragHarness(t)
	w := h.m.workspace
	send := func(lines ...string) {
		h.send(workspaceFrame{generation: w.generation, screen: forwardedAttentionScreen(lines...)})
	}
	send(forwardedQuestionReply)
	send(forwardedQuestion)
	if len(h.m.attention.items) != 0 {
		t.Fatal("a replayed ask revived a request whose receipt arrived first")
	}
	rows := sampleSessions()
	rows[0].RunID = "replacement-run"
	rows[0].BackendID = "replacement-target"
	h.send(sessionsMsg{generation: h.m.listGeneration, sessions: rows, observedAt: time.Now()})
	send(forwardedPermission)
	if len(h.m.attention.items) != 0 {
		t.Fatal("a displaced Run's frame created a reminder")
	}
}

func TestForwardedAttentionNavigableWhenOptionalHTTPIsUnavailable(t *testing.T) {
	h, _ := newDirectDragHarness(t)
	w := h.m.workspace
	h.send(AttentionHTTPHealth{Healthy: false})
	h.send(workspaceFrame{generation: w.generation, screen: forwardedAttentionScreen(forwardedQuestion)})
	now := time.Now()
	view := h.m.attentionSnapshotAt(now)
	if len(view.Items) != 1 || !view.CanNavigate(view.Items[0], now) {
		t.Fatal("unavailable optional HTTP hid the route to an independent terminal event")
	}
	http := view.Items[0]
	http.Inferred = false
	http.Origin = &session.AttentionOrigin{Adapter: "http-question-v1"}
	if view.CanNavigate(http, now) {
		t.Fatal("a different source's valid receipt made an HTTP item navigable during an HTTP failure")
	}
}
