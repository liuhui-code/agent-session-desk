package terminal

import (
	"context"
	"net"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

const v2InputOwners = 32
const v2InputOrdinary = 30
const v2InputBytes = 248 * 1024

type InputState uint8

const (
	InputNotSent InputState = iota
	InputWritten
	InputRejected
	InputUncertain
)

// InputResult is native transport evidence, never Agent acceptance. Known
// written/rejected evidence survives a later transport/cancellation error.
type InputResult struct {
	State                            InputState
	RequestID, Sequence, QueuedItems uint64
	Reason                           string
	CreditReturned                   bool
}
type v2Inputs struct {
	count, bytes                        int
	issued, retired, retiredBytes       uint64
	enabled, draining, viewport         bool
	copyState, mouse                    bool
	copyInteraction, copyPointer, wheel bool
}

// OpenPSMuxV2Input is an explicit candidate with text/key native receipts. It is
// not default Dial, a complete keyboard implementation or local Run authority.
func OpenPSMuxV2Input(ctx context.Context, conn net.Conn, opts PSMuxOptions, offered wirev2.Features) (*PSMuxV2View, *wirev2.DecodedView, error) {
	return openPSMuxV2(ctx, conn, opts, offered, wirev2.BaseFeatures|wirev2.InputReceipt)
}
func (c *PSMuxV2View) SubmitText(ctx context.Context, text string) (InputResult, error) {
	return c.submitInput(ctx, "text", text)
}
func (c *PSMuxV2View) submitInput(ctx context.Context, operation, text string) (InputResult, error) {
	// ConPTY converts one ETX according to the target's current console mode.
	// The legacy C-c handler also broadcasts CTRL_C_EVENT before writing ETX,
	// which delivers two interrupts to a cooked native target. Keep the same
	// FIFO, receipt and credit; copy-mode keys are routed before this boundary.
	if operation == "keys" && text == "C-c" {
		operation, text = "text", "\x03"
	}
	c.mu.Lock()
	op, e := c.reserveInputKindLocked(ctx, operation, text)
	c.mu.Unlock()
	if e != nil {
		return InputResult{State: InputNotSent}, e
	}
	_, e = c.wait(ctx, op)
	c.mu.Lock()
	result := op.inputResult
	result.RequestID = op.id
	result.Sequence = op.inputSeq
	result.CreditReturned = op.inputCredited
	if !op.inputFinal && op.started {
		result.State = InputUncertain
	}
	c.mu.Unlock()
	return result, e
}
func (c *PSMuxV2View) reserveInputLocked(ctx context.Context, text string) (*v2Operation, error) {
	return c.reserveInputKindLocked(ctx, "text", text)
}
func (c *PSMuxV2View) reserveInputKindLocked(ctx context.Context, operation, text string) (*v2Operation, error) {
	return c.reserveInputDataLocked(ctx, operation, text, 0, 0)
}
func (c *PSMuxV2View) reserveInputDataLocked(ctx context.Context, operation, text string, cols, rows uint16) (*v2Operation, error) {
	return c.reserveInputSpecLocked(ctx, v2InputSpec{operation: operation, text: text, cols: cols, rows: rows})
}
func (c *PSMuxV2View) reserveInputSpecLocked(ctx context.Context, spec v2InputSpec) (*v2Operation, error) {
	operation, text, cols, rows := spec.operation, spec.text, spec.cols, spec.rows
	if c.closed {
		return nil, c.firstErr
	}
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	if operation == "copy" && spec.copyCommand.Pointer() && !spec.copyPointerOwner {
		return nil, wirev2.NewFailure("copy-state", "gesture-owner-required", 0, 0, nil)
	}
	if operation == "wheel" && (!c.inputs.wheel || spec.wheel.X >= c.geometry.cols || spec.wheel.Y >= c.geometry.rows) {
		return nil, wirev2.NewFailure("input", "unavailable", 0, 0, nil)
	}
	if !c.inputs.enabled {
		return nil, wirev2.NewFailure("input", "unavailable", 0, 0, nil)
	}
	if operation == "resize" && !c.inputs.viewport {
		return nil, wirev2.NewFailure("viewport", "unavailable", 0, 0, nil)
	}
	if operation == "copy" && !c.inputs.copyState {
		return nil, wirev2.NewFailure("copy-state", "unavailable", 0, 0, nil)
	}
	if operation == "copy" && spec.copyCommand.Interaction() {
		if !c.inputs.copyInteraction || spec.copyCommand.Pointer() && !c.inputs.copyPointer {
			return nil, wirev2.NewFailure("copy-state", "unavailable", 0, 0, nil)
		}
		if !c.originCapacityLocked() {
			return nil, wirev2.NewFailure("copy-state", "capacity", 0, 0, nil)
		}
	}
	if (operation == "resize" || operation == "copy" || operation == "wheel") && c.hasMouseGestureLocked() {
		return nil, wirev2.NewFailure("input", "gesture-active", 0, 0, nil)
	}
	if !c.acked || c.pendingView != nil {
		return nil, wirev2.NewFailure("input", "view-credit", 0, 0, nil)
	}
	if c.inputs.count >= v2InputOrdinary {
		return nil, wirev2.NewFailure("input", "capacity", 0, 0, nil)
	}
	if c.requestID == ^uint64(0) {
		return nil, wirev2.NewFailure("input", "sequence-exhausted", 0, 0, nil)
	}
	id := c.requestID + 1
	memory, e := c.operationMemory(false)
	if e != nil {
		return nil, wirev2.NewFailure("input", "budget-limit", 0, 0, e)
	}
	transferred := false
	defer func() {
		if !transferred {
			memory.Release()
		}
	}()
	var body *wirev2.OutgoingInput
	switch operation {
	case "text":
		body, e = wirev2.NewTextInput(id, c.scope.Binding, text, c.budget)
	case "paste":
		body, e = wirev2.NewPasteInput(id, c.scope.Binding, text, c.budget)
	case "key", "keys":
		body, e = wirev2.NewKeyInput(id, c.scope.Binding, text, operation == "key", c.budget)
	case "resize":
		body, e = wirev2.NewViewportInput(id, c.scope.Binding, cols, rows, c.epoch, c.seq, c.budget)
	case "wheel":
		body, e = wirev2.NewWheelInput(id, c.scope.Binding, spec.wheel, c.epoch, c.seq, c.budget)
	case "copy":
		body, e = wirev2.NewCopyInput(id, c.scope.Binding, spec.copyCommand, c.epoch, c.seq, c.budget)
	default:
		return nil, wirev2.NewFailure("input", "operation", 0, 0, nil)
	}
	if e != nil {
		return nil, e
	}
	if body.Capacity() > v2InputBytes-c.inputs.bytes {
		body.Release()
		return nil, wirev2.NewFailure("input", "capacity", 0, 0, nil)
	}
	slot := -1
	for i := v2OwnerSlots; i < v2OwnerSlots+v2InputOrdinary; i++ {
		if c.ops[i] == nil {
			slot = i
			break
		}
	}
	if slot < 0 {
		body.Release()
		return nil, wirev2.NewFailure("input", "capacity", 0, 0, nil)
	}
	// A refused successor never reached Main and cannot retire its original
	// gesture. Transfer authority only after all local admission has succeeded.
	if !spec.copyPointerOwner {
		c.cancelCopyPointerLocked()
	}
	transferred = true
	return c.enqueueInputLocked(ctx, id, slot, body, spec, memory), nil
}
func (c *PSMuxV2View) enqueueInputLocked(ctx context.Context, id uint64, slot int, body *wirev2.OutgoingInput, spec v2InputSpec, memory *wirev2.ViewLease) *v2Operation {
	operation := spec.operation
	now := time.Now()
	op := &v2Operation{memory: memory, kind: v2Input, id: id, slot: slot, ctx: ctx, input: body, done: make(chan struct{}), deadline: now.Add(3 * time.Second), inputUntil: now.Add(3 * time.Second), phase: "input-queue"}
	if operation == "resize" {
		op.mutation = v2ViewportMutation
	}
	if operation == "copy" {
		op.mutation = v2CopyMutation
		op.copyInteraction = spec.copyCommand.Interaction()
		if op.copyInteraction && c.originLocked(id) == nil {
			c.reserveOriginLocked(id)
		}
	}
	if operation == "wheel" {
		op.mutation = v2WheelMutation
		op.mouseAction = spec.wheel.Action
	}
	if op.mutation != v2NoMutation {
		c.mutationPending, c.needsView, c.acked = op, true, false
	}
	c.inputs.count++
	c.inputs.bytes += body.Capacity()
	c.requestID = id
	c.ops[slot] = op
	c.outgoing <- op
	c.notify()
	return op
}
func (c *PSMuxV2View) startInputLocked(op *v2Operation) error {
	if c.inputs.issued == ^uint64(0) {
		return wirev2.NewFailure("input", "sequence-exhausted", 0, 0, nil)
	}
	seq := c.inputs.issued + 1
	if e := op.input.AssignSequence(seq); e != nil {
		return e
	}
	op.inputSeq = seq
	c.inputs.issued = seq
	op.payload = op.input.Bytes()
	return nil
}
func (c *PSMuxV2View) releaseInputLocked(op *v2Operation) {
	if op.input == nil {
		return
	}
	if !op.started {
		_ = c.rejectOriginLocked(op.id)
	}
	op.mouseMemory.Release()
	c.releaseMouseLocked(op)
	c.releaseCopyPointerLocked(op)
	c.inputs.count--
	c.inputs.bytes -= op.input.Capacity()
	op.input.Release()
	op.input = nil
}
func (c *PSMuxV2View) inputReceiptLocked(r wirev2.InputReply) error {
	op := c.opLocked(r.RequestID)
	if !c.inputs.enabled || r.Binding != c.scope.Binding || op == nil || op.kind != v2Input || !op.started || op.inputSeq != r.Sequence || op.inputFinal {
		return wirev2.NewFailure("input", "receipt-order", 0, 0, nil)
	}
	if op.mutation != v2NoMutation && !(op.mutation == v2WheelMutation && r.Kind == "received") && r.Kind != "input_rejected" {
		return wirev2.NewFailure("mutation", "receipt-order", 0, 0, nil)
	}
	switch r.Kind {
	case "received":
		if op.inputReceived {
			return wirev2.NewFailure("input", "receipt-order", 0, 0, nil)
		}
		op.inputReceived = true
	case "input_written":
		if !op.inputReceived {
			return wirev2.NewFailure("input", "receipt-order", 0, 0, nil)
		}
		op.inputFinal = true
		op.inputResult = InputResult{State: InputWritten, QueuedItems: r.QueuedItems}
	case "input_rejected":
		if e := c.rejectOriginLocked(op.id); e != nil {
			return e
		}
		if op.inputReceived && (r.Reason != "mode-ignored" || op.mouseAction == 0) {
			return wirev2.NewFailure("input", "receipt-order", 0, 0, nil)
		}
		op.inputFinal = true
		op.inputResult = InputResult{State: InputRejected, Reason: r.Reason}
		if op.mutation == v2ViewportMutation {
			op.viewportResult = ViewportResult{State: ViewportRejected, Reason: r.Reason}
		}
		if op.mutation == v2WheelMutation {
			op.wheelResult = WheelResult{CopyStateResult: CopyStateResult{State: CommandRejected, Reason: r.Reason}}
		}
		if op.mutation == v2CopyMutation {
			op.copyResult = CopyStateResult{State: CommandRejected, Reason: r.Reason}
		}
	}
	if op.inputFinal {
		op.phase = "input-credit"
		op.deadline = time.Now().Add(5 * time.Second)
	}
	c.controlEvidenceLocked(time.Now())
	c.notify()
	return nil
}
func (c *PSMuxV2View) inputCreditLocked(r wirev2.InputCredit) error {
	fail := func() error { return wirev2.NewFailure("input", "credit-order", 0, 0, nil) }
	if !c.inputs.enabled || r.Binding != c.scope.Binding || r.ThroughSequence < c.inputs.retired || r.ThroughSequence > c.inputs.issued {
		return fail()
	}
	if r.ThroughSequence == c.inputs.retired {
		if r.ReleasedBytes == c.inputs.retiredBytes {
			return nil
		}
		return fail()
	}
	if r.ThroughSequence-c.inputs.retired > v2InputOwners {
		return fail()
	}
	var ready [v2InputOwners]*v2Operation
	count := 0
	bytes := c.inputs.retiredBytes
	for seq := c.inputs.retired + 1; seq <= r.ThroughSequence; seq++ {
		var found *v2Operation
		for _, op := range c.ops[v2OwnerSlots:] {
			if op != nil && op.inputSeq == seq {
				found = op
				break
			}
		}
		if found == nil || !found.started || !found.inputFinal || found.inputCredited || found.input == nil {
			return fail()
		}
		n := uint64(len(found.input.Bytes()))
		if n > ^uint64(0)-bytes {
			return fail()
		}
		bytes += n
		ready[count] = found
		count++
	}
	if bytes != r.ReleasedBytes {
		return fail()
	}
	c.inputs.retired = r.ThroughSequence
	c.inputs.retiredBytes = bytes
	for _, op := range ready[:count] {
		op.inputCredited = true
		c.finishLocked(op, nil, nil)
	}
	c.controlEvidenceLocked(time.Now())
	c.notify()
	return nil
}
