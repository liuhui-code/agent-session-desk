package terminal

import (
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"time"
)

type v2ExpiredView struct{ epoch, seq uint64 }

func (c *PSMuxV2View) recoveryDependencyDoneLocked(op *v2Operation) bool {
	child := c.opLocked(op.recoveryChild)
	return op.recoveryChild == 0 || child == nil || child.writeEnded
}
func (c *PSMuxV2View) repeatAckLocked() error {
	if !c.acked || c.pendingView != nil || c.pendingAck != nil || c.syncing || c.ackSeq == 0 || c.ops[v2ViewProgressSlot] != nil {
		return nil
	}
	_, err := c.reserveOperationLocked(context.Background(), v2AckRepeat, 0, c.ackEpoch, c.ackSeq, false)
	return err
}

// Complete typed validation precedes retirement, including for old messages.
// Only a same-scope, matching-result delta with an ordinary base gap recovers.
func (c *PSMuxV2View) retireOrRecover(op *v2Operation, v *wirev2.DecodedView) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return true, c.firstErr
	}
	h := v.Header()
	old := h.Epoch <= c.epoch && h.Seq <= c.seq
	for _, a := range c.abandoned {
		old = old || a.epoch == h.Epoch && a.seq == h.Seq
	}
	if old {
		// An old logical view is not the expected view's first byte. The
		// physical decoder may temporarily own its clocks while reading it;
		// restore the original absolute start deadline when retiring it.
		if op != nil && !op.finished && op.expected.Seq != 0 {
			op.phase = "view-start"
			op.deadline = op.viewStartUntil
			c.notify()
		}
		c.viewStats.Ignored++
		c.viewStats.JSONBytes += uint64(v.EncodedBytes())
		return true, c.repeatAckLocked()
	}
	if op == nil || c.pendingView != op || op.finished || op.expected.Seq != h.Seq || op.expected.Epoch != h.Epoch {
		return false, nil
	}
	if !op.deltaUpdate || op.recoveryView || !h.Delta || h.Epoch != c.epoch || v2GeometryOf(h) != c.geometry {
		return false, nil
	}
	if h.BaseSeq == c.seq && c.baseline != nil {
		return false, nil
	}
	if c.resyncAttempts >= 2 {
		return true, wirev2.NewFailure("view-resync", "attempt-limit", 0, 0, nil)
	}
	child, err := c.reserveOperationLocked(op.ctx, v2Recovery, 0, h.Epoch, h.Seq, false)
	if err != nil {
		return true, err
	}
	child.recoveryParent = op.id
	op.recoveryChild = child.id
	op.recoveryView = true
	op.resync = true
	c.abandoned[c.resyncAttempts] = v2ExpiredView{h.Epoch, h.Seq}
	c.resyncAttempts++
	c.viewStats.Resyncs++
	c.viewStats.JSONBytes += uint64(v.EncodedBytes())
	op.expected = wirev2.CheckpointResult{}
	op.phase = "view-resync"
	op.deadline = op.viewUntil
	c.needsView = true
	c.syncing = true
	c.setHealthLocked("resyncing")
	c.notify()
	return true, nil
}
func (c *PSMuxV2View) acceptResyncResultLocked(r wirev2.CheckpointResult) error {
	child := c.opLocked(r.RequestID)
	if !c.viewResync || child == nil || child.kind != v2Recovery || !child.started || child.finished || child.expected.Seq != 0 || r.Binding != c.scope.Binding || r.Epoch <= child.epoch || r.Seq <= child.seq {
		return wirev2.NewFailure("view-resync", "result-order", 0, 0, nil)
	}
	parent := c.opLocked(child.recoveryParent)
	if parent == nil || c.pendingView != parent || parent.finished || !parent.recoveryView || parent.expected.Seq != 0 {
		return wirev2.NewFailure("view-resync", "owner", 0, 0, nil)
	}
	child.expected = r
	child.phase = "resync-view"
	child.deadline = time.Time{}
	parent.expected = r
	parent.phase = "view-start"
	parent.deadline = time.Now().Add(5 * time.Second)
	parent.viewStartUntil = parent.deadline
	c.controlEvidenceLocked(time.Now())
	c.notify()
	return nil
}
