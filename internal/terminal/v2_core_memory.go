package terminal

import (
	"bufio"
	"net"
	"unsafe"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

const v2BufferedReaderBytes = 4096

// Descriptor-only slice; outbox/payload/operation/channel capacity needs
// additional independent proof, not a claim of the entire resource contract.
func newPSMuxV2Core(conn net.Conn, opts PSMuxOptions) (*PSMuxV2View, error) {
	budget := new(wirev2.ViewBudget)
	cost := uint64(unsafe.Sizeof(PSMuxV2View{})+unsafe.Sizeof(bufio.Reader{})+unsafe.Sizeof(wirev2.Binding{})+unsafe.Sizeof(wirev2.ViewBudget{})) + v2BufferedReaderBytes + uint64(len(opts.Key)+len(opts.Session))
	// Fixed outbox backing array, eight signals and the original supervisor
	// timer are funded before startDispatcher allocates them. Goroutine/OS
	// costs still require the separate physical resource gate.
	cost += uint64((v2OwnerSlots+v2InputOwners)*int(unsafe.Sizeof((*v2Operation)(nil)))) + (10+wirev2.MaxPendingEvents)*v2SignalCapacity
	memory := budget.Reserve(cost)
	if memory == nil {
		return nil, wirev2.NewFailure("session", "budget-limit", uint32(cost), 0, nil)
	}
	progress, e := wirev2.ReserveProgressWindow(budget)
	if e != nil {
		memory.Release()
		return nil, e
	}
	return &PSMuxV2View{conn: conn, reader: bufio.NewReaderSize(conn, v2BufferedReaderBytes), budget: budget, coreMemory: memory, progressBudget: progress, requestID: 1, messageID: 1}, nil
}

func (c *PSMuxV2View) releaseCoreMemoryLocked() {
	if !c.closed || c.coreWorkers != 0 || c.coreMemory == nil {
		return
	}
	for _, op := range c.ops {
		if op != nil {
			return
		}
	}
	if c.baseline != nil {
		c.baseline.Release()
		c.baseline = nil
	}
	c.coreMemory.Release()
	if c.progressBudget != nil {
		c.progressBudget.Close()
	}
	c.coreMemory = nil
}
func (c *PSMuxV2View) workerStopped(done chan struct{}) {
	c.mu.Lock()
	c.coreWorkers--
	c.releaseCoreMemoryLocked()
	c.mu.Unlock()
	close(done)
}
