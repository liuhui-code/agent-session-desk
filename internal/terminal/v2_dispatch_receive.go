package terminal

import (
	"context"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func (c *PSMuxV2View) receiveLoop() {
	defer close(c.readDone)
	defer c.decoder.Close()
	stream := &v2StreamReader{client: c}
	for {
		m, e := c.decoder.NextPresentation(stream)
		if e != nil {
			c.fail(v2Failure(context.Background(), "stream-read", e))
			return
		}
		if m.Kind == wirev2.Control {
			e = c.acceptControl(m.Data)
		} else {
			e = c.acceptView(m.Data)
		}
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
func (c *PSMuxV2View) acceptControl(data []byte) error {
	if e, ok := wirev2.DecodeEndpointFailure(data); ok {
		return e
	}
	pong, pe := wirev2.DecodePong(data)
	result, re := wirev2.DecodeCheckpointResult(data)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return c.firstErr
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
	if re == nil {
		op := c.opLocked(result.RequestID)
		if op == nil || !op.started || op.finished || op.kind != v2Checkpoint || result.Binding != c.scope.Binding || result.Seq <= c.seq || result.Epoch < c.epoch || op.expected.Seq != 0 {
			return wirev2.NewFailure("session", "checkpoint-order", 0, 0, nil)
		}
		op.expected = result
		op.phase = "view-start"
		op.deadline = time.Now().Add(5 * time.Second)
		c.controlEvidenceLocked(time.Now())
		c.notify()
		return nil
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
	c.mu.Lock()
	op := c.pendingView
	valid := !c.closed && op != nil && !op.finished && op.expected.Seq != 0
	c.mu.Unlock()
	if !valid {
		return wirev2.NewFailure("view-read", "unexpected-message", 0, 0, nil)
	}
	v, e := wirev2.DecodeView(data, c.scope, c.budget)
	if e != nil {
		return e
	}
	h := v.Header()
	geometry := v2GeometryOf(h)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || op.finished {
		v.Release()
		return c.firstErr
	}
	if h.Delta || h.Seq != op.expected.Seq || h.Epoch != op.expected.Epoch || geometry != c.geometry && h.Epoch == c.epoch {
		v.Release()
		return wirev2.NewFailure("session", "checkpoint-mismatch", 0, 0, nil)
	}
	c.seq, c.epoch, c.geometry = h.Seq, h.Epoch, geometry
	c.finishLocked(op, v, nil)
	c.notify()
	return nil
}
