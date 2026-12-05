package terminal

import (
	"context"
	"net"
	"unsafe"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type v2CopyGesture struct {
	id      uint64
	closing bool
	press   *v2Operation
	release *wirev2.OutgoingInput
	memory  *wirev2.ViewLease
	future  *v2YankOrigin
}

func (g *v2CopyGesture) free() {
	if g.release != nil {
		g.release.Release()
	}
	g.memory.Release()
	if g.future != nil {
		*g.future = v2YankOrigin{}
	}
}
func (c *PSMuxV2View) cancelCopyPointerLocked() {
	if c.copyGesture != nil {
		c.copyGesture.free()
		c.copyGesture = nil
	}
}
func (c *PSMuxV2View) releaseCopyPointerLocked(op *v2Operation) {
	g := c.copyGesture
	if g == nil || g.id != op.gesture || !(wirev2.CopyCommand{Action: op.copyAction}).Pointer() {
		return
	}
	if (op.copyAction == wirev2.CopyPointerUp || op.copyAction == wirev2.CopyPointerCancel) || op.err != nil || op.copyResult.State != CommandApplied && (op.copyAction != wirev2.CopyPointerDrag || op.copyResult.Reason != "native-capacity") {
		c.cancelCopyPointerLocked()
	}
}

// OpenPSMuxV2CopyPointer selects only an explicitly offered test candidate.
// Default Dial and the normal backend registration remain unchanged.
func OpenPSMuxV2CopyPointer(ctx context.Context, conn net.Conn, opts PSMuxOptions, offered wirev2.Features) (*PSMuxV2View, *wirev2.DecodedView, error) {
	return openPSMuxV2(ctx, conn, opts, offered, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.CopyState|wirev2.CopyInteraction|wirev2.CopyPointer|(offered&(wirev2.Viewport|wirev2.ProgramMouse)))
}

func (c *PSMuxV2View) reserveCopyPointerLocked(ctx context.Context, command wirev2.CopyCommand) (*v2Operation, error) {
	fail := func(reason string) (*v2Operation, error) {
		return nil, wirev2.NewFailure("copy-pointer", reason, 0, 0, nil)
	}
	if c.closed {
		return nil, c.firstErr
	}
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	subscriptionReady := c.events.ready && c.events.enabled || c.events.known && !c.events.enabled && c.events.subscribing == nil
	if !c.inputs.copyPointer || !c.inputs.copyInteraction || !c.inputs.enabled || !subscriptionReady || !command.Pointer() || command.Gesture != 0 {
		return fail("unavailable")
	}
	if !c.acked || c.pendingView != nil || c.needsView || c.hasMouseGestureLocked() {
		return fail("view-credit")
	}
	if c.requestID == ^uint64(0) {
		return fail("sequence-exhausted")
	}
	id := c.requestID + 1
	starting := command.Action == wirev2.CopyPointerDown || command.Action == wirev2.CopyDragBegin
	releasing := command.Action == wirev2.CopyPointerUp || command.Action == wirev2.CopyPointerCancel
	g := c.copyGesture
	if starting {
		command.Gesture = id
	} else {
		if !c.geometry.copy && command.Action != wirev2.CopyPointerCancel {
			c.cancelCopyPointerLocked()
			return fail("mode-stale")
		}
		if g == nil || g.closing || g.press == nil || !g.press.writeEnded || !g.press.inputCredited || g.press.copyResult.State != CommandApplied || g.press.err != nil {
			return fail("gesture-state")
		}
		command.Gesture = g.id
	}
	if !command.ValidInput(id, c.epoch, c.seq) {
		return fail("command")
	}
	if starting && (command.Action == wirev2.CopyPointerDown && (!c.geometry.copy || command.X >= int16(c.geometry.cols) || command.Y >= int16(c.geometry.rows)) || command.Action == wirev2.CopyDragBegin && (c.geometry.copy || command.DX >= int16(c.geometry.cols) || command.DY >= int16(c.geometry.rows))) {
		return fail("mode-refused")
	}
	if starting {
		if c.owned == nil {
			return fail("unavailable")
		}
		if e := c.owned.ReserveEventWindow(); e != nil {
			return fail("budget-limit")
		}
		release, e := wirev2.ReserveCopyRelease(c.budget)
		if e != nil {
			return nil, e
		}
		memory := c.budget.Reserve(uint64(unsafe.Sizeof(v2CopyGesture{})) + 2*uint64(unsafe.Sizeof(v2Operation{})) + 512)
		future := c.originLocked(0)
		if memory == nil || future == nil {
			release.Release()
			memory.Release()
			return fail("capacity")
		}
		*future = v2YankOrigin{future: true, gesture: id}
		g = &v2CopyGesture{id: id, release: release, memory: memory, future: future}
	}
	if !releasing {
		op, e := c.reserveInputSpecLocked(ctx, v2InputSpec{operation: "copy", copyCommand: command, copyPointerOwner: true})
		if e != nil {
			if starting {
				g.free()
			}
			return nil, e
		}
		op.copyAction, op.gesture = command.Action, command.Gesture
		if starting {
			c.cancelCopyPointerLocked()
			g.press = op
			c.copyGesture = g
		}
		return op, nil
	}
	slot := v2OwnerSlots + v2InputOrdinary
	if g.future == nil || !g.future.future || g.future.gesture != g.id || c.ops[slot] != nil || c.inputs.count >= v2InputOwners || 4096 > 256*1024-c.inputs.bytes {
		return fail("capacity")
	}
	if e := wirev2.EncodeCopyRelease(g.release, id, c.scope.Binding, command, c.epoch, c.seq); e != nil {
		return nil, e
	}
	*g.future = v2YankOrigin{request: id}
	g.future = nil
	op := c.enqueueInputLocked(ctx, id, slot, g.release, v2InputSpec{operation: "copy", copyCommand: command, copyPointerOwner: true}, nil)
	op.copyAction, op.gesture, op.mouseMemory = command.Action, g.id, g.memory
	g.closing, g.release, g.memory = true, nil, nil
	return op, nil
}

// CopyPointerCommand correlates one real action with its original binding's
// press. Callers supply no wire gesture authority or raw terminal input.
func (c *PSMuxV2View) CopyPointerCommand(ctx context.Context, command wirev2.CopyCommand) (CopyStateResult, error) {
	c.mu.Lock()
	op, e := c.reserveCopyPointerLocked(ctx, command)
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
