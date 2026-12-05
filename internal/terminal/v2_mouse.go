package terminal

import (
	"context"
	"net"
	"unsafe"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type v2MouseGesture struct {
	id      uint64
	button  uint8
	closing bool
	release *wirev2.OutgoingInput
	memory  *wirev2.ViewLease
	press   *v2Operation
}

func (g *v2MouseGesture) free() {
	if g.release != nil {
		g.release.Release()
	}
	g.memory.Release()
}
func (c *PSMuxV2View) hasMouseGestureLocked() bool {
	for _, g := range c.gestures {
		if g != nil {
			return true
		}
	}
	return false
}
func (c *PSMuxV2View) closeMouseLocked() {
	for i, g := range c.gestures {
		if g != nil {
			g.free()
			c.gestures[i] = nil
		}
	}
}
func (c *PSMuxV2View) releaseMouseLocked(op *v2Operation) {
	for i, g := range c.gestures {
		if g == nil || g.id != op.gesture {
			continue
		}
		if op.mouseAction == wirev2.MouseRelease || op.mouseAction == wirev2.MousePress && (op.err != nil || op.inputResult.State != InputWritten) {
			g.free()
			c.gestures[i] = nil
		}
	}
}
func (c *PSMuxV2View) mouseGestureLocked(button uint8) (int, *v2MouseGesture) {
	for i, g := range c.gestures {
		if g != nil && g.button == button {
			return i, g
		}
	}
	return -1, nil
}
func (c *PSMuxV2View) reserveMouseLocked(ctx context.Context, m wirev2.MouseCommand) (*v2Operation, error) {
	fail := func(reason string) (*v2Operation, error) { return nil, wirev2.NewFailure("mouse", reason, 0, 0, nil) }
	if c.closed {
		return nil, c.firstErr
	}
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	if !c.inputs.mouse || !c.inputs.enabled {
		return fail("unavailable")
	}
	if !c.acked || c.pendingView != nil || c.needsView || c.geometry.copy || c.geometry.offset != 0 {
		return fail("view-credit")
	}
	if m.X >= c.geometry.cols || m.Y >= c.geometry.rows || m.Modifiers > 7 {
		return fail("bounds")
	}
	if c.requestID == ^uint64(0) {
		return fail("sequence-exhausted")
	}
	id := c.requestID + 1
	index, g := c.mouseGestureLocked(m.Button)
	releasing := m.Action == wirev2.MouseRelease
	if m.Action == wirev2.MousePress {
		if g != nil || m.Button > 2 || m.Gesture != 0 {
			return fail("gesture-state")
		}
		for i, slot := range c.gestures {
			if slot == nil {
				index = i
				break
			}
		}
		if index < 0 {
			return fail("capacity")
		}
		m.Gesture = id
	} else if m.Action == wirev2.MouseDrag || releasing {
		if g == nil || g.closing || g.press == nil || !g.press.writeEnded || !g.press.inputCredited || g.press.inputResult.State != InputWritten || g.press.err != nil {
			return fail("gesture-state")
		}
		if m.Gesture != 0 && m.Gesture != g.id {
			return fail("gesture-state")
		}
		m.Gesture = g.id
	} else if m.Action < wirev2.MouseHover || m.Action > wirev2.MouseWheelDown || m.Button != 3 || m.Gesture != 0 {
		return fail("command")
	}
	limit := v2InputOrdinary
	byteLimit := v2InputBytes
	if releasing {
		limit = v2InputOwners
		byteLimit = 256 * 1024
	}
	if c.inputs.count >= limit {
		return fail("capacity")
	}
	slot := -1
	if releasing {
		slot = v2OwnerSlots + v2InputOrdinary + index
		if c.ops[slot] != nil {
			return fail("capacity")
		}
	} else {
		for i := v2OwnerSlots; i < v2OwnerSlots+v2InputOrdinary; i++ {
			if c.ops[i] == nil {
				slot = i
				break
			}
		}
		if slot < 0 {
			return fail("capacity")
		}
	}
	// A true release uses the descriptor/signal allowance prepaid by its
	// original press. All other mouse owners pay before encoding/allocation.
	var memory *wirev2.ViewLease
	var e error
	if !releasing {
		memory, e = c.operationMemory(false)
		if e != nil {
			return fail("budget-limit")
		}
	}
	transferred := false
	defer func() {
		if !transferred {
			memory.Release()
		}
	}()
	var body *wirev2.OutgoingInput
	var created *v2MouseGesture
	if m.Action == wirev2.MousePress {
		release, err := wirev2.ReserveMouseRelease(c.budget)
		if err != nil {
			return nil, err
		}
		memory := c.budget.Reserve(uint64(unsafe.Sizeof(v2MouseGesture{})) + 2*uint64(unsafe.Sizeof(v2Operation{})) + 512)
		if memory == nil {
			release.Release()
			return fail("capacity")
		}
		created = &v2MouseGesture{id: id, button: m.Button, release: release, memory: memory}
	}
	if releasing {
		body = g.release
		e = wirev2.EncodeMouseRelease(body, id, c.scope.Binding, m, c.epoch, c.seq)
	} else {
		body, e = wirev2.NewMouseInput(id, c.scope.Binding, m, c.epoch, c.seq, c.budget)
	}
	if e != nil {
		if created != nil {
			created.free()
		}
		return nil, e
	}
	if body.Capacity() > byteLimit-c.inputs.bytes {
		if !releasing {
			body.Release()
		}
		if created != nil {
			created.free()
		}
		return fail("capacity")
	}
	c.cancelCopyPointerLocked()
	op := c.enqueueInputLocked(ctx, id, slot, body, v2InputSpec{operation: "mouse"}, memory)
	transferred = true
	op.mouseAction, op.gesture = m.Action, m.Gesture
	if created != nil {
		created.press = op
		c.gestures[index] = created
	}
	if releasing {
		op.mouseMemory = g.memory
		g.memory = nil
		g.release = nil
		g.closing = true
	}
	return op, nil
}

// SubmitMouse preserves one real host intent. Gesture ID is selected from this
// binding's original press; callers cannot target another binding or raw API.
func (c *PSMuxV2View) SubmitMouse(ctx context.Context, m wirev2.MouseCommand) (InputResult, error) {
	c.mu.Lock()
	op, e := c.reserveMouseLocked(ctx, m)
	c.mu.Unlock()
	if e != nil {
		return InputResult{State: InputNotSent}, e
	}
	_, e = c.wait(ctx, op)
	c.mu.Lock()
	r := op.inputResult
	r.RequestID, r.Sequence, r.CreditReturned = op.id, op.inputSeq, op.inputCredited
	if !op.inputFinal && op.started {
		r.State = InputUncertain
	}
	c.mu.Unlock()
	// A cancelled release is never replayed or rearmed on another target.
	if e != nil && m.Action == wirev2.MouseRelease {
		c.fail(e)
	}
	return r, e
}

// OpenPSMuxV2Mouse explicitly selects the program-mouse candidate only.
func OpenPSMuxV2Mouse(ctx context.Context, conn net.Conn, opts PSMuxOptions, offered wirev2.Features) (*PSMuxV2View, *wirev2.DecodedView, error) {
	return openPSMuxV2(ctx, conn, opts, offered, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.ProgramMouse|(offered&(wirev2.Viewport|wirev2.CopyState)))
}
