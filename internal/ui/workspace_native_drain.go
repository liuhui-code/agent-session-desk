package ui

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// A drain error follows an accepted terminal action. Its cause cannot make the
// action safely not-sent, even if that cause also matches a recoverable key.
// Keep typed classification without formatting arbitrary endpoint details.
type workspaceNativeDrainFailure struct{ cause error }

func (*workspaceNativeDrainFailure) Error() string {
	return "Terminal input completion unconfirmed; input will not be replayed"
}
func (e *workspaceNativeDrainFailure) Unwrap() error { return e.cause }
func (e *workspaceNativeDrainFailure) Format(s fmt.State, verb rune) {
	if verb == 'q' {
		_, _ = fmt.Fprintf(s, "%q", e.Error())
		return
	}
	_, _ = io.WriteString(s, e.Error())
}
func nativeDrainFailed(err error) bool {
	var drain *workspaceNativeDrainFailure
	return errors.As(err, &drain)
}
func drainWorkspaceInput(ctx context.Context, conn terminal.Connection) error {
	if native, ok := conn.(terminal.InputDrainConnection); ok {
		if err := native.DrainInputs(ctx); err != nil {
			return &workspaceNativeDrainFailure{cause: err}
		}
	}
	return nil
}
