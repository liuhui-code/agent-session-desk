package backend

import (
	"context"
	"fmt"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

// Bind only this already-validated product server, before the view is opened.
// The native no-clear command preserves selection and emits the original scoped
// reliable yank event. No clipboard content, shell command, or PTY input is used.
func (b *Backend) prepareSelectionCopy(ctx context.Context, s session.Session) error {
	for _, table := range []string{"copy-mode", "copy-mode-vi"} {
		if _, err := b.run(ctx, maxControlBytes, "-t", s.BackendID, "bind-key", "-T", table, "C-c", "send-keys", "-X", "copy-selection-no-clear"); err != nil {
			return fmt.Errorf("prepare native selection copy: %w", err)
		}
	}
	return nil
}
