package terminal

import (
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

// WheelConnection retains the host's modifiers. Legacy Scroll has no such
// signal and is never used as a modified-wheel fallback.
type WheelConnection interface {
	Wheel(context.Context, int, int, bool, uint8) error
}

func (c *PSMuxV2Connection) Wheel(ctx context.Context, x, y int, up bool, modifiers uint8) error {
	if x < 0 || x >= MaxWidth || y < 0 || y >= MaxHeight || modifiers > 7 {
		return &inputNotSentError{reason: "wheel-bounds"}
	}
	return c.input(ctx, func(ctx context.Context) (InputResult, error) {
		action := wirev2.MouseWheelDown
		if up {
			action = wirev2.MouseWheelUp
		}
		r, e := c.core.SubmitWheel(ctx, wirev2.MouseCommand{Action: action, Button: 3, Modifiers: modifiers, X: uint16(x), Y: uint16(y)})
		if e != nil {
			state := InputNotSent
			if r.State == CommandUncertain {
				state = InputUncertain
			}
			return InputResult{State: state}, e
		}
		c.requireStateCapture()
		if r.State == CommandApplied {
			if r.NativeWritten {
				return InputResult{State: InputWritten, QueuedItems: r.QueuedItems}, nil
			}
			return InputResult{State: InputNotSent}, nil
		}
		if r.State == CommandRejected {
			if r.Reason == "mode-ignored" {
				return InputResult{State: InputNotSent}, nil
			}
			return InputResult{State: InputRejected, Reason: r.Reason}, nil
		}
		return InputResult{State: InputUncertain}, targetError("wheel-unconfirmed")
	})
}
