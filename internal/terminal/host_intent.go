package terminal

import (
	"context"
	"errors"
	"fmt"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

var ErrHostClipboardUnavailable = errors.New("reliable host clipboard unavailable")

type HostClipboardSource interface {
	NextHostClipboard(context.Context) (*HostClipboardIntent, error)
}

// HostClipboardConsumer activates a local receiver before asynchronous reads
// start. It grants custody only; Claim and observed host Write remain required.
type HostClipboardConsumer interface {
	EnableHostClipboard(ViewTarget) error
	HostClipboardReadReady() bool
}
type hostIntentState uint8

const (
	hostWaiting hostIntentState = iota
	hostClaimed
	hostCompleting
	hostDone
)

// HostClipboardIntent keeps typed payload private until the current local
// target claims it. Claim grants one host invocation, never an approval/input.
// The connection owns unclaimed storage so dropped UI messages cannot leak it.
type HostClipboardIntent struct {
	conn    *PSMuxV2Connection
	target  ViewTarget
	value   *wirev2.ClipboardEvent
	memory  *wirev2.ViewLease
	state   hostIntentState
	done    chan struct{}
	outcome EventDisposition
	err     error
}

func (i *HostClipboardIntent) Target() ViewTarget         { return i.target }
func (i *HostClipboardIntent) Format(s fmt.State, _ rune) { fmt.Fprint(s, "<scoped clipboard intent>") }
func (i *HostClipboardIntent) Claim(target ViewTarget) (string, error) {
	c := i.conn
	c.mu.Lock()
	defer c.mu.Unlock()
	if e := c.checkLocked(); e != nil {
		return "", e
	}
	if target != c.target || target != i.target || c.hostPending != i || i.state != hostWaiting || i.value == nil {
		return "", eventClientError("host-claim")
	}
	i.state = hostClaimed
	return i.value.Text(), nil
}

// Complete is called once after the chosen host attempt ends (including a
// failed/uncertain attempt). It never retries that effect. Same-outcome repeat
// observes the original completion; it cannot issue another host invocation.
func (i *HostClipboardIntent) Complete(ctx context.Context, outcome EventDisposition) error {
	if outcome < EventRequestSent || outcome > EventCancelled {
		return eventClientError("invalid-consumption")
	}
	c := i.conn
	c.mu.Lock()
	if i.state == hostDone || i.state == hostCompleting {
		if i.outcome != outcome {
			c.mu.Unlock()
			return eventClientError("completion-mismatch")
		}
		done := i.done
		c.mu.Unlock()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-done:
		}
		c.mu.Lock()
		e := i.err
		c.mu.Unlock()
		return e
	}
	if c.hostPending != i || i.value == nil || outcome == EventRequestSent && i.state != hostClaimed {
		c.mu.Unlock()
		return eventClientError("host-claim")
	}
	i.state, i.outcome = hostCompleting, outcome
	value := i.value
	c.mu.Unlock()
	e := c.core.ConsumeEvent(ctx, value, outcome)
	c.mu.Lock()
	defer c.mu.Unlock()
	value.Release()
	i.value = nil
	i.memory.Release()
	i.state, i.err = hostDone, e
	if c.hostPending == i {
		c.hostPending = nil
	}
	close(i.done)
	c.pulseLocked()
	c.releaseClosedLocked()
	return e
}
func (c *PSMuxV2Connection) revokeHostLocked() {
	i := c.hostPending
	if i == nil || i.state != hostWaiting {
		return
	}
	i.value.Release()
	i.value = nil
	i.memory.Release()
	i.state, i.outcome, i.err = hostDone, EventCancelled, targetError("revoked")
	c.hostPending = nil
	close(i.done)
}
