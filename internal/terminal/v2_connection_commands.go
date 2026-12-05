package terminal

import (
	"context"
	"errors"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

var ErrInputNotSent = errors.New("terminal input not sent")

type inputNotSentError struct{ reason string }

func (e *inputNotSentError) Error() string        { return "Terminal input not sent: " + e.reason }
func (e *inputNotSentError) Is(target error) bool { return target == ErrInputNotSent }

func (c *PSMuxV2Connection) stateCommand(ctx context.Context, perform func(context.Context) (bool, error)) error {
	if e := c.beginWriting(); e != nil {
		return e
	}
	defer c.endWriting()
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if e := c.enter(ctx, true); e != nil {
		return e
	}
	defer c.leave()
	if e := c.settle(ctx); e != nil {
		return e
	}
	applied, e := perform(ctx)
	if e != nil {
		if c.core.knownInputRefusal(e) {
			return &inputNotSentError{reason: "mode-or-capacity"}
		}
		return e
	}
	c.requireStateCapture()
	if !applied {
		return &inputNotSentError{reason: "mode-refused"}
	}
	return nil
}
func (c *PSMuxV2Connection) Resize(ctx context.Context, width, height int) error {
	if !validSize(width, height) {
		return &inputNotSentError{reason: "viewport-bounds"}
	}
	if !c.core.inputs.viewport {
		return &inputNotSentError{reason: "viewport-unavailable"}
	}
	return c.stateCommand(ctx, func(ctx context.Context) (bool, error) {
		r, e := c.core.ResizeViewport(ctx, uint16(width), uint16(height))
		return r.State == ViewportApplied, e
	})
}
func (c *PSMuxV2Connection) EnterCopyMode(ctx context.Context) error {
	if !c.core.inputs.copyState {
		return &inputNotSentError{reason: "copy-unavailable"}
	}
	return c.stateCommand(ctx, func(ctx context.Context) (bool, error) {
		r, e := c.core.CopyStateCommand(ctx, wirev2.CopyCommand{Action: wirev2.CopyEnter})
		return r.State == CommandApplied, e
	})
}
func (c *PSMuxV2Connection) Scroll(ctx context.Context, x, y int, up bool) error {
	// Program wheel must use actual mouse delivery, never fake arrow input.
	return &inputNotSentError{reason: "mouse-unavailable"}
}

func (c *PSMuxV2Connection) beginWriting() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e := c.checkLocked(); e != nil {
		return e
	}
	if c.writing {
		return &inputNotSentError{reason: "capacity"}
	}
	c.writing = true
	return nil
}
func (c *PSMuxV2Connection) endWriting() {
	c.mu.Lock()
	c.writing = false
	c.releaseClosedLocked()
	c.mu.Unlock()
}
func (c *PSMuxV2Connection) releaseClosedLocked() {
	if c.revoked && !c.writing && !c.reading && !c.hostReading && c.hostPending == nil {
		c.ack = nil
		c.memory.Release()
	}
}

// Only a local pre-admission refusal can keep the interactive binding alive.
// Protocol/native failures and uncertain started operations remain terminal.
func (c *PSMuxV2View) knownInputRefusal(err error) bool {
	var failure *wirev2.Error
	if !errors.As(err, &failure) {
		return false
	}
	c.mu.Lock()
	closed := c.closed
	c.mu.Unlock()
	if closed {
		return false
	}
	switch failure.Phase {
	case "input", "mouse", "viewport", "copy-state", "copy-pointer", "event", "control":
		switch failure.Reason {
		case "unavailable", "capacity", "budget-limit", "view-credit", "bounds", "command", "gesture-state", "gesture-active", "gesture-owner-required", "mode-refused", "mode-stale", "subscription-pending":
			return true
		}
	}
	return false
}
