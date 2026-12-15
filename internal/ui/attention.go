package ui

import (
	"context"
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/liuhui-code/agent-session-desk/internal/formwatch"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

type attentionService interface {
	OpenAttention(context.Context, string, int64) (session.AttentionItem, error)
}
type attentionState struct {
	read                 attentionReadState
	sampling             formSampling
	observedAt           time.Time
	forms                formwatch.Tracker
	reported             []session.AttentionItem
	center, centerIntent *attentionCenter
	items                []session.AttentionItem
	last                 string
	opening              *session.AttentionItem
	busy                 bool
}
type attentionOpened struct {
	request *session.AttentionItem
	item    session.AttentionItem
	err     error
}

func (m *Model) nextAttention() tea.Cmd {
	if _, ok := m.service.(attentionService); !ok || m.attention.busy || len(m.attention.items) == 0 {
		return nil
	}
	now := time.Now()
	snapshot := m.attentionSnapshotAt(now)
	if snapshot.Freshness != session.ObservationFresh {
		m.status = "Reminder observation unavailable; refresh before opening"
		return m.loadSessions()
	}
	items := m.attention.items
	start := 0
	for i, item := range items {
		if item.ID == m.attention.last {
			start = (i + 1) % len(items)
		}
	}
	index := -1
	for n := range items {
		i := (start + n) % len(items)
		if !snapshot.CanNavigate(items[i], now) {
			continue
		}
		if index < 0 {
			index = i
		}
		if items[i].ViewedAt == nil {
			index = i
			break
		}
	}
	if index < 0 {
		return nil
	}
	item := items[index]
	return m.beginAttention(item)
}

func (m *Model) openAttention() tea.Cmd {
	request := m.attention.opening
	item := *request
	m.workspace.transition = workspaceAttention
	if item.Inferred || item.TerminalReported {
		return m.openInferredAttention(item)
	}
	ctx, service := m.ctx, m.service.(attentionService)
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		item, err := service.OpenAttention(ctx, item.ID, item.Version)
		return attentionOpened{item: item, err: err, request: request}
	}
}

func (m *Model) attentionEvent(msg tea.Msg) (tea.Cmd, bool) {
	if r, ok := msg.(formReceipt); ok {
		m.acceptFormReceipt(r)
		return nil, true
	}
	result, ok := msg.(attentionOpened)
	if !ok {
		return nil, false
	}
	if !m.attention.busy || result.request != m.attention.opening {
		return nil, true
	}
	intent := m.attention.opening
	m.attention.busy, m.attention.opening = false, nil
	m.workspace.transition = workspaceIdle
	valid := false
	for _, current := range m.attention.items {
		if current.ID == intent.ID && current.Version == intent.Version && current.State == "pending" {
			valid = true
		}
	}
	item := result.item
	now := time.Now()
	if result.err != nil || !valid || !m.attentionSnapshotAt(now).CanNavigate(item, now) || item.ID != intent.ID || item.Version != intent.Version || item.State != "pending" || !item.TerminalAvailable || !sameRun(item.Source, intent.Source) || item.Source.BackendID != intent.Source.BackendID {
		m.status = "Reminder changed or original terminal unavailable; refresh and check again"
		return tea.Batch(m.connectWorkspace(), m.loadSessions()), true
	}
	for i := range m.attention.items {
		if m.attention.items[i].ID == item.ID {
			m.attention.items[i] = item
			for j := range m.attention.reported {
				if m.attention.reported[j].ID == item.ID {
					m.attention.reported[j] = item
				}
			}
		}
	}
	m.attention.last = item.ID
	m.publishAttention()
	w := m.workspace
	index := -1
	for i := range w.tabs {
		if sameRun(w.tabs[i].session, item.Source) {
			index = i
			w.tabs[i].session = item.Source
			w.tabs[i].live = true
			break
		}
	}
	if index < 0 {
		w.nextID++
		w.tabs = append(w.tabs, workspaceTab{viewID: w.nextID, session: item.Source, live: true})
		index = len(w.tabs) - 1
	}
	w.focused = true
	cmd := m.activateWorkspaceNow(index)
	if m.attentionFocus != nil && !m.attentionFocus() {
		m.status = "Pending item opened; bring the original workbench window to the foreground"
	}
	return cmd, true
}

func (m *Model) sessionNeedsAttention(target session.Session) bool {
	for _, item := range m.attention.items {
		if item.ReminderDue(time.Now()) && sameRun(item.Source, target) {
			return true
		}
	}
	return false
}

// The existing top margin hosts the reminder; terminal geometry never changes.
func (m *Model) attentionHeader() (string, int, int) {
	g := m.workspaceGeometry()
	if len(m.attention.items) == 0 || g.bodyY == 0 || g.bodyWidth == 0 {
		return "", 0, 0
	}
	due := 0
	for _, item := range m.attention.items {
		if item.ReminderDue(time.Now()) {
			due++
		}
	}
	text := fmt.Sprintf(m.tokens.attention.label, due)
	if snoozed := len(m.attention.items) - due; snoozed > 0 {
		text += fmt.Sprintf(m.tokens.attention.snoozedLabel, snoozed)
	}
	observation := m.attentionSnapshotAt(time.Now())
	uncertain := observation.Freshness != session.ObservationFresh
	for _, item := range m.attention.items {
		uncertain = uncertain || !observation.TargetAvailable(item)
	}
	if uncertain {
		text += m.tokens.attention.uncertain
	}
	if m.workspace != nil && len(m.workspace.bindings.Overrides) > 0 {
		text = strings.ReplaceAll(text, "Alt+A", m.keyLabel("workspace", "attention"))
		text = strings.ReplaceAll(text, "Alt+N", m.keyLabel("workspace", "next_attention"))
	}
	left, width := g.bodyX, g.bodyWidth
	if _, _, buttonWidth := m.workspaceAddButton(); buttonWidth > 0 {
		reserved := buttonWidth + lipgloss.Width(m.tokens.itemGap())
		left += reserved
		width = max(0, width-reserved)
	}
	text = cellTruncate(text, width, "")
	return text, left, g.bodyY - 1
}

func (m *Model) renderAttentionHeader(frame string) string {
	text, x, y := m.attentionHeader()
	if text == "" {
		return frame
	}
	lines := strings.Split(frame, "\n")
	// Preserve the separate + surface to the left of this reminder.
	lines[y] = ansi.Cut(lines[y], 0, x) + m.styles.attention.Render(text) + strings.Repeat(" ", max(0, m.width-x-lipgloss.Width(text)))
	return strings.Join(lines, "\n")
}

func (m *Model) attentionHeaderHit(x, y int) bool {
	text, left, top := m.attentionHeader()
	return text != "" && y == top && x >= left && x < left+lipgloss.Width(text)
}
