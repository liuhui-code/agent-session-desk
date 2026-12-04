package terminal

import (
	"context"
	"net"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type ViewportState = CommandState

const (
	ViewportNotSent ViewportState = iota
	ViewportApplied
	ViewportRejected
	ViewportUncertain
)

// ViewportResult describes the original size operation, not input delivery or
// Agent consumption. Cols/Rows are effective pane dimensions under native policy.
type ViewportResult struct {
	State               ViewportState
	RequestID, Sequence uint64
	Cols, Rows          uint16
	NativeCalls         uint32
	CreditReturned      bool
	Reason              string
}

// OpenPSMuxV2Viewport selects only the explicit partial candidate, never Dial.
func OpenPSMuxV2Viewport(ctx context.Context, conn net.Conn, opts PSMuxOptions, offered wirev2.Features) (*PSMuxV2View, *wirev2.DecodedView, error) {
	return openPSMuxV2(ctx, conn, opts, offered, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.Viewport)
}

// ResizeViewport invalidates the old grid. After the result and credit, callers
// must obtain and apply a fresh Checkpoint and Acknowledge it before more input.
// Cancellation never retries or rolls back a possibly applied native operation.
func (c *PSMuxV2View) ResizeViewport(ctx context.Context, cols, rows uint16) (ViewportResult, error) {
	c.mu.Lock()
	op, e := c.reserveInputDataLocked(ctx, "resize", "", cols, rows)
	c.mu.Unlock()
	if e != nil {
		return ViewportResult{State: ViewportNotSent}, e
	}
	_, e = c.wait(ctx, op)
	c.mu.Lock()
	r := op.viewportResult
	r.RequestID, r.Sequence, r.CreditReturned = op.id, op.inputSeq, op.inputCredited
	if !op.inputFinal && op.started {
		r.State = ViewportUncertain
	}
	c.mu.Unlock()
	return r, e
}

func (c *PSMuxV2View) viewportReceiptLocked(r wirev2.ViewportReply) error {
	op := c.opLocked(r.RequestID)
	if !c.inputs.viewport || r.Binding != c.scope.Binding || op == nil || op.mutation != v2ViewportMutation || !op.started || op.inputSeq != r.Sequence || op.inputFinal || op.inputReceived {
		return wirev2.NewFailure("viewport", "receipt-order", 0, 0, nil)
	}
	op.inputFinal = true
	op.viewportResult = ViewportResult{State: ViewportApplied, Cols: r.Cols, Rows: r.Rows, NativeCalls: r.NativeCalls}
	op.phase, op.deadline = "input-credit", time.Now().Add(5*time.Second)
	c.controlEvidenceLocked(time.Now())
	c.notify()
	return nil
}
