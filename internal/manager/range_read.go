package manager

import (
	"context"
	"fmt"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

// ReadRange saves one explicit, bounded capture using the existing record
// format. Its stored line references remain relative to the saved text.
func (m *Manager) ReadRange(ctx context.Context, target session.Session, start, end int) (session.OutputRecord, error) {
	if err := session.ValidateScreenRange(start, end); err != nil {
		return session.OutputRecord{}, err
	}
	c, ok := m.Terminal.(interface {
		CaptureRange(context.Context, session.Session, int, int) (session.Preview, error)
	})
	if !ok {
		return session.OutputRecord{}, fmt.Errorf("terminal does not support bounded range capture")
	}
	p, err := c.CaptureRange(ctx, target, start, end)
	if err != nil {
		return session.OutputRecord{}, err
	}
	return m.metadata.RecordOutput(ctx, target, p)
}
