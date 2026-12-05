package terminal

import (
	"unsafe"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

// These are conservative per-owner capacity quotes, not Go heap/RSS readings.
// The signal allowance exceeds the pinned Go runtime's unbuffered hchan; the
// control allowance covers both old/new buffers during cumulative replacement.
const v2SignalCapacity = 256
const v2ControlCapacity = 512

func (c *PSMuxV2View) operationMemory(control bool) (*wirev2.ViewLease, error) {
	return v2OperationMemory(c.budget, control)
}
func v2OperationMemory(budget *wirev2.ViewBudget, control bool) (*wirev2.ViewLease, error) {
	cost := uint64(unsafe.Sizeof(v2Operation{})) + v2SignalCapacity
	if control {
		cost += 2 * v2ControlCapacity
	}
	if budget != nil {
		if lease := budget.Reserve(cost); lease != nil {
			return lease, nil
		}
	}
	return nil, wirev2.NewFailure("control", "budget-limit", uint32(cost), 0, nil)
}
