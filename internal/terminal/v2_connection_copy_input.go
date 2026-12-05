package terminal

import (
	"context"
	"errors"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

// routeInput chooses the native mode only AFTER the original input gate and
// applied-ACK fence. A queued key cannot use an obsolete pre-Apply copy flag.
// Copy mutations carry their own state evidence, never a false PTY-written
// receipt. The Connection returns no stronger Agent/host acceptance evidence.
func (c *PSMuxV2Connection) routeInput(ctx context.Context, operation, text string) error {
	return c.input(ctx, func(ctx context.Context) (InputResult, error) {
		c.core.mu.Lock()
		copy := c.core.geometry.copy && c.core.inputs.copyInteraction
		c.core.mu.Unlock()
		if !copy {
			return c.core.submitInput(ctx, operation, text)
		}
		action := wirev2.CopyText
		if operation == "key" || operation == "keys" {
			action = wirev2.CopyKey
		}
		return c.performCopyInput(ctx, wirev2.CopyCommand{Action: action, Text: text})
	})
}

// A wire mutation consumes the old baseline even on a known native refusal.
// Rebuild before later input; never wait for a discovery/poll tick or retry it.
func (c *PSMuxV2Connection) requireStateCapture() {
	c.mu.Lock()
	c.needsCapture = true
	c.pulseLocked()
	c.mu.Unlock()
	c.notify()
}

func (c *PSMuxV2Connection) performCopyInput(ctx context.Context, command wirev2.CopyCommand) (InputResult, error) {
	if e := c.ensureHostSubscription(ctx); e != nil {
		c.mu.Lock()
		disabled := errors.Is(e, ErrHostClipboardUnavailable) && c.hostConsumer && c.hostUnavailable && c.checkLocked() == nil
		c.mu.Unlock()
		if !disabled {
			if errors.Is(e, ErrHostClipboardUnavailable) {
				e = &inputNotSentError{reason: "host-clipboard-unavailable"}
			}
			return InputResult{State: InputNotSent}, e
		}
		// A completed negative subscription is a backend policy decision, not
		// missing host observability. Main may perform local copy only; it
		// still refuses enabled-policy yanks without a trusted subscription.
	}
	var r CopyStateResult
	var e error
	if command.Pointer() {
		r, e = c.core.CopyPointerCommand(ctx, command)
	} else {
		r, e = c.core.CopyStateCommand(ctx, command)
	}
	if e != nil {
		state := InputNotSent
		if r.State == CommandUncertain {
			state = InputUncertain
		}
		return InputResult{State: state}, e
	}
	switch r.State {
	case CommandApplied:
		c.requireStateCapture()
		// No PTY bytes were written: the typed copy_result remains the authority.
		return InputResult{State: InputNotSent}, nil
	case CommandRejected:
		c.requireStateCapture()
		return InputResult{State: InputRejected, Reason: r.Reason}, nil
	default:
		return InputResult{State: InputUncertain}, targetError("copy-unconfirmed")
	}
}
