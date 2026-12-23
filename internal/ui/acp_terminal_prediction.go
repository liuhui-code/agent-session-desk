package ui

import (
	"context"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/prediction"
)

func (m *acpTerminalModel) invalidatePrediction() {
	m.revision++
	m.candidate = nil
	m.waiting = nil
	m.copyNotice = ""
	if m.job != nil {
		m.job.cancel()
	}
}

func (m *acpTerminalModel) predictionRevision() acpTerminalRevision {
	return acpTerminalRevision{
		sessionID: m.sessionID, turn: m.requests, context: m.completed,
		input: m.revision, width: m.width, height: m.height,
	}
}

func (m *acpTerminalModel) suggestionWidth() int {
	return max(0, m.width-ansi.StringWidth(m.draft.Prompt)-1)
}

func (m *acpTerminalModel) readyForPrediction() bool {
	return m.focused && m.live() && !m.busy && m.draft.Value() == "" && m.height >= 2 && m.suggestionWidth() > 0
}

func (m *acpTerminalModel) startPrediction() tea.Cmd {
	if m.job != nil || m.waiting == nil {
		return nil
	}
	ready := *m.waiting
	m.waiting = nil
	ctx, cancel := context.WithTimeout(m.ctx, prediction.ACPTimeout)
	job := &acpTerminalPredictionJob{revision: ready.revision, cancel: cancel, done: make(chan struct{})}
	m.job = job
	provider, done := m.provider, m.main.Done()
	return func() tea.Msg {
		defer close(job.done)
		select {
		case <-done:
			return acpTerminalPrediction{revision: ready.revision, err: context.Canceled}
		default:
		}
		if err := ctx.Err(); err != nil {
			return acpTerminalPrediction{revision: ready.revision, err: err}
		}
		text, err := provider.Predict(ctx, ready.sample)
		if err == nil {
			err = ctx.Err()
		}
		return acpTerminalPrediction{revision: ready.revision, text: text, err: err}
	}
}

func (m *acpTerminalModel) predictionResult(msg acpTerminalPrediction) tea.Cmd {
	if m.job == nil || m.job.revision != msg.revision {
		return nil
	}
	m.job.cancel()
	m.job = nil
	if msg.err != nil || msg.revision != m.predictionRevision() || !m.readyForPrediction() ||
		prediction.ValidateText(msg.text) != nil || ansi.StringWidth(msg.text) == 0 {
		return m.startPrediction()
	}
	expires := time.Now().Add(acpSuggestionLifetime)
	m.candidate = &acpTerminalCandidate{revision: msg.revision, text: msg.text, expires: expires}
	return tea.Tick(time.Until(expires), func(time.Time) tea.Msg {
		return acpTerminalExpiry{expires: expires}
	})
}

func (m *acpTerminalModel) validCandidate() bool {
	return m.candidate != nil && m.readyForPrediction() &&
		m.candidate.revision == m.predictionRevision() && time.Now().Before(m.candidate.expires)
}

func (m *acpTerminalModel) predictionTranscript() string {
	const maxContextBytes = 8 << 10
	parts := make([]string, 0, len(m.turns))
	remaining := maxContextBytes
	for i := len(m.turns) - 1; i >= 0; i-- {
		t := m.turns[i]
		if t.err != nil || strings.TrimSpace(t.answer) == "" {
			continue
		}
		part := "用户：" + acpPrefix(t.input, 2048) + "\n助手：" + acpPrefix(t.answer, 4096) + "\n"
		if len(part) > remaining {
			break
		}
		parts = append(parts, part)
		remaining -= len(part)
	}
	slices.Reverse(parts)
	return strings.Join(parts, "")
}

func acpPrefix(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	for !utf8.RuneStart(text[limit]) {
		limit--
	}
	return text[:limit]
}
