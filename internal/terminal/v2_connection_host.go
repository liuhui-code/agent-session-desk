package terminal

import (
	"context"
	"time"
	"unsafe"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

var _ HostClipboardSource = (*PSMuxV2Connection)(nil)
var _ HostClipboardConsumer = (*PSMuxV2Connection)(nil)

func (c *PSMuxV2Connection) EnableHostClipboard(t ViewTarget) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e := c.checkLocked(); e != nil {
		return e
	}
	if t != c.target {
		return targetError("identity")
	}
	c.hostConsumer = true
	return nil
}
func (c *PSMuxV2Connection) HostClipboardReadReady() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hostConsumer && c.hostSubscribed && !c.hostReading && c.hostPending == nil && c.checkLocked() == nil
}

// Called only inside the original ordered input gate, after the applied ACK.
func (c *PSMuxV2Connection) ensureHostSubscription(ctx context.Context) error {
	c.mu.Lock()
	active, subscribed := c.hostConsumer, c.hostSubscribed
	c.mu.Unlock()
	if !active {
		return ErrHostClipboardUnavailable
	}
	if subscribed {
		return nil
	}
	enabled, e := c.core.SubscribeProgramClipboard(ctx)
	if e != nil {
		return e
	}
	c.mu.Lock()
	c.hostSubscribed, c.hostUnavailable = enabled, !enabled
	c.mu.Unlock()
	if !enabled {
		return ErrHostClipboardUnavailable
	}
	return nil
}

// NextHostClipboard has one reader and one pending owner, independent of the
// replaceable screen. A subscription is not permission to call the host.
func (c *PSMuxV2Connection) NextHostClipboard(ctx context.Context) (*HostClipboardIntent, error) {
	c.mu.Lock()
	if e := c.checkLocked(); e != nil {
		c.mu.Unlock()
		return nil, e
	}
	if c.hostUnavailable {
		c.mu.Unlock()
		return nil, ErrHostClipboardUnavailable
	}
	if c.hostReading || c.hostPending != nil {
		c.mu.Unlock()
		return nil, eventClientError("host-reader-pending")
	}
	c.hostConsumer = true
	c.hostReading = true
	subscribed := c.hostSubscribed
	c.mu.Unlock()
	defer func() { c.mu.Lock(); c.hostReading = false; c.releaseClosedLocked(); c.mu.Unlock() }()
	memory := c.core.budget.Reserve(uint64(unsafe.Sizeof(HostClipboardIntent{})) + 256)
	if memory == nil {
		return nil, eventClientError("budget-limit")
	}
	transferred := false
	defer func() {
		if !transferred {
			memory.Release()
		}
	}()
	if !subscribed {
		if e := c.enter(ctx, true); e != nil {
			return nil, e
		}
		// UI visibility may cancel this reader while its reliable subscription
		// is already on the wire. Finish that bounded handshake before retiring
		// the reader; cancelling an uncertain control write closes the stream.
		handshake, stop := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		enabled, e := func() (bool, error) {
			defer stop()
			defer c.leave()
			if e := c.settle(handshake); e != nil {
				return false, e
			}
			e := c.ensureHostSubscription(handshake)
			return e == nil, e
		}()
		if e != nil {
			return nil, e
		}
		c.mu.Lock()
		c.hostSubscribed = enabled
		c.hostUnavailable = !enabled
		c.mu.Unlock()
		if !enabled {
			return nil, ErrHostClipboardUnavailable
		}
	}
	value, e := c.core.NextEvent(ctx)
	if e != nil {
		return nil, e
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if e = c.checkLocked(); e != nil {
		value.Release()
		return nil, e
	}
	intent := &HostClipboardIntent{conn: c, target: c.target, value: value, memory: memory, done: make(chan struct{})}
	c.hostPending = intent
	transferred = true
	return intent, nil
}

// ReserveHostOutput funds generated output and its buffered duplicate before
// the single host attempt. Release only after that output really retires.
func (i *HostClipboardIntent) ReserveHostOutput(bytes uint64) (*wirev2.ViewLease, error) {
	c := i.conn
	c.mu.Lock()
	defer c.mu.Unlock()
	if e := c.checkLocked(); e != nil {
		return nil, e
	}
	if c.hostPending != i || i.state != hostClaimed {
		return nil, eventClientError("host-claim")
	}
	lease := c.core.budget.Reserve(bytes)
	if lease == nil {
		return nil, eventClientError("budget-limit")
	}
	return lease, nil
}
