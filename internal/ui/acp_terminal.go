package ui

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/prediction"
)

// ACPConversation is the original managed pane's main conversation.
type ACPConversation interface {
	ID() string
	Prompt(context.Context, string) (string, error)
	Done() <-chan struct{}
	Close() error
}

// RunACPTerminal owns one draft and one conversation for the lifetime of the
// managed pane. An optional predictor has no reference to the conversation.
func RunACPTerminal(ctx context.Context, in io.Reader, out io.Writer, open func(context.Context) (ACPConversation, error), provider prediction.Provider) error {
	ctx, cancel := context.WithCancel(ctx)
	m := newACPTerminal(ctx, open, provider)
	defer func() {
		cancel()
		if m.main != nil {
			_ = m.main.Close()
		}
		if m.job != nil {
			timer := time.NewTimer(4 * time.Second)
			defer timer.Stop()
			select {
			case <-m.job.done:
			case <-timer.C:
			}
		}
	}()
	_, err := tea.NewProgram(m, tea.WithContext(ctx), tea.WithInput(in), tea.WithOutput(out)).Run()
	return err
}

const (
	acpTerminalTurnLimit  = 8
	acpSuggestionLifetime = 20 * time.Second
)

type acpTerminalModel struct {
	ctx        context.Context
	open       func(context.Context) (ACPConversation, error)
	provider   prediction.Provider
	main       ACPConversation
	sessionID  string
	sessionTag string
	draft      textinput.Model
	tokens     designTokens

	width, height                 int
	focused, busy, opening, ended bool
	requests, completed, revision uint64
	status                        string
	turns                         []acpTerminalTurn
	waiting                       *acpTerminalReady
	job                           *acpTerminalPredictionJob
	candidate                     *acpTerminalCandidate
	copyText                      func(context.Context, string) error
	copying                       bool
	copyNotice                    string
}

type acpTerminalOpened struct {
	main ACPConversation
	err  error
}

type acpTerminalClosed struct{}

type acpTerminalTurn struct {
	number, revision uint64
	input, answer    string
	err              error
}

type acpTerminalRevision struct {
	sessionID            string
	turn, context, input uint64
	width, height        int
}

type acpTerminalReady struct {
	revision acpTerminalRevision
	sample   prediction.Conversation
}

type acpTerminalPredictionJob struct {
	revision acpTerminalRevision
	cancel   context.CancelFunc
	done     chan struct{}
}

type acpTerminalPrediction struct {
	revision acpTerminalRevision
	text     string
	err      error
}

type acpTerminalCandidate struct {
	revision acpTerminalRevision
	text     string
	expires  time.Time
}

type acpTerminalExpiry struct{ expires time.Time }

func newACPTerminal(ctx context.Context, open func(context.Context) (ACPConversation, error), provider prediction.Provider) *acpTerminalModel {
	t := defaultDesignTokens()
	draft := textinput.New()
	draft.Prompt = t.rename.prompt
	draft.CharLimit = prediction.MaxConversationDraft
	draft.SetStyles(searchInputStyles(t))
	draft.SetVirtualCursor(false)
	draft.KeyMap.Paste.SetEnabled(false)
	draft.KeyMap.AcceptSuggestion.SetEnabled(false)
	draft.KeyMap.NextSuggestion.SetEnabled(false)
	draft.KeyMap.PrevSuggestion.SetEnabled(false)
	_ = draft.Focus()
	return &acpTerminalModel{
		ctx: ctx, open: open, provider: provider, draft: draft, tokens: t, opening: true, focused: true,
		copyText: copyACPTerminalText,
	}
}

func (m *acpTerminalModel) Init() tea.Cmd {
	ctx, open := m.ctx, m.open
	return func() tea.Msg {
		main, err := open(ctx)
		if err != nil {
			return acpTerminalOpened{err: err}
		}
		if ctx.Err() != nil && main != nil {
			_ = main.Close()
			return acpTerminalOpened{err: ctx.Err()}
		}
		return acpTerminalOpened{main: main}
	}
}

func (m *acpTerminalModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case acpTerminalOpened:
		return m, m.opened(msg)
	case acpTerminalClosed:
		m.closeSession()
	case acpTerminalTurn:
		return m, m.finishTurn(msg)
	case acpTerminalPrediction:
		return m, m.predictionResult(msg)
	case acpTerminalCopied:
		m.copying = false
		m.copyNotice = "Suggestion copied"
		if msg.err != nil {
			m.copyNotice = "Clipboard unavailable"
		}
	case acpTerminalExpiry:
		if m.candidate != nil && m.candidate.expires.Equal(msg.expires) {
			m.candidate = nil
		}
	case tea.WindowSizeMsg:
		if m.width != msg.Width || m.height != msg.Height {
			m.invalidatePrediction()
			m.width, m.height = msg.Width, msg.Height
			sizeInput(&m.draft, m.width)
		}
	case tea.BlurMsg:
		m.focused = false
		m.invalidatePrediction()
	case tea.FocusMsg:
		m.focused = true
	case tea.KeyPressMsg:
		return m, m.key(msg)
	case tea.PasteMsg:
		return m, m.edit(msg)
	}
	return m, nil
}

func (m *acpTerminalModel) opened(msg acpTerminalOpened) tea.Cmd {
	m.opening = false
	if msg.err != nil || msg.main == nil || msg.main.ID() == "" {
		m.status = "Cannot open ACP session | Check adapter, sign-in and profile"
		return nil
	}
	m.main = msg.main
	m.sessionID = msg.main.ID()
	id := sha256.Sum256([]byte(m.sessionID))
	m.sessionTag = fmt.Sprintf("%x", id[:4])
	m.status = "Ready"
	done, ctx := msg.main.Done(), m.ctx
	return func() tea.Msg {
		select {
		case <-done:
			return acpTerminalClosed{}
		case <-ctx.Done():
			return nil
		}
	}
}

func (m *acpTerminalModel) live() bool {
	if m.sessionID == "" || m.ended {
		return false
	}
	select {
	case <-m.main.Done():
		return false
	default:
		return true
	}
}

func (m *acpTerminalModel) closeSession() {
	m.ended, m.busy = true, false
	m.status = "ACP session ended"
	m.invalidatePrediction()
}

func (m *acpTerminalModel) key(msg tea.KeyPressMsg) tea.Cmd {
	switch msg.String() {
	case "ctrl+c":
		m.invalidatePrediction()
		return tea.Quit
	case "enter":
		return m.submit()
	case "f2":
		if m.validCandidate() && ansi.StringWidth(m.candidate.text) <= m.suggestionWidth() {
			m.draft.SetValue(m.candidate.text)
			m.draft.CursorEnd()
			m.invalidatePrediction()
		}
		return nil
	case "f3":
		return m.copySuggestion()
	default:
		return m.edit(msg)
	}
}

func (m *acpTerminalModel) edit(msg tea.Msg) tea.Cmd {
	m.invalidatePrediction()
	var cmd tea.Cmd
	m.draft, cmd = m.draft.Update(msg)
	return cmd
}

func (m *acpTerminalModel) submit() tea.Cmd {
	m.invalidatePrediction()
	text := m.draft.Value()
	if m.busy || !m.live() || strings.TrimSpace(text) == "" {
		return nil
	}
	if len(text) > prediction.MaxConversationDraft {
		m.status = fmt.Sprintf("Draft exceeds %d bytes", prediction.MaxConversationDraft)
		return nil
	}
	m.busy = true
	m.requests++
	m.draft.SetValue("")
	m.status = "Waiting for ACP"
	main, ctx := m.main, m.ctx
	turn := acpTerminalTurn{number: m.requests, revision: m.revision, input: text}
	return func() tea.Msg {
		turn.answer, turn.err = main.Prompt(ctx, text)
		return turn
	}
}

func (m *acpTerminalModel) finishTurn(turn acpTerminalTurn) tea.Cmd {
	if !m.busy || turn.number != m.requests {
		return nil
	}
	m.busy = false
	turn.answer = terminalACPText(turn.answer)
	m.remember(turn)
	if !m.live() {
		m.closeSession()
		return nil
	}
	if turn.err != nil {
		m.status = "ACP turn failed"
		return nil
	}
	m.completed++
	m.status = "Turn complete"
	if m.provider != nil && turn.revision == m.revision && strings.TrimSpace(turn.answer) != "" && m.readyForPrediction() {
		m.waiting = &acpTerminalReady{
			revision: m.predictionRevision(),
			sample:   prediction.Conversation{TurnID: turn.number, Version: m.completed, Transcript: m.predictionTranscript()},
		}
		return m.startPrediction()
	}
	return nil
}
