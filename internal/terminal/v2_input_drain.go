package terminal

import (
	"context"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

var _ InputDrainConnection = (*PSMuxV2View)(nil)

// DrainInputs observes the inputs already admitted at this call's state-lock
// boundary. It sends nothing and does not freeze admission. A caller switching
// views must first stop new input in its own Session/Run/generation guard.
//
// Success means each captured input is definitively not-started, or has its
// verified final result, cumulative credit and original local Write completion.
// It does not mean all inputs were written, accepted by an Agent, or displayed.
// The original Submit result remains authoritative, including safe rejection.
// Cancellation affects only this observer: it neither cancels nor retries input.
// At most one drain observer is retained per connection.
func (c *PSMuxV2View) DrainInputs(ctx context.Context) error {
	var pending [v2InputOwners]*v2Operation
	c.mu.Lock()
	if e := ctx.Err(); e != nil {
		c.mu.Unlock()
		return e
	}
	if c.closed {
		e := c.firstErr
		c.mu.Unlock()
		return e
	}
	if !c.inputs.enabled {
		c.mu.Unlock()
		return wirev2.NewFailure("input-drain", "unavailable", 0, 0, nil)
	}
	if c.inputs.draining {
		c.mu.Unlock()
		return wirev2.NewFailure("input-drain", "pending", 0, 0, nil)
	}
	n := 0
	for _, op := range c.ops[v2OwnerSlots:] {
		if op != nil {
			pending[n] = op
			n++
		}
	}
	if n == 0 {
		c.mu.Unlock()
		return nil
	}
	c.inputs.draining = true
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		c.inputs.draining = false
		c.mu.Unlock()
	}()
	for _, op := range pending[:n] {
		select {
		case <-op.done:
		case <-ctx.Done():
		case <-c.done:
		}
		if e := ctx.Err(); e != nil {
			return e
		}
		c.mu.Lock()
		e := c.firstErr
		if !c.closed && (!op.finished || op.started && (!op.writeEnded || !op.inputFinal || !op.inputCredited)) {
			e = wirev2.NewFailure("input-drain", "unconfirmed", 0, 0, nil)
		}
		c.mu.Unlock()
		if e != nil {
			return e
		}
	}
	return nil
}
