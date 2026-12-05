package terminal

import "github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"

// Claim only the unopened interactive first-frame state, never a fabricated,
// already-used or closed core. The immutable view validity is guarded by caller.
func (c *PSMuxV2View) claimConnection(first *wirev2.DecodedView, cost uint64) (*wirev2.ViewLease, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil, c.connectionFailureLocked()
	}
	h := first.Header()
	if c.budget == nil || c.done == nil || c.binding == nil || c.connectionAttached || !c.inputs.enabled || c.acked || c.pendingAck != nil || c.pendingView != nil || c.inputs.issued != 0 || c.inputs.count != 0 || c.epoch == 0 || c.seq == 0 || h.Scope != c.scope || h.Epoch != c.epoch || h.Seq != c.seq || first.ProjectionBudget() != c.budget {
		return nil, targetError("identity")
	}
	lease := c.budget.Reserve(cost)
	if lease == nil {
		return nil, targetError("capacity")
	}
	c.connectionAttached = true
	return lease, nil
}

func (c *PSMuxV2View) connectionFailureLocked() error {
	if c.firstErr != nil {
		return c.firstErr
	}
	return targetError("closed")
}
func (c *PSMuxV2View) connectionFailure() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.connectionFailureLocked()
}
