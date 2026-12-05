package wirev2

import (
	"encoding/json"
	"testing"
)

func TestMouseInputBindsGestureToPressAndVisibleBaseline(t *testing.T) {
	budget := new(ViewBudget)
	binding := [16]byte{1}
	i, err := NewMouseInput(7, binding, MouseCommand{Action: MousePress, Button: 2, Modifiers: 5, X: 190, Y: 68, Gesture: 7}, 3, 9, budget)
	if err != nil {
		t.Fatal(err)
	}
	defer i.Release()
	if err := i.AssignSequence(11); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Operation string `json:"operation"`
		Payload   string `json:"payload_b64"`
		Epoch     uint64 `json:"view_epoch"`
		Seq       uint64 `json:"view_seq"`
		Mouse     struct {
			Action                           string
			Button, Modifiers, X, Y, Gesture uint64
		}
	}
	if err := json.Unmarshal(i.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Operation != "mouse" || got.Payload != "" || got.Epoch != 3 || got.Seq != 9 || got.Mouse.Action != "press" || got.Mouse.Button != 2 || got.Mouse.Modifiers != 5 || got.Mouse.X != 190 || got.Mouse.Y != 68 || got.Mouse.Gesture != 7 {
		t.Fatalf("wrong mouse identity or coordinates: %+v", got)
	}
}

func TestMouseInputRejectsBrokenGestureOrGeometryBeforeCharging(t *testing.T) {
	good := MouseCommand{Action: MousePress, Button: 0, Gesture: 7}
	cases := []MouseCommand{
		{}, {Action: MousePress, Button: 0, Gesture: 6}, {Action: MouseRelease, Button: 0, Gesture: 7},
		{Action: MouseDrag, Button: 0, Gesture: 0}, {Action: MousePress, Button: 3, Gesture: 7},
		{Action: MouseHover, Button: 0}, {Action: MouseWheelUp, Button: 3, Gesture: 1},
		{Action: MousePress, Button: 0, Gesture: 7, Modifiers: 8}, {Action: MousePress, Button: 0, Gesture: 7, X: 500},
		{Action: MousePress, Button: 0, Gesture: 7, Y: 200},
	}
	b := new(ViewBudget)
	for _, m := range cases {
		if i, e := NewMouseInput(7, [16]byte{1}, m, 1, 1, b); e == nil || i != nil || b.Used() != 0 {
			t.Fatal("invalid mouse retained owner", m)
		}
	}
	if _, e := NewMouseInput(7, [16]byte{1}, good, 0, 1, b); e == nil {
		t.Fatal("missing baseline accepted")
	}
	b.Close()
	if _, e := NewMouseInput(7, [16]byte{1}, good, 1, 1, b); e == nil {
		t.Fatal("closed budget accepted mouse")
	}
}

func TestProgramMouseFeatureHasExplicitInputDependencyAndRejectsUnassignedBits(t *testing.T) {
	f := BaseFeatures | InputReceipt | ProgramMouse
	if !f.Valid() || (BaseFeatures | ProgramMouse).Valid() || (f | Features(512)).Valid() {
		t.Fatal("mouse dependency or unknown bit not enforced")
	}
	line, e := f.Capability()
	if e != nil {
		t.Fatal(e)
	}
	got, ok, e := ParseCapability(line)
	if e != nil || !ok || got != f {
		t.Fatal("mouse feature round trip", e)
	}
}
