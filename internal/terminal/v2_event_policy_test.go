package terminal

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestV2SaturatedOrdinaryOwnersLeaveFourProgressClasses(t *testing.T) {
	c := &PSMuxV2View{scope: wirev2.ViewScope{Binding: [16]byte{1}}, budget: new(wirev2.ViewBudget), epoch: 1, seq: 1, requestID: 60, outgoing: make(chan *v2Operation, 64), lastControl: time.Now().Add(-11 * time.Second)}
	// Completed ordinary results still owned by their callers cannot be dropped.
	// This exercises control-owner admission, not complete native saturation;
	// Input owners are an independent cohort and must remain unused here.
	for i := 0; i < 60; i++ {
		c.ops[i] = &v2Operation{slot: i, id: uint64(i + 1), kind: v2Checkpoint, started: true, written: true, writeEnded: true, dequeued: true, finished: true}
	}
	if _, e := c.reserve(context.Background(), v2Probe, 1, 0, 0); e == nil || c.requestID != 60 {
		t.Fatal("ordinary request borrowed reserved progress capacity")
	}
	cases := []struct {
		kind      v2OpKind
		automatic bool
		slot      int
	}{{v2Ack, false, 60}, {v2EventReceived, false, 61}, {v2EventConsumed, false, 62}, {v2Probe, true, 63}}
	for _, tc := range cases {
		op, e := c.reserveOperation(context.Background(), tc.kind, 0, 1, 1, tc.automatic)
		if e != nil || op == nil || op.slot != tc.slot {
			t.Fatal("saturated ordinary owners blocked progress class", tc.slot, e)
		}
	}
	if len(c.outgoing) != 4 {
		t.Fatal("progress admission added duplicate or missing queue work")
	}
	for id := uint64(61); id <= 64; id++ {
		op := <-c.outgoing
		if op.id != id {
			t.Fatal("reserved work reordered request IDs")
		}
	}
	for i, op := range c.ops[:v2OwnerSlots] {
		if op == nil || op.slot != i {
			t.Fatal("owner disappeared before consumption and completed Write")
		}
	}
	for _, op := range c.ops[v2OwnerSlots:] {
		if op != nil {
			t.Fatal("control progress borrowed input owner capacity")
		}
	}
}

func TestV2EventReceiptCoalescesOnlyUnstartedCumulativeWork(t *testing.T) {
	c := &PSMuxV2View{scope: wirev2.ViewScope{Binding: [16]byte{1}}, budget: new(wirev2.ViewBudget), outgoing: make(chan *v2Operation, 64)}
	c.events.received = 1
	c.events.receiveDemand = 1
	if e := c.scheduleEventReceiptsLocked(); e != nil {
		t.Fatal(e)
	}
	op := c.ops[v2EventReceivedSlot]
	id := op.id
	paid := c.budget.Used()
	c.events.received = 64
	c.events.receiveDemand = 64
	if e := c.scheduleEventReceiptsLocked(); e != nil {
		t.Fatal(e)
	}
	if c.ops[v2EventReceivedSlot] != op || op.id != id || op.seq != 64 || op.evidence != 64 || len(c.outgoing) != 1 || !bytes.Contains(op.payload, []byte(`"delivery_seq":64`)) {
		t.Fatal("cumulative receipt was queued separately or lost prefix")
	}
	if c.budget.Used() != paid {
		t.Fatal("coalescing grew reserved control capacity")
	}
	op.started = true
	before := append([]byte(nil), op.payload...)
	c.events.received = 65
	c.events.receiveDemand = 65
	if e := c.scheduleEventReceiptsLocked(); e != nil {
		t.Fatal(e)
	}
	if op.seq != 64 || op.evidence != 64 || !bytes.Equal(op.payload, before) || len(c.outgoing) != 1 {
		t.Fatal("started receipt was mutated or duplicated")
	}
}

func TestV2RejectedEventCommitsFailureBeforeOuterCleanup(t *testing.T) {
	local, peer := net.Pipe()
	defer local.Close()
	defer peer.Close()
	scope := wirev2.ViewScope{Binding: [16]byte{1}, BackendEpoch: [16]byte{2}, PaneEpoch: [16]byte{3}, Session: "owned"}
	c := &PSMuxV2View{conn: local, scope: scope, budget: new(wirev2.ViewBudget), done: make(chan struct{}), wake: make(chan struct{}, 1), healthWake: make(chan struct{}, 1), events: v2Events{enabled: true, wake: make(chan struct{}, 1)}}
	data := []byte(fmt.Sprintf(`{"schema":1,"type":"clipboard","binding":"%x","backend_epoch":"%x","pane_epoch":"%x","event_id":1,"delivery_seq":2,"source":"program_osc52","audience":"pane_subscribers","request_id":0,"selector":"c","text_b64":"QQ=="}`, scope.Binding, scope.BackendEpoch, scope.PaneEpoch))
	e := c.acceptEvent(data)
	if e == nil || !c.closed || c.firstErr == nil || !strings.Contains(c.firstErr.Error(), "event: sequence") {
		t.Fatal("observed state rejection returned before terminal state commit", e)
	}
	c.fail(wirev2.NewFailure("worker", "later-cleanup", 0, 0, nil))
	if !strings.Contains(c.firstErr.Error(), "event: sequence") {
		t.Fatal("outer worker cleanup replaced the observed event refusal")
	}
	if c.budget.Used() != 0 {
		t.Fatal("refused event retained owner budget")
	}
}
