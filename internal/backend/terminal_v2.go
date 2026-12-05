package backend

import (
	"context"
	"errors"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

// Explicit candidate entry. Runtime/profile and default selector remain
// unchanged. This never attaches via an unsupported runtime or starts a Run.
func (b *Backend) OpenTerminalV2Candidate(ctx context.Context, s session.Session, width, height int) (terminal.Connection, error) {
	if s.ID == "" || s.RunID == "" {
		return nil, errors.New("candidate terminal requires original Session and Run")
	}
	dial, options, e := b.terminalEndpoint(ctx, s, width, height)
	if e != nil {
		return nil, e
	}
	offer, e := terminal.ProbePSMuxTransport(ctx, dial, options)
	if e != nil {
		return nil, e
	}
	required := wirev2.BaseFeatures | wirev2.InputReceipt | wirev2.Viewport | wirev2.CopyState
	if offer.Protocol != terminal.PSMuxV2 || !offer.Features.Supports(required) {
		return nil, errors.New("runtime does not provide the explicit v2 candidate")
	}
	conn, e := dial(ctx)
	if e != nil {
		return nil, errors.New("could not connect to candidate terminal endpoint")
	}
	open := terminal.OpenPSMuxV2CopyState
	if offer.Features&wirev2.ProgramMouse != 0 {
		open = terminal.OpenPSMuxV2Mouse
	}
	if offer.Features&wirev2.CopyInteraction != 0 {
		open = terminal.OpenPSMuxV2CopyInteraction
	}
	if offer.Features&wirev2.CopyPointer != 0 {
		open = terminal.OpenPSMuxV2CopyPointer
	}
	if offer.Features&wirev2.Wheel != 0 {
		open = terminal.OpenPSMuxV2Wheel
	}
	if offer.Features&wirev2.LineDelta != 0 {
		open = terminal.OpenPSMuxV2LineDelta
	}
	core, first, e := open(ctx, conn, options, offer.Features)
	if e != nil {
		return nil, e
	}
	return terminal.NewPSMuxV2Connection(core, first, string(s.ID), string(s.RunID))
}
