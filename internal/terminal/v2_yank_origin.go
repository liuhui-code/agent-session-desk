package terminal

import (
	"context"
	"net"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type v2YankOrigin struct {
	request, event uint64
	confirmed      bool
	future         bool
	gesture        uint64
	until          time.Time
}

func OpenPSMuxV2CopyInteraction(ctx context.Context, conn net.Conn, opts PSMuxOptions, offered wirev2.Features) (*PSMuxV2View, *wirev2.DecodedView, error) {
	return openPSMuxV2(ctx, conn, opts, offered, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.CopyState|wirev2.CopyInteraction|(offered&(wirev2.Viewport|wirev2.ProgramMouse)))
}
func (c *PSMuxV2View) originLocked(id uint64) *v2YankOrigin {
	for i := range c.yankOrigins {
		if c.yankOrigins[i].request == id && !c.yankOrigins[i].future {
			return &c.yankOrigins[i]
		}
	}
	return nil
}
func (c *PSMuxV2View) originCapacityLocked() bool    { return c.originLocked(0) != nil }
func (c *PSMuxV2View) reserveOriginLocked(id uint64) { *c.originLocked(0) = v2YankOrigin{request: id} }
func (c *PSMuxV2View) rejectOriginLocked(id uint64) error {
	if o := c.originLocked(id); o != nil {
		if o.event != 0 {
			return eventClientError("yank-result")
		}
		*o = v2YankOrigin{}
	}
	return nil
}

// Event receipt is custody, not a permission to execute a host effect. A yank
// must match its original request's explicit copy result in either wire order.
func (c *PSMuxV2View) admitYankLocked(h wirev2.ClipboardHeader) (bool, error) {
	if !c.inputs.copyInteraction {
		return false, eventClientError("yank-unavailable")
	}
	o := c.originLocked(h.RequestID)
	if o == nil || o.event != 0 && o.event != h.EventID {
		return false, eventClientError("yank-origin")
	}
	o.event = h.EventID
	if o.confirmed {
		*o = v2YankOrigin{}
		return true, nil
	}
	return false, nil
}
func (c *PSMuxV2View) confirmYankLocked(op *v2Operation, r wirev2.CopyStateReply) error {
	if op.copyInteraction != r.HasYank {
		return eventClientError("yank-result")
	}
	if !op.copyInteraction {
		return nil
	}
	o := c.originLocked(op.id)
	if o == nil || o.confirmed || o.event != 0 && o.event != r.YankEventID {
		return eventClientError("yank-origin")
	}
	if r.YankEventID == 0 {
		*o = v2YankOrigin{}
		return nil
	}
	if o.event == 0 {
		o.event = r.YankEventID
		o.confirmed = true
		o.until = time.Now().Add(30 * time.Second)
		return nil
	}
	for i := 0; i < c.events.count; i++ {
		s := &c.events.slots[(c.events.head+i)%wirev2.MaxPendingEvents]
		h := s.value.Header()
		if h.RequestID == op.id && h.EventID == r.YankEventID {
			s.verified = true
			*o = v2YankOrigin{}
			c.notifyEventsLocked()
			return nil
		}
	}
	return eventClientError("yank-origin")
}

func (c *PSMuxV2View) yankDeadlineLocked(now, next time.Time) (time.Time, error) {
	for _, o := range c.yankOrigins {
		if o.request == 0 || o.until.IsZero() {
			continue
		}
		if !o.until.After(now) {
			return next, eventClientError("yank-source-timeout")
		}
		if o.until.Before(next) {
			next = o.until
		}
	}
	return next, nil
}
