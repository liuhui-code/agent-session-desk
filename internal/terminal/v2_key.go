package terminal

import "context"

func (c *PSMuxV2View) InputPolicy() KeyboardPolicy { return PSMuxInputPolicy() }

// SubmitKey uses the same semantic policy as the legacy endpoint. Ignored
// releases/modifier-only events return not-sent with no identity spent. Named
// keys are encoded by the original backend handler using the live pane modes.
func (c *PSMuxV2View) SubmitKey(ctx context.Context, event KeyEvent) (InputResult, error) {
	plan, err := c.InputPolicy().Plan(event)
	if err != nil {
		return InputResult{State: InputNotSent}, err
	}
	if plan.Disposition != KeyTransmit {
		return InputResult{State: InputNotSent}, nil
	}
	encoded := plan.Encoding
	if encoded.Name == "" {
		return c.SubmitText(ctx, encoded.Text)
	}
	operation := "keys"
	if encoded.SingleKey {
		operation = "key"
	}
	return c.submitInput(ctx, operation, encoded.Name)
}
