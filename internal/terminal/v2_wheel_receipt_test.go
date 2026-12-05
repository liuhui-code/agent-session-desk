package terminal

import (
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"testing"
)

func TestWheelNativeAndStateReceiptsCannotSubstituteForEachOther(t *testing.T) {
	for _, native := range []bool{false, true} {
		c := inputPolicyClient()
		c.geometry = v2Geometry{cols: 120, rows: 32}
		c.inputs.wheel = true
		op, e := c.reserveInputSpecLocked(context.Background(), v2InputSpec{operation: "wheel", wheel: wirev2.MouseCommand{Action: wirev2.MouseWheelUp, Button: 3, X: 4, Y: 2}})
		if e != nil {
			t.Fatal(e)
		}
		op.started, op.inputSeq = true, 1
		r := wirev2.WheelReply{CopyStateReply: wirev2.CopyStateReply{RequestID: op.id, Sequence: 1, Binding: c.scope.Binding, Cols: 120, Rows: 32}, NativeWritten: native}
		if native {
			r.QueuedItems = 1
		}
		op.inputReceived = !native
		if c.wheelReceiptLocked(r) == nil || op.inputFinal {
			t.Fatal("wheel claimed wrong delivery evidence")
		}
		op.inputReceived = native
		if c.wheelReceiptLocked(r) != nil || !op.inputFinal || op.wheelResult.NativeWritten != native {
			t.Fatal("matching wheel evidence rejected")
		}
		<-c.outgoing
		op.consumed, op.dequeued, op.writeEnded, op.inputCredited = true, true, true, true
		c.finishLocked(op, nil, nil)
		if c.budget.Used() != 0 || c.inputs.count != 0 {
			t.Fatal("local receipt owners not retired", c.budget.Used())
		}
	}
}
