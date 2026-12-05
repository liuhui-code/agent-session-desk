package wirev2

import "strconv"

type MouseAction uint8

const (
	MousePress MouseAction = iota + 1
	MouseRelease
	MouseDrag
	MouseHover
	MouseWheelUp
	MouseWheelDown
)

var mouseNames = [...]string{"", "press", "release", "drag", "hover", "wheel-up", "wheel-down"}

// MouseCommand describes only host-delivered intent, never raw Win32 records.
// Button 0/1/2 is left/middle/right; 3 is no button. Gesture identifies the
// original press request, not an Agent action or a reusable authorization.
type MouseCommand struct {
	Action            MouseAction
	Button, Modifiers uint8
	X, Y              uint16
	Gesture           uint64
}

func (m MouseCommand) valid(id uint64) bool {
	if m.Action < MousePress || m.Action > MouseWheelDown || m.Modifiers > 7 || m.X >= 500 || m.Y >= 200 {
		return false
	}
	if m.Action >= MouseHover {
		return m.Button == 3 && m.Gesture == 0
	}
	if m.Button > 2 || m.Gesture == 0 {
		return false
	}
	if m.Action == MousePress {
		return m.Gesture == id
	}
	return m.Gesture < id
}

func NewMouseInput(id uint64, binding [16]byte, m MouseCommand, epoch, seq uint64, budget *ViewBudget) (*OutgoingInput, error) {
	if !m.valid(id) || epoch == 0 || seq == 0 {
		return nil, inputError("mouse-command")
	}
	var storage [256]byte
	b := mouseSuffix(storage[:0], m, epoch, seq)
	return newInputSuffix(id, binding, "mouse", "", b, budget)
}
func mouseSuffix(storage []byte, m MouseCommand, epoch, seq uint64) []byte {
	b := append(storage, `,"view_epoch":`...)
	b = strconv.AppendUint(b, epoch, 10)
	b = append(b, `,"view_seq":`...)
	b = strconv.AppendUint(b, seq, 10)
	b = append(b, `,"mouse":{"action":"`...)
	b = append(b, mouseNames[m.Action]...)
	b = append(b, `","button":`...)
	b = strconv.AppendUint(b, uint64(m.Button), 10)
	b = append(b, `,"modifiers":`...)
	b = strconv.AppendUint(b, uint64(m.Modifiers), 10)
	b = append(b, `,"x":`...)
	b = strconv.AppendUint(b, uint64(m.X), 10)
	b = append(b, `,"y":`...)
	b = strconv.AppendUint(b, uint64(m.Y), 10)
	b = append(b, `,"gesture":`...)
	b = strconv.AppendUint(b, m.Gesture, 10)
	b = append(b, '}')
	return b
}
