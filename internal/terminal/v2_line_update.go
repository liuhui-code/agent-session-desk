package terminal

import (
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"net"
)

// OpenPSMuxV2LineDelta is an explicit interactive candidate, never the default
// selector. Callers must obtain the actual offer and bind local Run authority.
func OpenPSMuxV2LineDelta(ctx context.Context, conn net.Conn, opts PSMuxOptions, offered wirev2.Features) (*PSMuxV2View, *wirev2.DecodedView, error) {
	selected := wirev2.BaseFeatures | wirev2.InputReceipt | wirev2.CopyState | wirev2.LineDelta
	selected |= offered & (wirev2.Viewport | wirev2.CopyInteraction | wirev2.CopyPointer | wirev2.ProgramMouse | wirev2.Wheel | wirev2.ViewNotify)
	return openPSMuxV2(ctx, conn, opts, offered, selected)
}

type ViewTransferStats struct{ Checkpoints, Deltas, JSONBytes, Resyncs, Ignored uint64 }

func (c *PSMuxV2View) ViewTransferStats() ViewTransferStats {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.viewStats
}

// Update may use a delta only when selected and the current view was ACKed.
// Checkpoint always requests a full image; mutation rebuilding uses it too.
func (c *PSMuxV2View) Update(ctx context.Context) (*wirev2.DecodedView, error) {
	op, err := c.reserve(ctx, v2Update, 0, 0, 0)
	if err != nil {
		return nil, err
	}
	return c.wait(ctx, op)
}

func (c *PSMuxV2View) reconstructLineView(op *v2Operation, v *wirev2.DecodedView) (*wirev2.DecodedView, error) {
	h := v.Header()
	if !h.Delta {
		return v, nil
	}
	c.mu.Lock()
	valid := !c.closed && c.lineDelta && op.deltaUpdate && c.pendingView == op && h.Epoch == c.epoch && h.BaseSeq == c.seq && c.baseline != nil
	base := c.baseline
	if valid {
		valid = base.Retain()
	}
	c.mu.Unlock()
	if !valid {
		v.Release()
		return nil, wirev2.NewFailure("line-update", "baseline-or-negotiation", 0, 0, nil)
	}
	defer base.Release()
	next, err := wirev2.ApplyLineDelta(base, v)
	v.Release()
	return next, err
}
