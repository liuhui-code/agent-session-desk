package terminal

import "context"

// Connection operates one validated terminal Run. Calls are not agent task
// receipts. Close only detaches the client; callers stop a Run separately.
type Connection interface {
	InputPolicy() KeyboardPolicy
	Next(context.Context) (Screen, error)
	SendText(context.Context, string) error
	SendKey(context.Context, string) error
	SendKeyEvent(context.Context, KeyEvent) error
	Paste(context.Context, string) error
	Resize(context.Context, int, int) error
	Refresh(context.Context) error
	Scroll(context.Context, int, int, bool) error
	Close() error
}

// CopyModeConnection is an optional native copy/search capability. The server
// owns its bounded history, selection and key bindings; this adds no log copy.
type CopyModeConnection interface {
	EnterCopyMode(context.Context) error
}

// InputDrainConnection opts a validated input connection into native completion
// barriers. All terminal mutations must be admitted before their method returns.
// Drain observes only that connection's prior inputs, respects ctx and reports
// uncertainty; it never retries input or grants Session/Run/focus authority.
// Legacy connections without this capability retain their original contract.
type InputDrainConnection interface {
	DrainInputs(context.Context) error
}
