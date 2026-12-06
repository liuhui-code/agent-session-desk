package terminal

import (
	"context"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestResyncUsesOriginalProgressSlotAtFullOrdinaryAdmission(t *testing.T) {
	v, budget := projectionFixture(t, func(data []byte) []byte {
		s := string(data)
		for a, z := range map[string]string{`"type":"checkpoint"`: `"type":"delta"`, `"base_seq":0`: `"base_seq":2`, `"seq":1`: `"seq":3`, `"rows_v2":[{"runs":`: `"changes":[{"row":0,"runs":`} {
			s = strings.Replace(s, a, z, 1)
		}
		return []byte(s)
	})
	defer v.Release()
	c := inputPolicyClient()
	c.budget = budget
	c.scope = v.Header().Scope
	c.lineDelta, c.viewResync = true, true
	c.acked = false
	c.geometry = v2GeometryOf(v.Header())
	c.requestID = 100
	for i := 0; i < v2OrdinaryOwners+v2InputOwners; i++ {
		slot := i
		if i >= v2OrdinaryOwners {
			slot = i + 4
		}
		c.ops[slot] = &v2Operation{id: uint64(i + 1), slot: slot, finished: true}
	}
	parent := c.ops[0]
	parent.finished = false
	parent.kind = v2Checkpoint
	parent.deltaUpdate = true
	parent.ctx = context.Background()
	parent.viewUntil = time.Now().Add(30 * time.Second)
	parent.expected = wirev2.CheckpointResult{RequestID: parent.id, Binding: c.scope.Binding, Epoch: 1, Seq: 3}
	c.pendingView = parent
	var e error
	c.progressBudget, e = wirev2.ReserveProgressWindow(budget)
	if e != nil {
		t.Fatal(e)
	}
	pressure := budget.Reserve(uint64(wirev2.MaxJSONBudget) - budget.Used() - uint64(unsafe.Sizeof(wirev2.ViewLease{})))
	if pressure == nil {
		t.Fatal("pressure not admitted")
	}
	defer pressure.Release()
	handled, e := c.retireOrRecover(parent, v)
	if e != nil || !handled {
		t.Fatal(e)
	}
	child := c.opLocked(parent.recoveryChild)
	if child == nil || child.slot != v2ViewProgressSlot || child.kind != v2Recovery || c.requestID != 101 || budget.Used() != wirev2.MaxJSONBudget {
		t.Fatal("recovery borrowed ordinary slot/quota")
	}
	if _, e = c.reserve(context.Background(), v2Probe, 1, 0, 0); e == nil {
		t.Fatal("saturated ordinary work admitted")
	}
	child.memory.Release()
	c.progressBudget.Close()
}
