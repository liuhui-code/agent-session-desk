package terminal

import (
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

// WaitStopped observes the original I/O/supervisor retirement after failure or revocation. It
// does not close, cancel, retry, consume pending results or grant new authority.
// Borrowed screens/events and API caller owners may still remain after this.
// Connection.Close stays nonblocking; Core.Close already waits without a caller
// budget. Resource observers can use this bounded observation after revocation.
func (c *PSMuxV2View) WaitStopped(ctx context.Context) error {
	if e := ctx.Err(); e != nil {
		return e
	}
	c.mu.Lock()
	closed := c.closed
	readers, writers, watchers := c.readDone, c.writeDone, c.watchDone
	c.mu.Unlock()
	if !closed {
		return wirev2.NewFailure("session", "still-open", 0, 0, nil)
	}
	for _, done := range []<-chan struct{}{readers, writers, watchers} {
		if done == nil {
			continue
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-done:
		}
	}
	return nil
}
