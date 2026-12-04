package terminal

import (
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"time"
)

// Probe checks this authenticated control path only. It grants no input/Agent
// readiness, renews no metadata and returns no view credit. This serial API is
// not yet the independent production supervisor required by ADR-0097.
func (c *PSMuxV2View) Probe(ctx context.Context, nonce uint64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return wirev2.NewFailure("session", "closed", 0, 0, nil)
	}
	if e := ctx.Err(); e != nil {
		return e
	}
	if c.requestID == ^uint64(0) {
		return c.fail(wirev2.NewFailure("session", "sequence-exhausted", 0, 0, nil))
	}
	id := c.requestID + 1
	data, e := wirev2.EncodePing(id, c.scope.Binding, nonce)
	if e != nil {
		return e
	}
	c.requestID = id
	stop := context.AfterFunc(ctx, func() { _ = c.conn.Close() })
	defer stop()
	if e = c.send(ctx, data); e != nil {
		return c.fail(e)
	}
	m, e := c.control(ctx, 5*time.Second)
	if e != nil {
		return c.fail(e)
	}
	pong, e := wirev2.DecodePong(m.Data)
	if e != nil {
		return c.fail(e)
	}
	if pong.RequestID != id || pong.Binding != c.scope.Binding || pong.Nonce != nonce {
		return c.fail(wirev2.NewFailure("health", "pong-mismatch", 0, 0, nil))
	}
	stop()
	if e = ctx.Err(); e != nil {
		return c.fail(e)
	}
	return nil
}
