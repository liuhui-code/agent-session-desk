package terminal

import (
	"context"
	"errors"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

var _ ProgramMouseConnection = (*PSMuxV2Connection)(nil)

func (c *PSMuxV2Connection) ProgramMouseAvailable() bool {
	c.core.mu.Lock()
	defer c.core.mu.Unlock()
	return c.core.inputs.mouse && !c.core.closed
}
func (c *PSMuxV2Connection) Mouse(ctx context.Context, action, button string, modifiers uint8, x, y int) error {
	actions := map[string]wirev2.MouseAction{"down": wirev2.MousePress, "up": wirev2.MouseRelease, "drag": wirev2.MouseDrag, "move": wirev2.MouseHover, "wheel-up": wirev2.MouseWheelUp, "wheel-down": wirev2.MouseWheelDown}
	buttons := map[string]uint8{"left": 0, "middle": 1, "right": 2, "none": 3}
	a, valid := actions[action]
	b, ok := buttons[button]
	if !valid || !ok || x < 0 || x >= MaxWidth || y < 0 || y >= MaxHeight || modifiers > 7 {
		return &inputNotSentError{reason: "mouse-bounds"}
	}
	e := c.input(ctx, func(ctx context.Context) (InputResult, error) {
		return c.core.SubmitMouse(ctx, wirev2.MouseCommand{Action: a, Button: b, Modifiers: modifiers, X: uint16(x), Y: uint16(y)})
	})
	var refusal *inputNotSentError
	if errors.As(e, &refusal) && refusal.reason == "mode-ignored" {
		return nil
	}
	return e
}
