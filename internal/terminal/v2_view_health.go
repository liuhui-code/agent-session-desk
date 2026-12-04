package terminal

import "context"

// Probe checks only this authenticated control path. It grants no input/Agent
// readiness, renews no metadata and returns no view credit.
func (c *PSMuxV2View) Probe(ctx context.Context, nonce uint64) error {
	op, e := c.reserve(ctx, v2Probe, nonce, 0, 0)
	if e != nil {
		return e
	}
	_, e = c.wait(ctx, op)
	return e
}
