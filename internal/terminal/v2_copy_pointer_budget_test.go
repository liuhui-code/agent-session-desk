package terminal

import (
	"context"
	"errors"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"testing"
	"unsafe"
)

func TestGenericCopyCommandCannotBypassGestureReservation(t *testing.T) {
	c := inputPolicyClient()
	c.geometry = v2Geometry{cols: 40, rows: 8, copy: true}
	c.inputs.copyState, c.inputs.copyInteraction, c.inputs.copyPointer = true, true, true
	c.events.ready, c.events.enabled = true, true
	_, e := c.reserveInputSpecLocked(context.Background(), v2InputSpec{operation: "copy", copyCommand: wirev2.CopyCommand{Action: wirev2.CopyPointerDown, Gesture: 2, X: 1, Y: 1}})
	if e == nil || c.budget.Used() != 0 || c.requestID != 1 || len(c.outgoing) != 0 || c.copyGesture != nil {
		t.Fatal("generic copy bypassed future release admission", e)
	}
}

// This is the actual local admission code with deliberately controlled receipt
// state. It does not execute a socket, native Main, PTY or host output.
func TestCopyReleaseUsesOriginalFrameOriginAndDescriptorAtFullBudget(t *testing.T) {
	for _, action := range []wirev2.CopyAction{wirev2.CopyPointerUp, wirev2.CopyPointerCancel} {
		t.Run(string(rune('A'+action)), func(t *testing.T) { copyReleaseUsesOriginalAtFullBudget(t, action, "") })
	}
}
func TestRefusedSuccessorKeepsOriginalCopyReleaseReservation(t *testing.T) {
	for _, refusal := range []string{"ordinary-capacity", "ordinary-budget", "view-credit", "replacement-press"} {
		t.Run(refusal, func(t *testing.T) { copyReleaseUsesOriginalAtFullBudget(t, wirev2.CopyPointerCancel, refusal) })
	}
}
func copyReleaseUsesOriginalAtFullBudget(t *testing.T, action wirev2.CopyAction, refusal string) {
	c := inputPolicyClient()
	var decoder wirev2.Decoder
	var err error
	c.owned, err = decoder.Owned(c.budget)
	if err != nil {
		t.Fatal(err)
	}
	defer c.owned.Close()
	c.geometry = v2Geometry{cols: 40, rows: 8, copy: true}
	c.inputs.copyState, c.inputs.copyInteraction, c.inputs.copyPointer = true, true, true
	c.events.ready, c.events.enabled = true, true
	for range 29 {
		if _, e := c.reserveInputLocked(context.Background(), "public"); e != nil {
			t.Fatal(e)
		}
	}
	down, e := c.reserveCopyPointerLocked(context.Background(), wirev2.CopyCommand{Action: wirev2.CopyPointerDown, X: 1, Y: 1})
	if e != nil {
		t.Fatal(e)
	}
	down.started, down.writeEnded, down.inputFinal, down.inputCredited = true, true, true, true
	down.copyResult.State = CommandApplied
	c.mutationPending = nil
	c.acked = true
	c.needsView = false
	if e = c.rejectOriginLocked(down.id); e != nil {
		t.Fatal(e)
	} // confirmed no-yank press
	for i := 0; i < 63; i++ {
		o := c.originLocked(0)
		if o == nil {
			t.Fatal("future origin spent extra slot")
		}
		*o = v2YankOrigin{request: uint64(100 + i)}
	}
	c.requestID = 163
	if c.originCapacityLocked() {
		t.Fatal("ordinary origin borrowed future slot")
	}
	left := uint64(wirev2.MaxJSONBudget) - c.budget.Used()
	pressure := c.budget.Reserve(left - uint64(unsafe.Sizeof(wirev2.ViewLease{})))
	if pressure == nil || c.budget.Used() != wirev2.MaxJSONBudget {
		t.Fatal("controlled quota not full")
	}
	if refusal != "" {
		original, used, id := c.copyGesture, c.budget.Used(), c.requestID
		count := c.inputs.count
		var e error
		switch refusal {
		case "replacement-press":
			_, e = c.reserveCopyPointerLocked(context.Background(), wirev2.CopyCommand{Action: wirev2.CopyPointerDown, X: 2, Y: 1})
		default:
			if refusal == "ordinary-budget" {
				c.inputs.count--
			} // controlled local model: expose the quota branch
			if refusal == "view-credit" {
				c.acked = false
			}
			_, e = c.reserveInputKindLocked(context.Background(), "text", "public")
			c.inputs.count = count
			c.acked = true
		}
		var failure *wirev2.Error
		want := "capacity"
		if refusal == "view-credit" {
			want = "view-credit"
		}
		if refusal == "ordinary-budget" || refusal == "replacement-press" {
			want = "budget-limit"
		}
		if !errors.As(e, &failure) || failure.Reason != want {
			t.Fatal("wrong admission branch", e, want)
		}
		if e == nil || c.copyGesture != original || c.budget.Used() != used || c.requestID != id {
			t.Fatal("unaccepted successor destroyed original release owners", e, c.budget.Used(), used)
		}
	}
	up, e := c.reserveCopyPointerLocked(context.Background(), wirev2.CopyCommand{Action: action})
	if e != nil {
		t.Fatal("real release borrowed fresh quota", e)
	}
	if c.inputs.count != 31 || c.budget.Used() != wirev2.MaxJSONBudget || up.slot != v2OwnerSlots+v2InputOrdinary || up.gesture != down.id || c.originLocked(up.id) == nil {
		t.Fatal("release did not transfer original protected owners")
	}
	pressure.Release()
	for len(c.outgoing) > 0 {
		op := <-c.outgoing
		op.finished, op.consumed, op.dequeued, op.writeEnded = true, true, true, true
		c.releaseLocked(op)
	}
	c.cancelCopyPointerLocked()
	c.owned.Close()
	if c.budget.Used() != 0 || c.inputs.count != 0 {
		t.Fatal("released model owners retained quota", c.budget.Used())
	}
}
