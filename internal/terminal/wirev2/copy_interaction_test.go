package wirev2

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestCopyInteractionCommandsKeepTextAndCoordinatesDistinct(t *testing.T) {
	for _, c := range []CopyCommand{
		{Action: CopyText, Text: "/public 界"}, {Action: CopyKey, Text: "BTab"},
		{Action: CopyPointerDown, Gesture: 3, X: 0, Y: 0}, {Action: CopyPointerDrag, Gesture: 1, X: -1, Y: 199}, {Action: CopyPointerUp, Gesture: 1, X: 499, Y: -1},
		{Action: CopyDragBegin, Gesture: 3, DX: 1, DY: 2, X: 4, Y: 3},
		{Action: CopyPointerCancel, Gesture: 1},
	} {
		budget := new(ViewBudget)
		body, e := NewCopyInput(3, [16]byte{1}, c, 1, 2, budget)
		if e != nil {
			t.Fatal(c.Action, e)
		}
		if !strings.Contains(string(body.Bytes()), `"payload_b64":"`+base64.StdEncoding.EncodeToString([]byte(c.Text))+`"`) {
			t.Fatal("copy text changed")
		}
		body.Release()
		if budget.Used() != 0 {
			t.Fatal("copy encoding leaked")
		}
	}
	for _, c := range []CopyCommand{{Action: CopyPointerCancel, Gesture: 1, X: 1}, {Action: CopyPointerCancel, Gesture: 1, Text: "x"}, {Action: CopyKey, Text: "execute"}, {Action: CopyText, Text: ""}, {Action: CopyPointerUp, Gesture: 1, X: 500}, {Action: CopyDragBegin, Gesture: 3, DX: -1}, {Action: CopyMove, X: 1}, {Action: CopyText, Search: "wrong", Text: "x"}} {
		if b, e := NewCopyInput(3, [16]byte{1}, c, 1, 2, new(ViewBudget)); e == nil {
			b.Release()
			t.Fatal("invalid copy input", c.Action)
		}
	}
}

func TestCopyInteractionRequiresReceiptAndCopyState(t *testing.T) {
	full := BaseFeatures | InputReceipt | CopyState | CopyInteraction
	if !full.Valid() || (full &^ InputReceipt).Valid() || (full &^ CopyState).Valid() {
		t.Fatal("copy interaction dependencies were not enforced")
	}
	encoded, e := full.Capability()
	if e != nil {
		t.Fatal(e)
	}
	decoded, ok, e := ParseCapability(encoded)
	if e != nil || !ok || decoded != full {
		t.Fatal("interaction capability changed", e)
	}
}

func TestCopyPointerHasItsOwnNegotiatedResourcePrerequisite(t *testing.T) {
	full := BaseFeatures | InputReceipt | CopyState | CopyInteraction | CopyPointer
	if !full.Valid() || (full &^ CopyInteraction).Valid() {
		t.Fatal("copy pointer could bypass reliable copy prerequisite")
	}
	command := CopyCommand{Action: CopyPointerUp}
	if !command.Pointer() || !command.Interaction() {
		t.Fatal("copy pointer category lost")
	}
}
