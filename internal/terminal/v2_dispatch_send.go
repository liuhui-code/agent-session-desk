package terminal

import (
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func (c *PSMuxV2View) sendLoop() {
	defer c.workerStopped(c.writeDone)
	defer func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		for {
			select {
			case op := <-c.outgoing:
				op.dequeued = true
				c.releaseLocked(op)
			default:
				return
			}
		}
	}()
	for {
		select {
		case <-c.done:
			return
		case op := <-c.outgoing:
			c.mu.Lock()
			op.dequeued = true
			c.releaseLocked(op)
			if c.closed {
				c.mu.Unlock()
				return
			}
			if op.finished {
				c.mu.Unlock()
				continue
			}
			if e := op.ctx.Err(); e != nil {
				c.cancelQueuedLocked(op, e)
				c.mu.Unlock()
				if op.recoveryParent != 0 {
					c.fail(wirev2.NewFailure("view-resync", "cancelled", 0, 0, e))
					return
				}
				continue
			}
			if op.kind == v2Input {
				if e := c.startInputLocked(op); e != nil {
					c.failStateLocked(e)
					c.mu.Unlock()
					c.fail(e)
					return
				}
			}
			op.started = true
			op.phase = "control-write"
			op.deadline = time.Time{}
			op.writeUntil = time.Now().Add(5 * time.Second)
			if op.kind == v2Input {
				op.phase = "input-write"
				op.writeUntil = op.inputUntil
			}
			c.mu.Unlock()
			if !c.writeOperation(op) {
				return
			}

		}
	}
}

func (c *PSMuxV2View) writeOperation(op *v2Operation) bool {
	defer func() {
		c.mu.Lock()
		op.writeEnded = true
		c.eventWriteEndedLocked(op)
		c.deliverLocked(op)
		c.releaseLocked(op)
		e := c.scheduleEventReceiptsLocked()
		c.mu.Unlock()
		if e != nil {
			c.fail(e)
		}
	}()
	kind := wirev2.Control
	if op.kind == v2Input {
		kind = wirev2.Input
	}
	e := c.sendKind(op.ctx, kind, op.payload)
	if e != nil {
		c.fail(e)
		return false
	}
	if e = op.ctx.Err(); e != nil {
		c.fail(wirev2.NewFailure("operation", "cancelled", 0, 0, e))
		return false
	}
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return false
	}
	op.written = true
	op.payload = nil
	if !op.finished {
		if op.kind == v2Ack || op.internal {
			if op.kind == v2Ack {
				c.ackEpoch, c.ackSeq = op.epoch, op.seq
				if c.goodUpdateSeq == op.seq {
					c.resyncAttempts = 0
					c.abandoned = [2]v2ExpiredView{}
				}
				c.acked = true
			}
			c.finishLocked(op, nil, nil)
		} else if op.kind == v2Input {
			if !op.inputFinal {
				op.phase = "input-result"
				op.deadline = op.inputUntil
			}
		} else if op.expected.Seq == 0 {
			// The receiver can already have a result and partial view before
			// Write returns. Never replace its logical view clock with 5s.
			op.phase = "control-response"
			op.deadline = time.Now().Add(5 * time.Second)
		}
	}
	c.mu.Unlock()
	c.notify()
	return true
}
