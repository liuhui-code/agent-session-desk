package backend

import (
	"context"
	"errors"
	"net"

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
	if err := b.prepareSelectionCopy(ctx, s); err != nil {
		return nil, err
	}
	return openPSMuxV2(ctx, dial, options, offer)
}

// Ordinary OpenTerminal uses this policy boundary. Capability absence is the
// only fallback; malformed offers and failed authenticated binds stay errors.
func openTerminalTransport(ctx context.Context, dial func(context.Context) (net.Conn, error), options terminal.PSMuxOptions, preferV2 bool, prepare ...func() error) (terminal.Connection, error) {
	if preferV2 {
		offer, err := terminal.ProbePSMuxTransport(ctx, dial, options)
		if err != nil {
			return nil, err
		}
		if offer.Protocol == terminal.PSMuxV2 {
			required := wirev2.BaseFeatures | wirev2.InputReceipt | wirev2.Viewport | wirev2.CopyState
			if !offer.Features.Supports(required) {
				return nil, errors.New("runtime v2 offer lacks the required terminal contract")
			}
			for _, setup := range prepare {
				if err := setup(); err != nil {
					return nil, err
				}
			}
			return openPSMuxV2(ctx, dial, options, offer)
		}
		client, err := terminal.DialPSMuxV1Offer(ctx, dial, options, offer)
		if err != nil {
			return nil, err
		}
		return client, nil
	}
	client, err := terminal.DialPSMux(ctx, dial, options)
	if err != nil {
		return nil, err
	}
	return client, nil
}

func openPSMuxV2(ctx context.Context, dial func(context.Context) (net.Conn, error), options terminal.PSMuxOptions, offer terminal.PSMuxTransportOffer) (terminal.Connection, error) {
	required := wirev2.BaseFeatures | wirev2.InputReceipt | wirev2.Viewport | wirev2.CopyState
	if options.SessionID == "" || options.RunID == "" || !offer.Features.Supports(required) {
		return nil, errors.New("runtime v2 offer lacks the required terminal contract")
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
	return terminal.NewPSMuxV2Connection(core, first, options.SessionID, options.RunID)
}
