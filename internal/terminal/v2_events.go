package terminal

import (
	"context"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type EventDisposition uint8

const (
	EventRequestSent EventDisposition = iota + 1
	EventRejected
	EventFailed
	EventCancelled
)

type v2EventSlot struct {
	value               *wirev2.ClipboardEvent
	bytes               int
	delivered, verified bool
	outcome             EventDisposition
	done                chan struct{}
}
type v2SeenEvent struct{ seq, source, request uint64 }
type v2Events struct {
	seen                                                         [wirev2.MaxPendingEvents]v2SeenEvent
	slots                                                        [wirev2.MaxPendingEvents]v2EventSlot
	head, count, bytes                                           int
	received, lastSource, receivedSent, consumedSent, complete   uint64
	receiveDemand, receiveReceipt, consumeDemand, consumeReceipt uint64
	enabled, ready, reading, known                               bool
	subscribing                                                  *v2Operation
	wake                                                         chan struct{}
}

func eventClientError(reason string) error { return wirev2.NewFailure("event", reason, 0, 0, nil) }
func (c *PSMuxV2View) notifyEventsLocked() {
	select {
	case c.events.wake <- struct{}{}:
	default:
	}
}
func (c *PSMuxV2View) closeEventsLocked() {
	for i := range c.events.slots {
		s := &c.events.slots[i]
		if s.value != nil {
			s.value.Release()
			close(s.done)
			*s = v2EventSlot{}
		}
	}
	c.yankOrigins = [wirev2.MaxPendingEvents]v2YankOrigin{}
	c.events.count = 0
	c.events.bytes = 0
	c.events.ready = false
	c.events.known = false
	c.events.enabled = false
	c.notifyEventsLocked()
}

// SubscribeProgramClipboard enables intent reception, not a host permission.
// It leaves the default runtime unchanged and performs no clipboard operation.
func (c *PSMuxV2View) SubscribeProgramClipboard(ctx context.Context) (bool, error) {
	op, e := c.reserve(ctx, v2Subscribe, 0, 0, 0)
	if e != nil {
		return false, e
	}
	if op == nil {
		return true, nil
	}
	_, e = c.wait(ctx, op)
	if e != nil {
		return false, e
	}
	c.mu.Lock()
	c.events.known = !c.closed && op.finished && op.err == nil && op.writeEnded
	c.mu.Unlock()
	return op.eventEnabled, nil
}

// NextEvent has one ordered consumer. Returned immutable storage needs Release;
// releasing it alone never completes an intent or returns server credit.
func (c *PSMuxV2View) NextEvent(ctx context.Context) (*wirev2.ClipboardEvent, error) {
	c.mu.Lock()
	if c.events.reading {
		c.mu.Unlock()
		return nil, eventClientError("reader-pending")
	}
	c.events.reading = true
	c.mu.Unlock()
	defer func() { c.mu.Lock(); c.events.reading = false; c.mu.Unlock() }()
	for {
		c.mu.Lock()
		if e := ctx.Err(); e != nil {
			c.mu.Unlock()
			return nil, e
		}
		if c.closed {
			e := c.firstErr
			c.mu.Unlock()
			return nil, e
		}
		if !c.events.ready {
			c.mu.Unlock()
			return nil, eventClientError("not-subscribed")
		}
		for i := 0; i < c.events.count; i++ {
			s := &c.events.slots[(c.events.head+i)%wirev2.MaxPendingEvents]
			if !s.delivered {
				if !s.verified {
					break
				}
				if !s.value.Retain() {
					c.mu.Unlock()
					return nil, eventClientError("owner-ended")
				}
				s.delivered = true
				v := s.value
				c.mu.Unlock()
				return v, nil
			}
		}
		c.mu.Unlock()
		select {
		case <-ctx.Done():
		case <-c.done:
		case <-c.events.wake:
		}
	}
}

// ConsumeEvent reports a completed local disposition, never invokes the host,
// and waits for its cumulative receipt's actual Write to finish. Timeout while
// waiting does not undo the local disposition or authorize repeating a host act.
func (c *PSMuxV2View) ConsumeEvent(ctx context.Context, event *wirev2.ClipboardEvent, outcome EventDisposition) error {
	if event == nil || outcome < EventRequestSent || outcome > EventCancelled {
		return eventClientError("invalid-consumption")
	}
	c.mu.Lock()
	if c.closed {
		e := c.firstErr
		c.mu.Unlock()
		return e
	}
	if e := ctx.Err(); e != nil {
		c.mu.Unlock()
		return e
	}
	h := event.Header()
	if h.Scope != c.scope || h.DeliverySeq == 0 {
		c.mu.Unlock()
		return eventClientError("scope")
	}
	if h.DeliverySeq <= c.events.consumedSent {
		c.mu.Unlock()
		return nil
	}
	var slot *v2EventSlot
	for i := 0; i < c.events.count; i++ {
		s := &c.events.slots[(c.events.head+i)%wirev2.MaxPendingEvents]
		if s.value == event {
			slot = s
			break
		}
	}
	if slot == nil || !slot.delivered {
		c.mu.Unlock()
		return eventClientError("not-owned")
	}
	if slot.outcome != 0 && slot.outcome != outcome {
		c.mu.Unlock()
		return eventClientError("completion-mismatch")
	}
	slot.outcome = outcome
	previousComplete := c.events.complete
	done := slot.done
	for i := 0; i < c.events.count; i++ {
		s := &c.events.slots[(c.events.head+i)%wirev2.MaxPendingEvents]
		if s.outcome == 0 {
			break
		}
		c.events.complete = s.value.Header().DeliverySeq
	}
	var e error
	if c.events.complete > previousComplete {
		e = eventDemand(&c.events.consumeDemand)
	}
	if e == nil {
		e = c.scheduleEventReceiptsLocked()
	}
	c.mu.Unlock()
	if e != nil {
		return c.fail(e)
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-c.done:
	case <-done:
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return c.firstErr
	}
	return nil
}

func (c *PSMuxV2View) acceptEvent(data []byte) (failure error) {
	return c.acceptEventDecode(len(data), func() (*wirev2.ClipboardEvent, error) { return wirev2.DecodeClipboardEvent(data, c.scope, c.budget) })
}
func (c *PSMuxV2View) acceptEventDecode(bytes int, decode func() (*wirev2.ClipboardEvent, error)) (failure error) {
	value, e := decode()
	c.mu.Lock()
	defer func() {
		if failure != nil {
			failure = c.failStateLocked(failure)
		}
		c.mu.Unlock()
	}()
	if c.closed {
		if value != nil {
			value.Release()
		}
		return c.firstErr
	}
	if e != nil {
		return e
	}
	if !c.events.enabled {
		value.Release()
		return eventClientError("not-subscribed")
	}
	h := value.Header()
	if h.DeliverySeq <= c.events.received {
		value.Release()
		seen := c.events.seen[h.DeliverySeq%wirev2.MaxPendingEvents]
		if seen.seq == h.DeliverySeq {
			if seen.source != h.EventID || seen.request != h.RequestID {
				return eventClientError("sequence")
			}
		} else {
			if c.events.received < wirev2.MaxPendingEvents {
				return eventClientError("sequence")
			}
			oldest := c.events.seen[(c.events.received-wirev2.MaxPendingEvents+1)%wirev2.MaxPendingEvents]
			if oldest.seq == 0 || h.EventID >= oldest.source {
				return eventClientError("sequence")
			}
		}
		if e := eventDemand(&c.events.receiveDemand); e != nil {
			return e
		}
		if h.DeliverySeq <= c.events.complete {
			if e := eventDemand(&c.events.consumeDemand); e != nil {
				return e
			}
		}
		return c.scheduleEventReceiptsLocked()
	}
	if c.events.received == ^uint64(0) || h.DeliverySeq != c.events.received+1 || h.EventID <= c.events.lastSource {
		value.Release()
		return eventClientError("sequence")
	}
	if c.events.count == wirev2.MaxPendingEvents || c.events.bytes+bytes > wirev2.MaxPendingEventBytes {
		value.Release()
		return eventClientError("capacity")
	}
	verified := true
	if h.Source == "user_yank" {
		var e error
		verified, e = c.admitYankLocked(h)
		if e != nil {
			value.Release()
			return e
		}
	}
	s := &c.events.slots[(c.events.head+c.events.count)%wirev2.MaxPendingEvents]
	*s = v2EventSlot{verified: verified, value: value, bytes: bytes, done: make(chan struct{})}
	c.events.count++
	c.events.bytes += bytes
	c.events.received = h.DeliverySeq
	c.events.lastSource = h.EventID
	c.events.seen[h.DeliverySeq%wirev2.MaxPendingEvents] = v2SeenEvent{h.DeliverySeq, h.EventID, h.RequestID}
	if e := eventDemand(&c.events.receiveDemand); e != nil {
		return e
	}
	c.notifyEventsLocked()
	return c.scheduleEventReceiptsLocked()
}

func eventDemand(v *uint64) error {
	if *v == ^uint64(0) {
		return eventClientError("sequence-exhausted")
	}
	*v++
	return nil
}
