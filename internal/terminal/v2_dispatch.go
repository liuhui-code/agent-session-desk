package terminal

import (
	"context"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

const (
	v2OrdinaryOwners    = 60
	v2ViewProgressSlot  = 60
	v2EventReceivedSlot = 61
	v2EventConsumedSlot = 62
	v2HealthSlot        = 63
	v2OwnerSlots        = 64
)

type v2OpKind uint8

const (
	v2Ack v2OpKind = iota
	v2Checkpoint
	v2Probe
	v2Subscribe
	v2EventReceived
	v2EventConsumed
	v2Input
	v2Update
	v2Recovery
	v2AckRepeat
)

type v2Operation struct {
	recoveryParent, recoveryChild uint64
	recoveryView                  bool
	viewUntil, viewStartUntil     time.Time
	deltaUpdate                   bool
	memory                        *wirev2.ViewLease
	mouseMemory                   *wirev2.ViewLease
	mouseAction                   wirev2.MouseAction
	copyAction                    wirev2.CopyAction
	gesture                       uint64

	input                                          *wirev2.OutgoingInput
	inputSeq                                       uint64
	copyInteraction                                bool
	inputReceived, inputFinal, inputCredited       bool
	inputResult                                    InputResult
	viewportResult                                 ViewportResult
	wheelResult                                    WheelResult
	copyResult                                     CopyStateResult
	mutation                                       v2Mutation
	resync                                         bool
	inputUntil                                     time.Time
	kind                                           v2OpKind
	id, nonce, epoch, seq                          uint64
	slot                                           int
	ctx                                            context.Context
	payload                                        []byte
	done                                           chan struct{}
	deadline                                       time.Time
	phase                                          string
	expected                                       wirev2.CheckpointResult
	value                                          *wirev2.DecodedView
	err                                            error
	started, written, dequeued, finished, consumed bool
	writeEnded                                     bool
	automatic                                      bool
	issuedAt                                       time.Time
	evidence                                       uint64
	signalled                                      bool
	writeUntil                                     time.Time
	internal, eventEnabled                         bool
}

func (c *PSMuxV2View) startDispatcher() {
	c.coreWorkers = 3
	c.outgoing = make(chan *v2Operation, len(c.ops))
	c.done = make(chan struct{})
	c.wake = make(chan struct{}, 1)
	c.readDone = make(chan struct{})
	c.writeDone = make(chan struct{})
	c.watchDone = make(chan struct{})
	if c.lastControl.IsZero() {
		c.lastControl = time.Now()
	}
	c.healthState = "ready"
	c.responses = 1
	c.healthWake = make(chan struct{}, 1)
	c.events.wake = make(chan struct{}, 1)
	c.viewWake = make(chan struct{}, 1)
	go c.receiveLoop()
	go c.sendLoop()
	go c.watchLoop()
}
func (c *PSMuxV2View) notify() {
	select {
	case c.wake <- struct{}{}:
	default:
	}
}
func (c *PSMuxV2View) finishLocked(op *v2Operation, v *wirev2.DecodedView, e error) {
	if op.finished {
		if v != nil {
			v.Release()
		}
		return
	}
	op.value, op.err, op.finished = v, e, true
	if c.probe == op {
		c.probe = nil
	}
	if c.pendingAck == op {
		c.pendingAck = nil
	}
	c.deliverLocked(op)
	c.releaseLocked(op)
}
func (c *PSMuxV2View) deliverLocked(op *v2Operation) {
	if op.finished && !op.signalled && (!op.started || op.writeEnded) && c.recoveryDependencyDoneLocked(op) {
		if op.recoveryView && op.err == nil {
			c.syncing = false
			c.setHealthLocked("ready")
		}
		if c.mutationPending == op {
			c.mutationPending = nil
			if !op.started {
				c.needsView, c.acked = false, true
			}
		}
		op.signalled = true
		close(op.done)
	}
}
func (c *PSMuxV2View) releaseLocked(op *v2Operation) {
	if op.finished && op.consumed && op.dequeued && (!op.started || op.writeEnded) && c.recoveryDependencyDoneLocked(op) && c.ops[op.slot] == op {
		if op.kind == v2Input {
			c.releaseInputLocked(op)
		}
		op.memory.Release()
		op.memory = nil
		op.payload = nil
		c.ops[op.slot] = nil
		if parent := c.opLocked(op.recoveryParent); op.recoveryParent != 0 && parent != nil {
			parent.recoveryChild = 0
			c.deliverLocked(parent)
			c.releaseLocked(parent)
		}
		c.releaseCoreMemoryLocked()
	}
}

// Caller holds c.mu: observed terminal state must precede outer cleanup.
func (c *PSMuxV2View) failStateLocked(e error) error {
	if !c.closed {
		c.closed = true
		c.firstErr = e
		c.setHealthLocked("failed")
		if c.binding != nil {
			c.binding.Close()
		}
		if c.budget != nil {
			c.budget.Close()
		}
		c.closeEventsLocked()
		c.closeMouseLocked()
		c.cancelCopyPointerLocked()
		if c.done != nil {
			close(c.done)
		} else if c.owned != nil {
			c.owned.Close()
		} else {
			c.decoder.Close()
		}
		for _, op := range c.ops {
			if op != nil {
				if op.value != nil {
					op.value.Release()
					op.value = nil
				}
				if op.finished {
					op.err = e
				} else {
					c.finishLocked(op, nil, e)
				}
			}
		}
	}
	c.releaseCoreMemoryLocked()
	return c.firstErr
}
func (c *PSMuxV2View) rejectPeer(e error) error {
	c.mu.Lock()
	cause := c.failStateLocked(e)
	c.mu.Unlock()
	return cause
}
func (c *PSMuxV2View) fail(e error) error {
	cause := c.rejectPeer(e)
	if c.conn != nil {
		_ = c.conn.Close()
	}
	c.notify()
	return cause
}
func (c *PSMuxV2View) reserve(ctx context.Context, kind v2OpKind, nonce, epoch, seq uint64) (*v2Operation, error) {
	return c.reserveOperation(ctx, kind, nonce, epoch, seq, false)
}
func (c *PSMuxV2View) reserveOperation(ctx context.Context, kind v2OpKind, nonce, epoch, seq uint64, automatic bool) (*v2Operation, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.reserveOperationLocked(ctx, kind, nonce, epoch, seq, automatic)
}
func (c *PSMuxV2View) reserveOperationLocked(ctx context.Context, kind v2OpKind, nonce, epoch, seq uint64, automatic bool) (*v2Operation, error) {
	update := kind == v2Update && c.lineDelta && !c.needsView
	if kind == v2Update {
		kind = v2Checkpoint
	}
	if c.closed {
		return nil, c.firstErr
	}
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	if kind == v2Ack {
		if c.needsView || c.mutationPending != nil {
			return nil, wirev2.NewFailure("mutation", "baseline", 0, 0, nil)
		}
		if epoch != c.epoch || seq != c.seq {
			return nil, wirev2.NewFailure("session", "stale-ack", 0, 0, nil)
		}
		if c.acked {
			return nil, nil
		}
		if c.pendingAck != nil {
			return nil, wirev2.NewFailure("session", "ack-pending", 0, 0, nil)
		}
	}
	if kind == v2Checkpoint && ((!c.acked && !(c.needsView && !c.mutationCapture)) || c.pendingView != nil || c.mutationPending != nil) {
		return nil, wirev2.NewFailure("session", "view-credit", 0, 0, nil)
	}
	if kind == v2Probe && c.probe != nil {
		return nil, wirev2.NewFailure("health", "probe-pending", 0, 0, nil)
	}
	if automatic && c.probeMisses == 0 && time.Now().Before(c.lastControl.Add(10*time.Second)) {
		return nil, nil
	}
	if kind == v2Probe && nonce == 0 && !automatic {
		return nil, wirev2.NewFailure("control", "invalid-request", 0, 0, nil)
	}
	if kind == v2Subscribe {
		if c.events.ready {
			return nil, nil
		}
		if !c.acked || c.pendingView != nil {
			return nil, wirev2.NewFailure("event", "view-credit", 0, 0, nil)
		}
		if c.events.subscribing != nil {
			return nil, wirev2.NewFailure("event", "subscription-pending", 0, 0, nil)
		}
		if c.owned != nil {
			if e := c.owned.ReserveEventWindow(); e != nil {
				return nil, e
			}
		}
	}
	slot := -1
	reserved := -1
	switch kind {
	case v2Ack, v2Recovery, v2AckRepeat:
		reserved = v2ViewProgressSlot
	case v2EventReceived:
		reserved = v2EventReceivedSlot
	case v2EventConsumed:
		reserved = v2EventConsumedSlot
	}
	if automatic {
		reserved = v2HealthSlot
	}
	if reserved >= 0 {
		if c.ops[reserved] == nil {
			slot = reserved
		}
	} else {
		for i := 0; i < v2OrdinaryOwners; i++ {
			if c.ops[i] == nil {
				slot = i
				break
			}
		}
	}

	if slot < 0 {
		return nil, wirev2.NewFailure("control", "capacity", 0, 0, nil)
	}
	if c.requestID == ^uint64(0) {
		return nil, wirev2.NewFailure("session", "sequence-exhausted", 0, 0, nil)
	}
	id := c.requestID + 1
	if automatic {
		nonce = id
	}
	pool := c.budget
	// Public cores always prepay this class in their constructor. Bare local
	// admission models retain their ordinary pool and promise no I/O progress.
	if reserved >= 0 && c.progressBudget != nil {
		pool = c.progressBudget
	}
	memory, e := v2OperationMemory(pool, true)
	if e != nil {
		return nil, e
	}
	transferred := false
	defer func() {
		if !transferred {
			memory.Release()
		}
	}()
	var payload []byte
	switch kind {
	case v2Recovery:
		payload, e = wirev2.EncodeViewResyncRequest(id, c.scope.Binding, epoch, seq)
	case v2Ack, v2AckRepeat:
		payload, e = wirev2.EncodeViewAcknowledgement(id, c.scope.Binding, epoch, seq)
	case v2Checkpoint:
		if update {
			payload, e = wirev2.EncodeViewUpdateRequest(id, c.scope.Binding, c.epoch, c.seq)
		} else {
			payload, e = wirev2.EncodeCheckpointRequest(id, c.scope.Binding)
		}
	case v2Probe:
		payload, e = wirev2.EncodePing(id, c.scope.Binding, nonce)
	case v2Subscribe:
		payload, e = wirev2.EncodeEventSubscription(id, c.scope.Binding)
	case v2EventReceived, v2EventConsumed:
		payload, e = wirev2.EncodeEventReceipt(id, c.scope.Binding, seq, kind == v2EventConsumed)
	}
	if e != nil {
		return nil, e
	}
	if cap(payload) > v2ControlCapacity {
		return nil, wirev2.NewFailure("control", "capacity", 0, 0, nil)
	}
	op := &v2Operation{memory: memory, kind: kind, id: id, nonce: nonce, epoch: epoch, seq: seq, slot: slot, ctx: ctx, payload: payload, done: make(chan struct{}), deadline: time.Now().Add(3 * time.Second), phase: "queue"}
	op.automatic = automatic
	op.deltaUpdate = update
	op.internal = kind == v2EventReceived || kind == v2EventConsumed || kind == v2AckRepeat
	op.consumed = automatic || op.internal || kind == v2Recovery
	op.issuedAt = time.Now()
	op.evidence = c.responses
	c.ops[slot] = op
	if kind == v2Subscribe {
		c.events.subscribing = op
	}
	if kind == v2Probe {
		c.probe = op
	}
	c.requestID = id
	if kind == v2Checkpoint {
		// Same lock as notification admission: an older hint cannot survive
		// admission of the capture that already includes its source state.
		select {
		case <-c.viewWake:
		default:
		}
		op.resync = c.needsView
		c.mutationCapture = op.resync
		c.acked = false
		c.pendingView = op
	}
	if kind == v2Ack {
		c.pendingAck = op
	}
	// The 64 fixed owners include queued, executing and completed/unconsumed work.
	// Queue insertion shares the state lock, hence request/wire order is stable.
	transferred = true
	c.outgoing <- op
	c.notify()
	return op, nil
}
func (c *PSMuxV2View) cancelQueuedLocked(op *v2Operation, e error) {
	if c.pendingView == op {
		c.pendingView = nil
		c.mutationCapture = false
		c.acked = !op.resync
	}
	c.finishLocked(op, nil, e)
}
func (c *PSMuxV2View) wait(ctx context.Context, op *v2Operation) (*wirev2.DecodedView, error) {
	if op == nil {
		return nil, nil
	}
	select {
	case <-op.done:
	case <-ctx.Done():
	case <-c.done:
	}
	// Cancellation can race an already signalled reply. Recheck it before
	// handing an owner to the caller, never only in one select branch.
	if ctx.Err() != nil {
		c.mu.Lock()
		started := op.started
		if !started && !op.finished {
			c.cancelQueuedLocked(op, ctx.Err())
		}
		if started {
			c.failStateLocked(wirev2.NewFailure("operation", "cancelled", 0, 0, ctx.Err()))
		}
		c.mu.Unlock()
		if started {
			c.fail(wirev2.NewFailure("operation", "cancelled", 0, 0, ctx.Err()))
		}
	}
	c.mu.Lock()
	v, e := op.value, op.err
	op.value = nil
	if ctx.Err() != nil {
		e = ctx.Err()
	}
	if c.closed && e == nil {
		e = c.firstErr
	}
	op.consumed = true
	if c.pendingView == op {
		c.pendingView = nil
	}
	if c.events.subscribing == op {
		c.events.subscribing = nil
	}
	c.releaseLocked(op)
	c.mu.Unlock()
	if e != nil && v != nil {
		v.Release()
		v = nil
	}
	return v, e
}

// Acknowledge means the consumer applied a complete view, not that the host
// displayed it. Duplicate completed ACKs are local and send no second record.
func (c *PSMuxV2View) Acknowledge(ctx context.Context, epoch, seq uint64) error {
	op, e := c.reserve(ctx, v2Ack, 0, epoch, seq)
	if e != nil {
		return e
	}
	_, e = c.wait(ctx, op)
	return e
}
func (c *PSMuxV2View) Checkpoint(ctx context.Context) (*wirev2.DecodedView, error) {
	op, e := c.reserve(ctx, v2Checkpoint, 0, 0, 0)
	if e != nil {
		return nil, e
	}
	return c.wait(ctx, op)
}
func (c *PSMuxV2View) Close() error {
	c.fail(wirev2.NewFailure("session", "closed", 0, 0, nil))
	if c.readDone != nil {
		<-c.readDone
		<-c.writeDone
		<-c.watchDone
	}
	return nil
}
