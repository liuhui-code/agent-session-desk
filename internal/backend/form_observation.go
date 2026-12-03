package backend

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func (b *Backend) SupportsFormObservation() bool { return b.kind == "psmux" }

// ObserveLiveForm captures only the original pane's live visible parser grid.
// No history, attach, resize, copy action, dump-state, clipboard/bell drain or
// persistence. Metadata, pane liveness and geometry must agree before/after.
func (b *Backend) ObserveLiveForm(ctx context.Context, s session.Session) (session.Preview, error) {
	if !b.SupportsFormObservation() {
		return session.Preview{}, errors.New("live form observation requires the pinned psmux backend")
	}
	r, err := b.validateTarget(ctx, s)
	if err != nil {
		return session.Preview{}, err
	}
	if r.Command != s.Command {
		return session.Preview{}, errors.New("original launch identity changed")
	}
	geometry, err := b.formGeometry(ctx, s.BackendID, r.PaneID)
	if err != nil {
		return session.Preview{}, err
	}
	// Positive inclusive coordinates use the live-grid path and preserve all
	// rows, including blank ones. A short/empty parser reply is not absence.
	out, err := b.run(ctx, terminal.MaxFormScanBytes, b.paneArgs(s.BackendID, r.PaneID, "capture-pane", "-p", "-S", "0", "-E", strconv.Itoa(geometry[1]-1))...)
	if err != nil {
		return session.Preview{}, err
	}
	after, err := b.validateTarget(ctx, s)
	if err != nil {
		return session.Preview{}, err
	}
	next, err := b.formGeometry(ctx, s.BackendID, r.PaneID)
	if err != nil || after != r || next != geometry {
		return session.Preview{}, errors.New("original pane changed during live form observation")
	}
	if out.truncated || !utf8.ValidString(out.text) {
		return session.Preview{Truncated: true}, nil
	}
	if !strings.HasSuffix(out.text, "\n") || strings.Count(out.text, "\n") != geometry[1] {
		return session.Preview{}, errors.New("live form observation did not contain the complete visible grid")
	}
	return session.Preview{Text: out.text}, nil
}

func (b *Backend) formGeometry(ctx context.Context, name, pane string) ([2]int, error) {
	out, err := b.run(ctx, maxControlBytes, b.paneArgs(name, pane, "display-message", "-p", "#{pane_id}|#{pane_dead}|#{pane_width}|#{pane_height}")...)
	if err != nil {
		return [2]int{}, err
	}
	p := strings.Split(strings.TrimSpace(out.text), "|")
	if out.truncated || len(p) != 4 || p[0] != pane || p[1] != "0" {
		return [2]int{}, errors.New("original live pane unavailable")
	}
	w, e1 := strconv.Atoi(p[2])
	h, e2 := strconv.Atoi(p[3])
	if e1 != nil || e2 != nil || w < 1 || w > terminal.MaxWidth || h < 1 || h > terminal.MaxHeight {
		return [2]int{}, errors.New("live form pane exceeds observation bounds")
	}
	return [2]int{w, h}, nil
}
