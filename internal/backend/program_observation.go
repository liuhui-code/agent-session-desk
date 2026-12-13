package backend

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func (b *Backend) SupportsProgramObservation() bool { return b.kind == "psmux" }

// ObserveProgram reads fixed scalars from the original live pane. It never
// attaches/resizes, captures text, drains events, writes metadata or sends input.
func (b *Backend) ObserveProgram(ctx context.Context, s session.Session) (terminal.ProgramObservation, error) {
	var none terminal.ProgramObservation
	if !b.SupportsProgramObservation() {
		return none, errors.New("native program observation unavailable")
	}
	before, e := b.validateTarget(ctx, s)
	if e != nil {
		return none, e
	}
	if before.Command != s.Command {
		return none, errors.New("original launch identity changed")
	}
	out, e := b.run(ctx, 512, b.paneArgs(s.BackendID, before.PaneID, "display-message", "-p", "#{pane_dead}|#{asd_program_observation}")...)
	if e != nil {
		return none, e
	}
	after, e := b.validateTarget(ctx, s)
	if e != nil || after != before {
		return none, errors.New("original pane changed during program observation")
	}
	live, e := b.run(ctx, 128, b.paneArgs(s.BackendID, before.PaneID, "display-message", "-p", "#{pane_id}|#{pane_dead}")...)
	if e != nil || live.truncated || strings.TrimSpace(live.text) != before.PaneID+"|0" {
		return none, errors.New("original pane ended during program observation")
	}
	fields := strings.Fields(strings.TrimSpace(out.text))
	if out.truncated || len(fields) != 11 || fields[0] != "0|ASD-OBS-1" || fields[1] != before.PaneID {
		return none, errors.New("native program observation unavailable")
	}
	var v [9]uint64
	for i := range v {
		v[i], e = strconv.ParseUint(fields[i+2], 10, 64)
		if e != nil {
			return none, errors.New("invalid native program observation")
		}
	}
	return wirev2.ProgramObservationValues(v)
}
