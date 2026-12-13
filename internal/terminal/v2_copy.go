package terminal

import (
	"context"
	"net"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type CopyStateResult struct {
	State               CommandState
	RequestID, Sequence uint64
	YankEventID         uint64
	Cols, Rows          uint16
	CopyMode            bool
	ScrollOffset        uint64
	CreditReturned      bool
	Reason              string
}

// OpenPSMuxV2CopyState is explicit and partial; optional offered viewport support
// is selected only because this candidate implements it. Dial remains unchanged.
func OpenPSMuxV2CopyState(ctx context.Context, conn net.Conn, opts PSMuxOptions, offered wirev2.Features) (*PSMuxV2View, *wirev2.DecodedView, error) {
	return openPSMuxV2(ctx, conn, opts, offered, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.CopyState|(offered&wirev2.Viewport))
}

// CopyStateCommand changes native copy state without injecting keys or running
// bindings. A new complete Checkpoint and ACK are required after its receipt.
func (c *PSMuxV2View) CopyStateCommand(ctx context.Context, command wirev2.CopyCommand) (CopyStateResult, error) {
	c.mu.Lock()
	op, e := c.reserveInputSpecLocked(ctx, v2InputSpec{operation: "copy", copyCommand: command})
	c.mu.Unlock()
	if e != nil {
		return CopyStateResult{State: CommandNotSent}, e
	}
	_, e = c.wait(ctx, op)
	c.mu.Lock()
	r := op.copyResult
	r.RequestID, r.Sequence, r.CreditReturned = op.id, op.inputSeq, op.inputCredited
	if !op.inputFinal && op.started {
		r.State = CommandUncertain
	}
	c.mu.Unlock()
	return r, e
}

func (c *PSMuxV2View) copyReceiptLocked(r wirev2.CopyStateReply) error {
	op := c.opLocked(r.RequestID)
	if !c.inputs.copyState || r.Binding != c.scope.Binding || op == nil || op.mutation != v2CopyMutation || !op.started || op.inputSeq != r.Sequence || op.inputFinal || op.inputReceived {
		return wirev2.NewFailure("copy-state", "receipt-order", 0, 0, nil)
	}
	if e := c.confirmYankLocked(op, r); e != nil {
		return e
	}
	op.inputFinal = true
	op.copyResult = CopyStateResult{State: CommandApplied, Cols: r.Cols, Rows: r.Rows, CopyMode: r.CopyMode, ScrollOffset: r.ScrollOffset, YankEventID: r.YankEventID}
	op.phase, op.deadline = "input-credit", time.Now().Add(5*time.Second)
	c.controlEvidenceLocked(time.Now())
	c.notify()
	return nil
}
