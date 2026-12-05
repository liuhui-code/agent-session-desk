package wirev2

import "testing"

func TestCopyPointerRequiresOriginalGestureIdentityBeforeEncoding(t *testing.T) {
	for _, command := range []CopyCommand{
		{Action: CopyPointerDown, X: 0, Y: 0},
		{Action: CopyDragBegin, DX: 0, DY: 0, X: 1, Y: 1},
		{Action: CopyPointerDrag, X: 1, Y: 1},
		{Action: CopyPointerUp, X: 1, Y: 1},
	} {
		budget := new(ViewBudget)
		body, e := NewCopyInput(7, [16]byte{1}, command, 1, 2, budget)
		if body != nil {
			body.Release()
		}
		if e == nil {
			t.Errorf("pointer action %d accepted without an original gesture", command.Action)
		}
		if budget.Used() != 0 {
			t.Fatal("refused gesture spent quota")
		}
	}
}

func TestCopyGestureCannotBeBorrowedFromFutureOrAttachedToKeyboard(t *testing.T) {
	for _, c := range []CopyCommand{
		{Action: CopyPointerDown, Gesture: 6},
		{Action: CopyDragBegin, Gesture: 6, X: 1, Y: 1},
		{Action: CopyPointerDrag, Gesture: 7},
		{Action: CopyPointerUp, Gesture: 8},
		{Action: CopyKey, Text: "Enter", Gesture: 1},
	} {
		b, e := NewCopyInput(7, [16]byte{1}, c, 1, 2, new(ViewBudget))
		if b != nil {
			b.Release()
		}
		if e == nil {
			t.Fatal("foreign/future gesture accepted", c.Action)
		}
	}
}
