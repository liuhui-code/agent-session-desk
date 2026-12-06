package terminal

import (
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

// Test-only custody: inspect completion without returning the caller's owner.
func holdV2Test(ctx context.Context, c *PSMuxV2View, op *v2Operation, e error) (func() error, error) {
	if e != nil {
		return nil, e
	}
	select {
	case <-op.done:
	case <-ctx.Done():
		_, e = c.wait(ctx, op)
		return nil, e
	}
	c.mu.Lock()
	e = op.err
	c.mu.Unlock()
	if e != nil {
		_, _ = c.wait(ctx, op)
		return nil, e
	}
	return func() error { _, e := c.wait(ctx, op); return e }, nil
}
func HoldV2ProbeForTest(ctx context.Context, c *PSMuxV2View, n uint64) (func() error, error) {
	op, e := c.reserve(ctx, v2Probe, n, 0, 0)
	return holdV2Test(ctx, c, op, e)
}
func HoldV2InputForTest(ctx context.Context, c *PSMuxV2View, text string) (func() error, error) {
	c.mu.Lock()
	op, e := c.reserveInputLocked(ctx, text)
	c.mu.Unlock()
	return holdV2Test(ctx, c, op, e)
}
func HoldV2CheckpointForTest(ctx context.Context, c *PSMuxV2View) (*wirev2.DecodedView, func() error, error) {
	op, e := c.reserve(ctx, v2Checkpoint, 0, 0, 0)
	finish, e := holdV2Test(ctx, c, op, e)
	if e != nil {
		return nil, nil, e
	}
	c.mu.Lock()
	v := op.value
	valid := v != nil && v.Retain()
	c.mu.Unlock()
	if !valid {
		_ = finish()
		return nil, nil, wirev2.NewFailure("test-owner", "view-missing", 0, 0, nil)
	}
	// wait hands out the original reference, which this substitute must retire.
	return v, func() error {
		original, e := c.wait(ctx, op)
		if original != nil {
			original.Release()
		}
		return e
	}, nil
}
func V2OwnerStatsForTest(c *PSMuxV2View) (control, input, total int, bytes uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i, op := range c.ops {
		if op != nil {
			total++
			if i < v2OwnerSlots {
				control++
			} else {
				input++
			}
		}
	}
	return control, input, total, c.budget.Used()
}

// A deliberately lost receiver baseline, without changing identity or the old
// public owner's reference. Only test binaries expose this fault injector.
func DropV2BaselineForTest(c *PSMuxV2View) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.baseline.Release()
	c.baseline = nil
}
