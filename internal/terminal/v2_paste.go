package terminal

import "context"

// SubmitPaste preserves one paste gesture and leaves mode selection and line
// ending normalization to the original pane handler. It reads no clipboard,
// appends no Enter, and shares the text/key FIFO and native retirement credit.
func (c *PSMuxV2View) SubmitPaste(ctx context.Context, text string) (InputResult, error) {
	if text == "" {
		return InputResult{State: InputNotSent}, nil
	}
	return c.submitInput(ctx, "paste", text)
}
