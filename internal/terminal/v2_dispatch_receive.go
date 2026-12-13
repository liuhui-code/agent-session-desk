package terminal

import (
	"context"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func (c *PSMuxV2View) receiveLoop() {
	defer c.workerStopped(c.readDone)
	defer c.owned.Close()
	stream := &v2StreamReader{client: c}
	for {
		c.mu.Lock()
		events := c.events.enabled
		c.mu.Unlock()
		owner, e := c.owned.NextOutput(stream, events)
		if e != nil {
			c.fail(v2Failure(context.Background(), "stream-read", e))
			return
		}
		m := owner.Borrow()
		if m.Kind == wirev2.Control {
			e = c.acceptControl(m.Data)
		} else if m.Kind == wirev2.Event {
			e = c.acceptEventDecode(len(m.Data), func() (*wirev2.ClipboardEvent, error) { return owner.Clipboard(c.scope) })
		} else {
			e = c.acceptViewDecode(func() (*wirev2.DecodedView, error) { return owner.View(c.scope) })
		}
		owner.Release()
		if e != nil {
			c.fail(e)
			return
		}
	}
}
func (c *PSMuxV2View) opLocked(id uint64) *v2Operation {
	for _, op := range c.ops {
		if op != nil && op.id == id {
			return op
		}
	}
	return nil
}
func (c *PSMuxV2View) acceptControl(data []byte) (failure error) {
	if e, ok := wirev2.DecodeEndpointFailure(data); ok {
		return c.rejectPeer(e)
	}
	pong, pe := wirev2.DecodePong(data)
	result, re := wirev2.DecodeCheckpointResult(data)
	isUpdate := false
	if c.lineDelta {
		if update, err := wirev2.DecodeViewUpdateResult(data); err == nil {
			result, isUpdate = update, true
		}
	}
	subscription, se := wirev2.DecodeEventSubscription(data)
	inputReceipt, ire := wirev2.DecodeInputReceipt(data)
	inputCredit, ice := wirev2.DecodeInputCredit(data)
	viewport, ve := wirev2.DecodeViewportResult(data)
	wheelResult, we := wirev2.DecodeWheelResult(data)
	copyResult, ce := wirev2.DecodeCopyStateResult(data)
	changed, che := wirev2.DecodeViewChanged(data)
	recovered, recoveryErr := wirev2.DecodeViewResyncResult(data)
	c.mu.Lock()
	defer func() {
		if failure != nil {
			failure = c.failStateLocked(failure)
		}
		c.mu.Unlock()
	}()
	if c.closed {
		return c.firstErr
	}
	if recoveryErr == nil {
		return c.acceptResyncResultLocked(recovered)
	}
	if che == nil {
		if !c.viewNotifications || changed.Binding != c.scope.Binding || changed.Seq > c.seq || changed.Epoch > c.epoch {
			return wirev2.NewFailure("view-notify", "identity-or-order", 0, 0, nil)
		}
		if changed.Seq == c.seq && changed.Epoch == c.epoch && c.pendingView == nil {
			select {
			case c.viewWake <- struct{}{}:
			default:
			}
		}
		return nil
	}
	if pe == nil {
		op := c.opLocked(pong.RequestID)
		if op == nil && pong.Binding == c.scope.Binding && c.acceptExpiredProbeLocked(pong) {
			return nil
		}
		if op == nil || !op.started || op.finished || op.kind != v2Probe || pong.Binding != c.scope.Binding || pong.Nonce != op.nonce {
			return wirev2.NewFailure("health", "pong-mismatch", 0, 0, nil)
		}
		c.controlEvidenceLocked(time.Now())
		c.finishLocked(op, nil, nil)
		c.notify()
		return nil
	}
	if re == nil || isUpdate {
		op := c.opLocked(result.RequestID)
		if op == nil || !op.started || op.finished || op.kind != v2Checkpoint || op.deltaUpdate != isUpdate || result.Binding != c.scope.Binding || result.Seq <= c.seq || result.Epoch < c.epoch || op.expected.Seq != 0 || op.recoveryView {
			return wirev2.NewFailure("session", "checkpoint-order", 0, 0, nil)
		}
		op.expected = result
		if c.viewResync {
			op.viewUntil = time.Now().Add(30 * time.Second)
		}
		op.phase = "view-start"
		op.deadline = time.Now().Add(5 * time.Second)
		op.viewStartUntil = op.deadline
		c.controlEvidenceLocked(time.Now())
		c.notify()
		return nil
	}
	if se == nil {
		op := c.opLocked(subscription.RequestID)
		if op == nil || !op.started || op.finished || op.kind != v2Subscribe || subscription.Binding != c.scope.Binding {
			return wirev2.NewFailure("event", "subscription-mismatch", 0, 0, nil)
		}
		op.eventEnabled = subscription.Enabled
		c.events.enabled = subscription.Enabled
		c.events.ready = subscription.Enabled && op.writeEnded
		c.controlEvidenceLocked(time.Now())
		c.finishLocked(op, nil, nil)
		c.notifyEventsLocked()
		c.notify()
		return nil
	}
	if ire == nil {
		return c.inputReceiptLocked(inputReceipt)
	}
	if ve == nil {
		return c.viewportReceiptLocked(viewport)
	}
	if ce == nil {
		return c.copyReceiptLocked(copyResult)
	}
	if we == nil {
		return c.wheelReceiptLocked(wheelResult)
	}
	if ice == nil {
		return c.inputCreditLocked(inputCredit)
	}
	return wirev2.NewFailure("control", "unexpected-message", 0, 0, nil)
}
func (c *PSMuxV2View) viewStarted() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if op := c.pendingView; op != nil && !op.finished && op.expected.Seq != 0 {
		// The persistent reader now owns the physical/logical progress clocks.
		op.phase = "view-read"
		op.deadline = time.Time{}
	}
	c.notify()
}
func (c *PSMuxV2View) acceptView(data []byte) error {
	return c.acceptViewDecode(func() (*wirev2.DecodedView, error) { return wirev2.DecodeView(data, c.scope, c.budget) })
}
func (c *PSMuxV2View) acceptViewDecode(decode func() (*wirev2.DecodedView, error)) (failure error) {
	c.mu.Lock()
	op := c.pendingView
	valid := !c.closed && op != nil && !op.finished && op.expected.Seq != 0
	if !valid && (!c.viewResync || c.closed) {
		cause := c.failStateLocked(wirev2.NewFailure("view-read", "unexpected-message", 0, 0, nil))
		c.mu.Unlock()
		return cause
	}
	c.mu.Unlock()
	v, e := decode()
	if e != nil {
		return c.rejectPeer(e)
	}
	if c.viewResync {
		handled, err := c.retireOrRecover(op, v)
		if handled {
			v.Release()
			return err
		}
	}
	if !valid {
		v.Release()
		return c.rejectPeer(wirev2.NewFailure("view-read", "unexpected-message", 0, 0, nil))
	}
	incomingDelta, incomingBytes := v.Header().Delta, uint64(v.EncodedBytes())
	v, e = c.reconstructLineView(op, v)
	if e != nil {
		return c.rejectPeer(e)
	}
	h := v.Header()
	if h.Program.Available != c.programObservation {
		v.Release()
		return wirev2.NewFailure("view", "program-capability", 0, 0, nil)
	}
	geometry := v2GeometryOf(h)
	c.mu.Lock()
	defer func() {
		if failure != nil {
			failure = c.failStateLocked(failure)
		}
		c.mu.Unlock()
	}()
	if c.closed || op.finished {
		v.Release()
		return c.firstErr
	}
	if h.Delta || h.Seq != op.expected.Seq || h.Epoch != op.expected.Epoch || geometry != c.geometry && h.Epoch == c.epoch || op.resync && h.Epoch <= c.epoch {
		v.Release()
		return wirev2.NewFailure("session", "checkpoint-mismatch", 0, 0, nil)
	}
	if h.Epoch != c.epoch && (geometry.cols != c.geometry.cols || geometry.rows != c.geometry.rows || geometry.copy != c.geometry.copy || geometry.offset != c.geometry.offset) && c.hasMouseGestureLocked() {
		v.Release()
		return wirev2.NewFailure("mouse", "view-changed", 0, 0, nil)
	}
	c.seq, c.epoch, c.geometry = h.Seq, h.Epoch, geometry
	if c.lineDelta {
		v.Retain()
		old := c.baseline
		c.baseline = v
		if old != nil {
			old.Release()
		}
	}
	if incomingDelta {
		c.viewStats.Deltas++
	} else {
		c.viewStats.Checkpoints++
	}
	c.viewStats.JSONBytes += incomingBytes
	c.goodUpdateSeq = 0
	if op.deltaUpdate && !op.recoveryView {
		c.goodUpdateSeq = h.Seq
	}
	if op.recoveryView {
		if child := c.opLocked(op.recoveryChild); child != nil {
			c.finishLocked(child, nil, nil)
		}
	}
	if op.resync {
		c.needsView, c.mutationCapture = false, false
	}
	c.finishLocked(op, v, nil)
	c.notify()
	return nil
}
