package terminal

import (
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"net"
	"time"
)

type WheelResult struct {
	CopyStateResult
	NativeWritten bool
	QueuedItems   uint64
}

func OpenPSMuxV2Wheel(ctx context.Context, conn net.Conn, opts PSMuxOptions, offered wirev2.Features) (*PSMuxV2View, *wirev2.DecodedView, error) {
	return openPSMuxV2(ctx, conn, opts, offered, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.CopyState|wirev2.ProgramMouse|wirev2.Wheel|(offered&(wirev2.Viewport|wirev2.CopyInteraction|wirev2.CopyPointer)))
}
func (c *PSMuxV2View) SubmitWheel(ctx context.Context, m wirev2.MouseCommand) (WheelResult, error) {
	c.mu.Lock()
	op, e := c.reserveInputSpecLocked(ctx, v2InputSpec{operation: "wheel", wheel: m})
	c.mu.Unlock()
	if e != nil {
		return WheelResult{CopyStateResult: CopyStateResult{State: CommandNotSent}}, e
	}
	_, e = c.wait(ctx, op)
	c.mu.Lock()
	r := op.wheelResult
	r.RequestID, r.Sequence, r.CreditReturned = op.id, op.inputSeq, op.inputCredited
	if !op.inputFinal && op.started {
		r.State = CommandUncertain
	}
	c.mu.Unlock()
	return r, e
}
func (c *PSMuxV2View) wheelReceiptLocked(r wirev2.WheelReply) error {
	op := c.opLocked(r.RequestID)
	if !c.inputs.wheel || r.Binding != c.scope.Binding || op == nil || !op.started || op.mutation != v2WheelMutation || op.inputSeq != r.Sequence || op.inputFinal || op.inputReceived != r.NativeWritten {
		return wirev2.NewFailure("wheel", "receipt-order", 0, 0, nil)
	}
	op.inputFinal = true
	op.wheelResult = WheelResult{CopyStateResult: CopyStateResult{State: CommandApplied, Cols: r.Cols, Rows: r.Rows, CopyMode: r.CopyMode, ScrollOffset: r.ScrollOffset}, NativeWritten: r.NativeWritten, QueuedItems: r.QueuedItems}
	op.phase, op.deadline = "input-credit", time.Now().Add(5*time.Second)
	c.controlEvidenceLocked(time.Now())
	c.notify()
	return nil
}
