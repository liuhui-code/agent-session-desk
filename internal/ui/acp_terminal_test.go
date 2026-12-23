package ui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/prediction"
)

type terminalACPFixture struct {
	id    string
	done  chan struct{}
	calls []string
}

func (s *terminalACPFixture) ID() string            { return s.id }
func (s *terminalACPFixture) Done() <-chan struct{} { return s.done }
func (s *terminalACPFixture) Close() error          { return nil }
func (s *terminalACPFixture) Prompt(_ context.Context, input string) (string, error) {
	s.calls = append(s.calls, input)
	return "这是本会话的回答。", nil
}

type terminalPredictionFixture struct {
	sample prediction.Conversation
	text   string
	err    error
}

func (p *terminalPredictionFixture) Predict(_ context.Context, sample prediction.Conversation) (string, error) {
	p.sample = sample
	return p.text, p.err
}

func terminalACPModel(t *testing.T, p prediction.Provider) (*acpTerminalModel, *terminalACPFixture) {
	t.Helper()
	s := &terminalACPFixture{id: "owned-session", done: make(chan struct{})}
	m := newACPTerminal(t.Context(), func(context.Context) (ACPConversation, error) { return s, nil }, p)
	m.Update(m.Init()())
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 15})
	return m, s
}

func terminalACPSubmit(t *testing.T, m *acpTerminalModel, input string) tea.Cmd {
	t.Helper()
	m.Update(tea.PasteMsg{Content: input})
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter did not schedule the main prompt")
	}
	return cmd
}

func terminalACPPredict(t *testing.T, m *acpTerminalModel) tea.Cmd {
	t.Helper()
	turn := terminalACPSubmit(t, m, "先说明会话。")
	_, cmd := m.Update(turn())
	if cmd == nil {
		t.Fatal("completed turn did not automatically schedule a prediction")
	}
	return cmd
}

func TestManagedACPTerminalSuggestionNeverSubmits(t *testing.T) {
	p := &terminalPredictionFixture{text: "请继续检查边界。"}
	m, session := terminalACPModel(t, p)
	result := terminalACPPredict(t, m)()
	m.Update(result)
	frame := m.View()
	plain := ansi.Strip(frame.Content)
	if !strings.Contains(plain, "> "+p.text) || frame.Content == plain || m.draft.Value() != "" || len(session.calls) != 1 {
		t.Fatalf("grey display changed the draft or prompt count, frame=%q draft=%q calls=%q", plain, m.draft.Value(), session.calls)
	}
	if p.sample.TurnID != 1 || !strings.Contains(p.sample.Transcript, "先说明会话。") || !strings.Contains(p.sample.Transcript, "这是本会话的回答。") {
		t.Fatalf("wrong completed-turn context: %#v", p.sample)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyF2})
	m.Update(tea.KeyPressMsg{Code: tea.KeyF2})
	if m.draft.Value() != p.text || len(session.calls) != 1 {
		t.Fatalf("accept altered the session before Enter: draft=%q calls=%q", m.draft.Value(), session.calls)
	}
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.Update(cmd())
	if len(session.calls) != 2 || session.calls[1] != p.text || m.sessionID != session.ID() {
		t.Fatalf("explicit Enter did not submit exactly once in the same session: %q", session.calls)
	}
}

func TestManagedACPTerminalRejectsStaleSuggestions(t *testing.T) {
	cases := []struct {
		name   string
		events func(*acpTerminalModel, *terminalACPFixture)
	}{
		{"type and erase", func(m *acpTerminalModel, _ *terminalACPFixture) {
			m.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
			m.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
		}},
		{"paste", func(m *acpTerminalModel, _ *terminalACPFixture) {
			m.Update(tea.PasteMsg{Content: "我自己的草稿"})
		}},
		{"resize", func(m *acpTerminalModel, _ *terminalACPFixture) {
			m.Update(tea.WindowSizeMsg{Width: 80, Height: 12})
		}},
		{"focus change", func(m *acpTerminalModel, _ *terminalACPFixture) {
			m.Update(tea.BlurMsg{})
			m.Update(tea.FocusMsg{})
		}},
		{"session exit", func(_ *acpTerminalModel, s *terminalACPFixture) { close(s.done) }},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			p := &terminalPredictionFixture{text: "请继续检查边界。"}
			m, s := terminalACPModel(t, p)
			result := terminalACPPredict(t, m)()
			tt.events(m, s)
			want := m.draft.Value()
			m.Update(result)
			m.Update(tea.KeyPressMsg{Code: tea.KeyF2})
			if strings.Contains(ansi.Strip(m.View().Content), p.text) || m.draft.Value() != want || len(s.calls) != 1 {
				t.Fatalf("late suggestion reached the wrong draft, want=%q draft=%q calls=%q", want, m.draft.Value(), s.calls)
			}
		})
	}
}

func TestManagedACPTerminalRequiresVisibleFreshSuggestionForAccept(t *testing.T) {
	p := &terminalPredictionFixture{text: strings.Repeat("建议", 30)}
	m, session := terminalACPModel(t, p)
	m.Update(terminalACPPredict(t, m)())
	plain := ansi.Strip(m.View().Content)
	if strings.Contains(plain, p.text) || !strings.Contains(plain, "建议") {
		t.Fatalf("Chinese suggestion did not truncate in-place: %q", plain)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyF2})
	if m.draft.Value() != "" || len(session.calls) != 1 {
		t.Fatal("truncated suggestion was filled")
	}
	_, copyCmd := m.Update(tea.KeyPressMsg{Code: tea.KeyF3})
	if copyCmd == nil {
		t.Fatal("truncated suggestion was not available for copy")
	}
	m.candidate.expires = time.Now().Add(-time.Second)
	m.Update(tea.KeyPressMsg{Code: tea.KeyF2})
	if strings.Contains(ansi.Strip(m.View().Content), "建议") || m.draft.Value() != "" {
		t.Fatal("expired suggestion remained visible or filled")
	}
}

func TestManagedACPTerminalPredictionFailureLeavesMainTurnUsable(t *testing.T) {
	m, session := terminalACPModel(t, &terminalPredictionFixture{err: errors.New("predictor exited")})
	m.Update(terminalACPPredict(t, m)())
	m.Update(terminalACPSubmit(t, m, "继续主会话。")())
	if len(session.calls) != 2 || session.calls[1] != "继续主会话。" {
		t.Fatalf("provider failure interrupted main conversation: %q", session.calls)
	}
}

func TestManagedACPTerminalOpenFailureOffersSafeGuidanceAndNoCursor(t *testing.T) {
	m := newACPTerminal(t.Context(), func(context.Context) (ACPConversation, error) {
		var closed *terminalACPFixture
		return closed, errors.New("adapter diagnostic contains a sensitive marker")
	}, nil)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 15})
	m.Update(m.Init()())
	view := m.View()
	if m.main != nil || view.Cursor != nil || !strings.Contains(view.Content, "adapter, sign-in and profile") ||
		strings.Contains(view.Content, "sensitive marker") {
		t.Fatalf("wrong failure view: %q, cursor: %v", view.Content, view.Cursor)
	}
}

func TestManagedACPTerminalOrdinaryKeysKeepTheirEditorBehavior(t *testing.T) {
	p := &terminalPredictionFixture{text: "自动建议。"}
	m, s := terminalACPModel(t, p)
	m.Update(terminalACPPredict(t, m)())
	m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.draft.Value() != "" || len(s.calls) != 1 {
		t.Fatal("Tab or Escape wrote the candidate")
	}
	m.Update(tea.PasteMsg{Content: "中文"})
	m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	m.Update(tea.KeyPressMsg{Code: 'X', Text: "X"})
	if m.draft.Value() != "中X文" || m.draft.Position() != 2 {
		t.Fatalf("normal cursor navigation changed: draft=%q, position=%d", m.draft.Value(), m.draft.Position())
	}
	close(s.done)
	if m.View().Cursor != nil {
		t.Fatal("closed conversation displayed a writable cursor")
	}
}

func TestManagedACPTerminalOversizedChineseDraftStaysEditable(t *testing.T) {
	m, session := terminalACPModel(t, nil)
	draft := strings.Repeat("中", prediction.MaxConversationDraft/3+1)
	m.Update(tea.PasteMsg{Content: draft})
	_, submission := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if submission != nil || len(session.calls) != 0 || m.draft.Value() != draft ||
		!strings.Contains(m.View().Content, "Draft exceeds") {
		t.Fatalf("oversized draft lost or submitted: input bytes=%d, retained=%d", len(draft), len(m.draft.Value()))
	}
}

func TestManagedACPTerminalCopyUsesExplicitCandidateWithoutFilling(t *testing.T) {
	p := &terminalPredictionFixture{text: "请继续检查边界。"}
	m, session := terminalACPModel(t, p)
	var copied string
	m.copyText = func(_ context.Context, text string) error {
		copied = text
		return nil
	}
	m.Update(terminalACPPredict(t, m)())
	if copied != "" {
		t.Fatal("display accessed clipboard")
	}
	_, copyCmd := m.Update(tea.KeyPressMsg{Code: tea.KeyF3})
	_, duplicate := m.Update(tea.KeyPressMsg{Code: tea.KeyF3})
	if copyCmd == nil || duplicate != nil {
		t.Fatal("clipboard request did not hold one slot")
	}
	m.Update(copyCmd())
	if copied != p.text || m.draft.Value() != "" || len(session.calls) != 1 ||
		!strings.Contains(m.View().Content, "Suggestion copied") {
		t.Fatalf("wrong clipboard result: copied=%q, draft=%q, calls=%q", copied, m.draft.Value(), session.calls)
	}
}

func TestManagedACPTerminalKeepsOnePredictionSlotUntilCancelledJobReturns(t *testing.T) {
	p := &terminalPredictionFixture{text: "这是第二轮的建议。"}
	m, session := terminalACPModel(t, p)
	old := terminalACPPredict(t, m)
	turn := terminalACPSubmit(t, m, "继续主会话。")
	_, unexpected := m.Update(turn())
	if unexpected != nil || len(session.calls) != 2 || m.waiting == nil {
		t.Fatal("new turn did not retain its own readiness while the old predictor occupied the slot")
	}
	result := old()
	if p.sample.Transcript != "" {
		t.Fatal("cancelled command handed over any transcript")
	}
	_, next := m.Update(result)
	if next == nil {
		t.Fatal("newest eligible turn did not start after the old predictor returned")
	}
	m.Update(next())
	if p.sample.TurnID != 2 || !strings.Contains(p.sample.Transcript, "继续主会话。") ||
		!strings.Contains(ansi.Strip(m.View().Content), p.text) {
		t.Fatalf("wrong resumed prediction sample or display: %#v", p.sample)
	}
}
