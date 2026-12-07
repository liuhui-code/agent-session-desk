package terminal_test

import (
	"context"
	"errors"
	"net"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestNegotiatedV1OfferRejectsInvalidOrCancelledBeforeConnecting(t *testing.T) {
	opts := terminal.PSMuxOptions{Key: "synthetic", Session: "owned", Pane: 0, Width: 80, Height: 24}
	calls := 0
	dial := func(context.Context) (net.Conn, error) { calls++; return nil, errors.New("unexpected dial") }
	for _, offer := range []terminal.PSMuxTransportOffer{
		{}, {Protocol: terminal.PSMuxV2, Features: wirev2.BaseFeatures},
		{Protocol: terminal.PSMuxLegacy, Features: wirev2.BaseFeatures},
	} {
		c, e := terminal.DialPSMuxV1Offer(context.Background(), dial, opts, offer)
		if c != nil || e == nil {
			t.Fatal("invalid offer accepted", offer)
		}
	}
	bad := opts
	bad.Width = 0
	if c, e := terminal.DialPSMuxV1Offer(context.Background(), dial, bad, terminal.PSMuxTransportOffer{Protocol: terminal.PSMuxLegacy}); c != nil || e == nil {
		t.Fatal("invalid viewport reached wire")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if c, e := terminal.DialPSMuxV1Offer(ctx, dial, opts, terminal.PSMuxTransportOffer{Protocol: terminal.PSMuxCompact}); c != nil || !errors.Is(e, context.Canceled) {
		t.Fatal("cancelled bind reached wire", e)
	}
	if calls != 0 {
		t.Fatal("invalid or cancelled offer opened an endpoint", calls)
	}
}
