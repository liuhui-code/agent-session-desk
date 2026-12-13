package terminal

import (
	"context"
	"errors"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

// SelectionQuoteConnection requests the native selection on an exact applied
// frame. The returned request identifies a reliable user_yank, not PTY input
// or permission to use the host clipboard. No screen-text reconstruction.
type SelectionQuoteConnection interface {
	SelectionQuoteAvailable() bool
	RequestSelectionQuote(context.Context, FrameIdentity) (uint64, error)
}

func (c *PSMuxV2Connection) SelectionQuoteAvailable() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.core.mu.Lock()
	defer c.core.mu.Unlock()
	return c.bound && !c.revoked && !c.core.closed && c.hostConsumer && c.hostSubscribed && c.hostPending == nil && !c.hostUnavailable && c.core.inputs.copyInteraction
}

func (c *PSMuxV2Connection) RequestSelectionQuote(ctx context.Context, frame FrameIdentity) (uint64, error) {
	var id uint64
	err := c.input(ctx, func(ctx context.Context) (InputResult, error) {
		c.mu.Lock()
		valid := frame == c.frame && frame.Binding != [16]byte{} && c.selection && !c.copyPrompt && c.hostConsumer && !c.hostUnavailable && c.hostPending == nil
		c.mu.Unlock()
		c.core.mu.Lock()
		valid = valid && c.core.geometry.copy && c.core.inputs.copyInteraction
		c.core.mu.Unlock()
		if !valid {
			return InputResult{State: InputRejected, Reason: "selection-changed"}, nil
		}
		if e := c.ensureHostSubscription(ctx); e != nil {
			if errors.Is(e, ErrHostClipboardUnavailable) {
				return InputResult{State: InputRejected, Reason: "selection-unavailable"}, nil
			}
			return InputResult{State: InputNotSent}, e
		}
		// The product installs C-c = copy-selection-no-clear only on its own
		// validated backend. The original frame and native copy mode are checked
		// before this action; it can never become a live terminal interrupt.
		r, e := c.core.CopyStateCommand(ctx, wirev2.CopyCommand{Action: wirev2.CopyKey, Text: "C-c"})
		if e != nil {
			state := InputNotSent
			if r.State == CommandUncertain {
				state = InputUncertain
			}
			return InputResult{State: state}, e
		}
		c.requireStateCapture()
		if r.State == CommandRejected || r.State == CommandApplied && r.YankEventID == 0 {
			return InputResult{State: InputRejected, Reason: "selection-unavailable"}, nil
		}
		if r.State != CommandApplied {
			return InputResult{State: InputUncertain}, targetError("selection-unconfirmed")
		}
		id = r.RequestID
		return InputResult{State: InputNotSent}, nil
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

// SelectionRequestID exposes only the authenticated native yank origin. Program
// OSC52, stale targets and already consumed events cannot become a selection.
func (i *HostClipboardIntent) SelectionRequestID() (uint64, bool) {
	c := i.conn
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.checkLocked() != nil || c.hostPending != i || i.state != hostWaiting || i.value == nil {
		return 0, false
	}
	h := i.value.Header()
	return h.RequestID, h.Source == "user_yank" && h.Audience == "origin_binding" && h.RequestID != 0
}

// BorrowSelectionQuote is synchronous custody inspection, not a host Claim or
// input authorization. The caller must finish reading before Complete/Close,
// and consume with EventRejected (no host effect). It must not retain this text.
func (i *HostClipboardIntent) BorrowSelectionQuote(target ViewTarget, request uint64) (string, error) {
	c := i.conn
	c.mu.Lock()
	defer c.mu.Unlock()
	if e := c.checkLocked(); e != nil {
		return "", e
	}
	if request == 0 || target != c.target || target != i.target || c.hostPending != i || i.state != hostWaiting || i.value == nil {
		return "", eventClientError("selection-claim")
	}
	h := i.value.Header()
	if h.Source != "user_yank" || h.Audience != "origin_binding" || h.RequestID != request {
		return "", eventClientError("selection-origin")
	}
	return i.value.Text(), nil
}
