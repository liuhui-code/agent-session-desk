package terminal

import (
	"context"
	"testing"
	"unsafe"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func retireBudgetOp(c *PSMuxV2View, op *v2Operation) {
	op.consumed = true
	op.dequeued = true
	c.cancelQueuedLocked(op, context.Canceled)
	c.releaseLocked(op)
}

func TestV2ProgressWindowCoversAllFourFixedOwnerQuotes(t *testing.T) {
	per := uint64(unsafe.Sizeof(v2Operation{})) + v2SignalCapacity + 2*v2ControlCapacity + uint64(unsafe.Sizeof(wirev2.ViewLease{}))
	if 4*per > wirev2.ProgressWindowBytes {
		t.Fatal("fixed control progress class underfunded", per)
	}
}

func TestV2ControlOperationPrepaysDescriptorPayloadAndSignal(t *testing.T) {
	c := inputPolicyClient()
	op, e := c.reserveOperationLocked(context.Background(), v2Probe, 1, 0, 0, false)
	if e != nil {
		t.Fatal(e)
	}
	minimum := uint64(unsafe.Sizeof(*op)) + uint64(cap(op.payload)) + 256
	if c.budget.Used() < minimum {
		t.Fatalf("unfunded control owner: used=%d minimum=%d", c.budget.Used(), minimum)
	}
	paid := c.budget.Used()
	op.dequeued, op.started, op.writeEnded = true, true, false
	c.finishLocked(op, nil, nil)
	op.consumed = true
	c.releaseLocked(op)
	if c.budget.Used() != paid {
		t.Fatal("early result retired original writer quota")
	}
	op.writeEnded = true
	c.releaseLocked(op)
	if c.budget.Used() != 0 {
		t.Fatal("retired control leaked quota", c.budget.Used())
	}
}

func TestV2InputOperationDescriptorIsSeparateFromBodyQuota(t *testing.T) {
	c := inputPolicyClient()
	control := new(wirev2.ViewBudget)
	body, e := wirev2.NewTextInput(2, c.scope.Binding, "synthetic", control)
	if e != nil {
		t.Fatal(e)
	}
	bodyCost := control.Used()
	body.Release()
	op, e := c.reserveInputLocked(context.Background(), "synthetic")
	if e != nil {
		t.Fatal(e)
	}
	minimum := bodyCost + uint64(unsafe.Sizeof(*op)) + 256
	if c.budget.Used() < minimum {
		t.Fatalf("input descriptor/signal unpriced: used=%d minimum=%d", c.budget.Used(), minimum)
	}
	retireBudgetOp(c, op)
	if c.budget.Used() != 0 {
		t.Fatal("retired input leaked quota")
	}
}

func TestV2ControlBudgetDenialDoesNotSpendIdentityOrProgressSlot(t *testing.T) {
	c := inputPolicyClient()
	held := c.budget.Reserve(wirev2.MaxJSONBudget - uint64(unsafe.Sizeof(wirev2.ViewLease{})))
	if held == nil {
		t.Fatal("unable to occupy isolated budget")
	}
	prior := c.requestID
	op, e := c.reserveOperationLocked(context.Background(), v2Probe, 1, 0, 0, false)
	if e == nil || op != nil {
		t.Fatal("full budget admitted control descriptor")
	}
	if c.requestID != prior || len(c.outgoing) != 0 || c.probe != nil {
		t.Fatal("refused control spent state")
	}
	held.Release()
	op, e = c.reserveOperationLocked(context.Background(), v2Probe, 1, 0, 0, false)
	if e != nil {
		t.Fatal(e)
	}
	retireBudgetOp(c, op)
	if c.budget.Used() != 0 {
		t.Fatal("refusal or subsequent operation leaked quota")
	}
}

func TestV2CancelledQueuedOperationKeepsQuotaUntilDequeued(t *testing.T) {
	c := inputPolicyClient()
	op, e := c.reserveOperationLocked(context.Background(), v2Probe, 1, 0, 0, false)
	if e != nil {
		t.Fatal(e)
	}
	paid := c.budget.Used()
	op.consumed = true
	c.cancelQueuedLocked(op, context.Canceled)
	if paid == 0 || c.budget.Used() != paid || c.ops[op.slot] != op {
		t.Fatal("queued cancelled owner disappeared before FIFO dequeue")
	}
	op.dequeued = true
	c.releaseLocked(op)
	if c.budget.Used() != 0 {
		t.Fatal("dequeued cancelled owner leaked quota")
	}
}
