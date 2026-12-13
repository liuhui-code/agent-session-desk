package terminal

import (
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

var _ PointerConnection = (*PSMuxV2Connection)(nil)
var _ CopyDragConnection = (*PSMuxV2Connection)(nil)
var _ CopyPointerAvailability = (*PSMuxV2Connection)(nil)

func (c *PSMuxV2Connection) CopyPointerAvailable() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.core.mu.Lock()
	defer c.core.mu.Unlock()
	return c.bound && !c.revoked && c.hostConsumer && c.core.inputs.copyPointer && !c.core.closed
}
func (c *PSMuxV2Connection) Pointer(ctx context.Context, action string, x, y int) error {
	if x < -MaxWidth || x >= MaxWidth || y < -MaxHeight || y >= MaxHeight {
		return &inputNotSentError{reason: "copy-pointer-bounds"}
	}
	// Retire only the original gesture reservation. The native selection stays
	// exactly as displayed; no release/yank helper runs, and edge scrolling is
	// driven solely by client drag packets (not by a held server mouse state).
	if action == "up" {
		return c.CancelCopyPointer(ctx)
	}
	var a wirev2.CopyAction
	switch action {
	case "down":
		a = wirev2.CopyPointerDown
	case "drag":
		a = wirev2.CopyPointerDrag
	default:
		return &inputNotSentError{reason: "copy-pointer-action"}
	}

	return c.input(ctx, func(ctx context.Context) (InputResult, error) {
		return c.performCopyInput(ctx, wirev2.CopyCommand{Action: a, X: int16(x), Y: int16(y)})
	})
}
func (c *PSMuxV2Connection) BeginCopyDrag(ctx context.Context, ax, ay, x, y int) error {
	if ax < 0 || ax >= MaxWidth || ay < 0 || ay >= MaxHeight || x < -MaxWidth || x >= MaxWidth || y < -MaxHeight || y >= MaxHeight {
		return &inputNotSentError{reason: "copy-pointer-bounds"}
	}
	return c.input(ctx, func(ctx context.Context) (InputResult, error) {
		return c.performCopyInput(ctx, wirev2.CopyCommand{Action: wirev2.CopyDragBegin, DX: int16(ax), DY: int16(ay), X: int16(x), Y: int16(y)})
	})
}

// Cancellation stays on the original ordered input gate; it cannot race the
// original press receipt or authorize a different Run through a stale view.
func (c *PSMuxV2Connection) CancelCopyPointer(ctx context.Context) error {
	c.mu.Lock()
	e := c.checkLocked()
	c.mu.Unlock()
	if e != nil {
		return e
	}
	c.core.mu.Lock()
	active := c.core.copyGesture != nil
	c.core.mu.Unlock()
	if !active {
		return nil
	}
	return c.input(ctx, func(ctx context.Context) (InputResult, error) {
		return c.performCopyInput(ctx, wirev2.CopyCommand{Action: wirev2.CopyPointerCancel})
	})
}
