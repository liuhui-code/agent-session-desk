package terminal

import (
	"context"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

// Caller holds c.mu. One reserved owner per receipt class, and no ACK-of-ACK.
// A queued cumulative value can grow; a started record is immutable.
func (c *PSMuxV2View) scheduleEventReceiptsLocked() error {
	if c.closed {
		return nil
	}
	for _, r := range []struct {
		kind                        v2OpKind
		slot                        int
		want, sent, demand, receipt uint64
	}{
		{v2EventReceived, v2EventReceivedSlot, c.events.received, c.events.receivedSent, c.events.receiveDemand, c.events.receiveReceipt},
		{v2EventConsumed, v2EventConsumedSlot, min(c.events.complete, c.events.receivedSent), c.events.consumedSent, c.events.consumeDemand, c.events.consumeReceipt},
	} {
		if r.want == 0 || r.want <= r.sent && r.demand <= r.receipt {
			continue
		}
		if op := c.ops[r.slot]; op != nil {
			if !op.started && !op.finished && (r.want > op.seq || r.demand > op.evidence) {
				data, e := wirev2.EncodeEventReceipt(op.id, c.scope.Binding, r.want, r.kind == v2EventConsumed)
				if e != nil {
					return e
				}
				if cap(data) > v2ControlCapacity {
					return wirev2.NewFailure("event-control", "capacity", 0, 0, nil)
				}
				op.payload = data
				op.seq = r.want
				op.evidence = r.demand
			}
			continue
		}
		op, e := c.reserveOperationLocked(context.Background(), r.kind, 0, 0, r.want, false)
		if e != nil {
			return e
		}
		op.evidence = r.demand
	}
	return nil
}
func (c *PSMuxV2View) eventWriteEndedLocked(op *v2Operation) {
	if c.closed || !op.written {
		return
	}
	if op.kind == v2Subscribe && op.finished {
		c.events.ready = op.eventEnabled
		c.notifyEventsLocked()
	}
	switch op.kind {
	case v2EventReceived:
		c.events.receivedSent = max(c.events.receivedSent, op.seq)
		c.events.receiveReceipt = max(c.events.receiveReceipt, op.evidence)
	case v2EventConsumed:
		c.events.consumedSent = max(c.events.consumedSent, op.seq)
		c.events.consumeReceipt = max(c.events.consumeReceipt, op.evidence)
		for c.events.count > 0 {
			s := &c.events.slots[c.events.head]
			if s.value.Header().DeliverySeq > c.events.consumedSent {
				break
			}
			c.events.bytes -= s.bytes
			s.value.Release()
			close(s.done)
			*s = v2EventSlot{}
			c.events.head = (c.events.head + 1) % wirev2.MaxPendingEvents
			c.events.count--
		}
	}
}
