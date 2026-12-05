package terminal

import (
	"context"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func inputPolicyClient() *PSMuxV2View {
	c := &PSMuxV2View{scope: wirev2.ViewScope{Binding: [16]byte{1}}, budget: new(wirev2.ViewBudget), requestID: 1, acked: true, epoch: 1, seq: 1, outgoing: make(chan *v2Operation, v2OwnerSlots+v2InputOwners), wake: make(chan struct{}, 1)}
	c.inputs.enabled = true
	return c
}
func TestV2InputByteLimitRefusesWithoutSpendingSequenceOrRequest(t *testing.T) {
	c := inputPolicyClient()
	ctx := context.Background()
	text := strings.Repeat("x", 32768)
	var owners []*v2Operation
	for i := 0; i < 5; i++ {
		op, e := c.reserveInputLocked(ctx, text)
		if e != nil {
			t.Fatal(e)
		}
		owners = append(owners, op)
	}
	used, id := c.budget.Used(), c.requestID
	if _, e := c.reserveInputLocked(ctx, text); e == nil {
		t.Fatal("encoded byte capacity exceeded")
	}
	if c.inputs.issued != 0 || c.requestID != id || c.budget.Used() != used {
		t.Fatal("refused reservation spent input identity or retained encoding")
	}
	for _, op := range owners {
		op.dequeued = true
		op.consumed = true
		c.cancelQueuedLocked(op, context.Canceled)
	}
	if c.inputs.count != 0 || c.inputs.bytes != 0 || c.budget.Used() != 0 {
		t.Fatal("unsent input reservation did not retire")
	}
}
func TestV2InputOwnersDoNotBorrowControlProgressOrReleaseSlots(t *testing.T) {
	c := inputPolicyClient()
	ctx := context.Background()
	// Admission/layout probe only: occupied control owners do not simulate live
	// remote commands or prove complete native saturation/fairness.
	for i := 0; i < v2OrdinaryOwners; i++ {
		c.ops[i] = &v2Operation{slot: i}
	}
	var inputs []*v2Operation
	for i := 0; i < v2InputOrdinary; i++ {
		op, e := c.reserveInputLocked(ctx, "public")
		if e != nil {
			t.Fatal(e)
		}
		inputs = append(inputs, op)
	}
	if _, e := c.reserveInputLocked(ctx, "over"); e == nil {
		t.Fatal("ordinary text borrowed gesture release reserve")
	}
	c.acked = false
	for _, kind := range []v2OpKind{v2Ack, v2EventReceived, v2EventConsumed, v2Probe} {
		if _, e := c.reserveOperationLocked(ctx, kind, 0, 1, 1, kind == v2Probe); e != nil {
			t.Fatal("input owners consumed control progress", kind, e)
		}
	}
	if c.ops[v2OwnerSlots+30] != nil || c.ops[v2OwnerSlots+31] != nil {
		t.Fatal("release/cancel slots spent on text")
	}
	count := 0
	for _, op := range c.ops {
		if op != nil {
			count++
		}
	}
	if count != 94 || len(c.outgoing) != 34 {
		t.Fatal("owner/queue envelope changed", count, len(c.outgoing))
	}
	for _, op := range inputs {
		op.dequeued = true
		op.consumed = true
		c.cancelQueuedLocked(op, context.Canceled)
	}
	// The four control owners now have their own descriptor/payload leases.
	for _, op := range c.ops[v2OrdinaryOwners:v2OwnerSlots] {
		if op != nil {
			op.consumed, op.dequeued = true, true
			c.cancelQueuedLocked(op, context.Canceled)
		}
	}
	if c.budget.Used() != 0 {
		t.Fatal("input or control leases leaked after model cancellation")
	}
}
