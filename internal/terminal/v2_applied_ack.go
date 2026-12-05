package terminal

import "context"

// Queue an application ACK on the existing reserved owner and original writer.
// The UI never waits for I/O; input/capture observes its actual Write fence.
// Internal means transport custody, not successful native input or host paint.
func (c *PSMuxV2View) queueAppliedAck(epoch, seq uint64) (*v2Operation, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	op, e := c.reserveOperationLocked(context.Background(), v2Ack, 0, epoch, seq, false)
	if e != nil || op == nil {
		return op, e
	}
	op.internal = true
	op.consumed = true
	return op, nil
}
