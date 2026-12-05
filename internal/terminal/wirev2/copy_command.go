package wirev2

import (
	"fmt"
	"strconv"
	"unicode/utf8"
)

type CopyAction uint8

const (
	CopyEnter CopyAction = iota + 1
	CopyExit
	CopyMove
	CopyAnchor
	CopyClear
	CopyRectangle
	CopySelectLine
	CopyScroll
	CopyPage
	CopySearch
	CopySearchNext
	CopySearchPrevious
	CopyText
	CopyKey
	CopyPointerDown
	CopyPointerDrag
	CopyPointerUp
	CopyDragBegin
	CopyPointerCancel
)

var copyNames = [...]string{"", "enter", "exit", "move", "anchor", "clear", "rectangle", "select-line", "scroll", "page", "search", "search-next", "search-previous", "text", "key", "pointer-down", "pointer-drag", "pointer-up", "drag-begin", "pointer-cancel"}

// CopyCommand uses only the native copy engine. Interaction actions need a
// separate negotiated capability and scoped reliable yank policy. Text and
// search never appear in formatting; no shell command evaluation is implied.
type CopyCommand struct {
	Action      CopyAction
	Gesture     uint64
	DX, DY      int16
	X, Y        int16
	Text        string
	Lines       uint16
	Up, Forward bool
	Search      string
}

func (c CopyCommand) Format(s fmt.State, _ rune) { fmt.Fprint(s, "<terminal copy command>") }
func (c CopyCommand) valid() bool {
	if c.Pointer() != (c.Gesture != 0) {
		return false
	}
	if c.Action == 0 || int(c.Action) >= len(copyNames) {
		return false
	}
	if c.Action != CopyMove && c.Action != CopyDragBegin && (c.DX != 0 || c.DY != 0) {
		return false
	}
	if c.Action < CopyPointerDown && (c.X != 0 || c.Y != 0) {
		return false
	}
	if c.Action != CopyText && c.Action != CopyKey && c.Text != "" {
		return false
	}
	if c.Action >= CopyPointerDown && (c.X < -500 || c.X >= 500 || c.Y < -200 || c.Y >= 200) {
		return false
	}
	if c.Action != CopyScroll && c.Lines != 0 {
		return false
	}
	if c.Action != CopyScroll && c.Action != CopyPage && c.Up {
		return false
	}
	if c.Action != CopySearch && (c.Search != "" || c.Forward) {
		return false
	}
	switch c.Action {
	case CopyText:
		return len(c.Text) > 0 && len(c.Text) <= 65536 && utf8.ValidString(c.Text)
	case CopyKey:
		return ValidInputKey(c.Text)
	case CopyPointerCancel:
		return c.X == 0 && c.Y == 0
	case CopyPointerDown:
		return c.X >= 0 && c.Y >= 0
	case CopyDragBegin:
		return c.DX >= 0 && c.DX < 500 && c.DY >= 0 && c.DY < 200
	case CopyMove:
		return c.DX >= -500 && c.DX <= 500 && c.DY >= -200 && c.DY <= 200
	case CopyScroll:
		return c.Lines > 0 && c.Lines <= 200
	case CopySearch:
		return len(c.Search) > 0 && len(c.Search) <= 65536 && utf8.ValidString(c.Search)
	}
	return true
}

func (c CopyCommand) Pointer() bool {
	return c.Action >= CopyPointerDown && c.Action <= CopyPointerCancel
}

func (c CopyCommand) Interaction() bool { return c.Action >= CopyText && c.Action <= CopyPointerCancel }

// ValidInput checks the same finite command and identity as the encoder,
// without allocating a frame or consuming a future release owner.
func (c CopyCommand) ValidInput(id, epoch, seq uint64) bool {
	return validCopyIdentity(id, c, epoch, seq)
}

func NewCopyInput(id uint64, binding [16]byte, command CopyCommand, epoch, seq uint64, budget *ViewBudget) (*OutgoingInput, error) {
	if !validCopyIdentity(id, command, epoch, seq) {
		return nil, inputError("copy-command")
	}
	var storage [256]byte
	suffix := copySuffix(storage[:0], command, epoch, seq)
	payload := command.Search
	if command.Action == CopyText || command.Action == CopyKey {
		payload = command.Text
	}
	return newInputSuffix(id, binding, "copy", payload, suffix, budget)
}

func validCopyIdentity(id uint64, c CopyCommand, epoch, seq uint64) bool {
	if id == 0 || !c.valid() || epoch == 0 || seq == 0 {
		return false
	}
	if !c.Pointer() {
		return true
	}
	if c.Action == CopyPointerDown || c.Action == CopyDragBegin {
		return c.Gesture == id
	}
	return c.Gesture < id
}

func copySuffix(storage []byte, command CopyCommand, epoch, seq uint64) []byte {
	suffix := append(storage, `,"view_epoch":`...)
	suffix = strconv.AppendUint(suffix, epoch, 10)
	suffix = append(suffix, `,"view_seq":`...)
	suffix = strconv.AppendUint(suffix, seq, 10)
	suffix = append(suffix, `,"copy_action":"`...)
	suffix = append(suffix, copyNames[command.Action]...)
	suffix = append(suffix, '"')
	switch command.Action {
	case CopyMove, CopyDragBegin:
		suffix = append(suffix, `,"copy_dx":`...)
		suffix = strconv.AppendInt(suffix, int64(command.DX), 10)
		suffix = append(suffix, `,"copy_dy":`...)
		suffix = strconv.AppendInt(suffix, int64(command.DY), 10)
	case CopyScroll, CopyPage:
		if command.Action == CopyScroll {
			suffix = append(suffix, `,"copy_lines":`...)
			suffix = strconv.AppendUint(suffix, uint64(command.Lines), 10)
		}
		suffix = append(suffix, `,"copy_up":`...)
		suffix = strconv.AppendBool(suffix, command.Up)
	case CopySearch:
		suffix = append(suffix, `,"copy_forward":`...)
		suffix = strconv.AppendBool(suffix, command.Forward)
	}
	if command.Pointer() {
		suffix = append(suffix, `,"copy_gesture":`...)
		suffix = strconv.AppendUint(suffix, command.Gesture, 10)
		suffix = append(suffix, `,"copy_x":`...)
		suffix = strconv.AppendInt(suffix, int64(command.X), 10)
		suffix = append(suffix, `,"copy_y":`...)
		suffix = strconv.AppendInt(suffix, int64(command.Y), 10)
	}
	return suffix
}
