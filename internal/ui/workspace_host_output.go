package ui

import (
	"context"
	"io"
	"math"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/hostclipboard"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type workspaceHostClipboard struct {
	generation uint64
	intent     *terminal.HostClipboardIntent
	err        error
}

// ObserveHostOutput must be called before Program.Run; pass its result as
// WithOutput. Close the Model after Run returns, including abnormal exits.
// Reliable effects are disabled without this physical output boundary.
func (m *Model) ObserveHostOutput(writer io.Writer) io.Writer {
	if m.clipboard.output != nil {
		panic("host output already attached")
	}
	m.clipboard.output = hostclipboard.NewOutput(writer)
	return m.clipboard.output.Writer()
}
func (m *Model) closeHostOutput() {
	if m.clipboard.output != nil {
		m.clipboard.output.Close()
	}
	if r := m.clipboard.inflight; r != nil && (r.ticket != nil || r.intent != nil) {
		_ = r.finish()
	}
}
func (r *hostClipboardRequest) finish() error {
	r.once.Do(func() {
		outcome := terminal.EventRejected
		if r.ticket != nil {
			r.err = r.ticket.Wait()
			outcome = terminal.EventRequestSent
			if r.err != nil {
				outcome = terminal.EventFailed
			}
		}
		if r.intent != nil {
			ctx, stop := context.WithTimeout(context.Background(), 3*time.Second)
			e := r.intent.Complete(ctx, outcome)
			stop()
			if r.err == nil && e != nil {
				r.err = hostclipboard.ErrOutput
			}
		}
		if r.memory != nil {
			r.memory.Release()
			r.memory = nil
		}
	})
	return r.err
}
func (r *hostClipboardRequest) finishMessage() tea.Msg {
	return workspaceClipboardSent{token: r.token, err: r.finish()}
}
func (m *Model) readWorkspaceHostClipboard(source terminal.HostClipboardSource) tea.Cmd {
	if m.clipboard.output == nil {
		return nil
	}
	w := m.workspace
	if w.pendingHost != nil {
		return nil
	}
	if consumer, ok := source.(terminal.HostClipboardConsumer); ok {
		if consumer.EnableHostClipboard(w.target) != nil {
			return nil
		}
	}
	generation := w.generation
	ctx, cancel := context.WithCancel(w.ctx)
	w.clipboardCancel, w.clipboardGeneration = cancel, generation
	w.clipboardReading = true
	return func() tea.Msg {
		defer cancel()
		i, e := source.NextHostClipboard(ctx)
		return workspaceHostClipboard{generation, i, e}
	}
}
func (m *Model) resumeWorkspaceHostClipboard() tea.Cmd {
	if consumer, ok := m.workspace.conn.(terminal.HostClipboardConsumer); ok && consumer.HostClipboardReadReady() {
		return m.readWorkspaceClipboard()
	}
	return nil
}
func (m *Model) submitReliableClipboard(i *terminal.HostClipboardIntent) tea.Cmd {
	w := m.workspace
	if m.clipboard.inflight != nil || m.clipboard.serial == math.MaxUint64 || i == nil || i.Target() != w.target {
		return nil
	}
	m.clipboard.serial++
	r := &hostClipboardRequest{token: m.clipboard.serial, generation: w.generation, intent: i, notice: "Copy request sent to the terminal"}
	m.clipboard.inflight = r
	text, e := i.Claim(w.target)
	if e == nil && m.clipboard.output != nil {
		r.memory, e = i.ReserveHostOutput(hostclipboard.OutputCost(len(text)))
		if e == nil {
			r.ticket, e = m.clipboard.output.Prepare(text)
		}
	}
	if e != nil || r.ticket == nil {
		r.err = hostclipboard.ErrOutput
		return r.finishMessage
	}
	m.status = "Sending copy request…"
	// The only bytes are our generated, validated OSC52. The wait does not
	// block Update and does not complete until the original host Write exits.
	return tea.Sequence(tea.Raw(r.ticket.Sequence()), r.finishMessage)
}
func (m *Model) workspaceHostClipboardEvent(msg tea.Msg) (tea.Cmd, bool) {
	event, ok := msg.(workspaceHostClipboard)
	if !ok {
		return nil, false
	}
	w := m.workspace
	if event.generation != w.generation || w.conn == nil {
		return nil, true
	}
	w.clipboardReading = false
	if event.err != nil {
		if event.err != terminal.ErrHostClipboardUnavailable {
			m.status = "Reliable copy channel unavailable; reconnect"
		}
		return nil, true
	}
	if event.intent == nil || event.intent.Target() != w.target {
		return nil, true
	}
	if cmd, handled := m.interceptSelectionQuote(event.intent, func() tea.Cmd { return m.queueReliableClipboard(event.intent) }); handled {
		return cmd, true
	}
	return m.queueReliableClipboard(event.intent), true
}

// A previously held unrelated yank must re-enter the same bounded pending
// slot as an ordinary event if another host effect started in the meantime.
func (m *Model) queueReliableClipboard(intent *terminal.HostClipboardIntent) tea.Cmd {
	w := m.workspace
	if m.clipboard.inflight != nil || w.visibleCopy != nil {
		w.pendingHost = intent
		return nil
	}
	return m.submitReliableClipboard(intent)
}
