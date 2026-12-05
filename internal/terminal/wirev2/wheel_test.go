package wirev2

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestWheelIsNegotiatedSemanticInputNotAFakePTYReceipt(t *testing.T) {
	f := BaseFeatures | InputReceipt | CopyState | ProgramMouse | Wheel
	if !f.Valid() || (f &^ CopyState).Valid() || (f &^ ProgramMouse).Valid() {
		t.Fatal("wheel capability dependencies absent")
	}
	b := new(ViewBudget)
	for _, mods := range []uint8{0, 1, 2, 4, 7} {
		owner, e := NewWheelInput(7, [16]byte{1}, MouseCommand{Action: MouseWheelUp, Button: 3, Modifiers: mods, X: 4, Y: 2}, 1, 3, b)
		if e != nil {
			t.Fatal(e)
		}
		var q struct {
			Operation string
			Mouse     struct {
				Modifiers uint8
				Action    string
			}
		}
		if e = json.Unmarshal(owner.Bytes(), &q); e != nil || q.Operation != "wheel" || q.Mouse.Modifiers != mods || q.Mouse.Action != "wheel-up" {
			t.Fatal("host wheel changed", e)
		}
		owner.Release()
	}
	if _, e := NewWheelInput(7, [16]byte{1}, MouseCommand{Action: MousePress, Button: 0, Gesture: 7}, 1, 3, b); e == nil {
		t.Fatal("wheel admitted a press")
	}
	if b.Used() != 0 {
		t.Fatal("wheel owner leaked")
	}
}

func TestWheelResultDistinguishesStateAndNativeEvidence(t *testing.T) {
	state := `{"schema":1,"type":"wheel_result","request_id":7,"input_seq":2,"binding":"01000000000000000000000000000000","cols":120,"rows":32,"copy_mode":true,"scroll_offset":3,"native_written":false,"queued_items":0}`
	if r, e := DecodeWheelResult([]byte(state)); e != nil || r.NativeWritten || r.ScrollOffset != 3 {
		t.Fatal(e)
	}
	bad := []string{
		strings.Replace(state, `"native_written":false`, `"native_written":true`, 1),
		strings.Replace(state, `"queued_items":0`, `"queued_items":1`, 1),
		strings.Replace(state, `"native_written":false,"queued_items":0`, `"native_written":true,"queued_items":1`, 1),
		strings.Replace(state, `"rows":32`, `"rows":201`, 1),
		strings.Replace(state, `"request_id":7`, `"request_id":0`, 1),
		strings.Replace(state, `"queued_items":0`, `"queued_items":null`, 1),
		strings.TrimSuffix(state, "}") + `,"yank_event_id":1}`,
	}
	for _, data := range bad {
		if _, e := DecodeWheelResult([]byte(data)); e == nil {
			t.Fatal("malformed wheel result accepted")
		}
	}
	native := strings.Replace(strings.Replace(strings.Replace(state, `"copy_mode":true`, `"copy_mode":false`, 1), `"native_written":false`, `"native_written":true`, 1), `"queued_items":0`, `"queued_items":1`, 1)
	if r, e := DecodeWheelResult([]byte(native)); e != nil || !r.NativeWritten || r.QueuedItems != 1 {
		t.Fatal(e)
	}
}
