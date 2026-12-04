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
)

var copyNames = [...]string{"", "enter", "exit", "move", "anchor", "clear", "rectangle", "select-line", "scroll", "page", "search", "search-next", "search-previous"}

// CopyCommand is a finite state operation; no key binding, yank, shell command
// or clipboard side effect is implied. Search is never included in formatting.
type CopyCommand struct {
	Action      CopyAction
	DX, DY      int16
	Lines       uint16
	Up, Forward bool
	Search      string
}

func (c CopyCommand) Format(s fmt.State, _ rune) { fmt.Fprint(s, "<terminal copy command>") }
func (c CopyCommand) valid() bool {
	if c.Action == 0 || int(c.Action) >= len(copyNames) {
		return false
	}
	if c.Action != CopyMove && (c.DX != 0 || c.DY != 0) {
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
	case CopyMove:
		return c.DX >= -500 && c.DX <= 500 && c.DY >= -200 && c.DY <= 200
	case CopyScroll:
		return c.Lines > 0 && c.Lines <= 200
	case CopySearch:
		return len(c.Search) > 0 && len(c.Search) <= 65536 && utf8.ValidString(c.Search)
	}
	return true
}

func NewCopyInput(id uint64, binding [16]byte, command CopyCommand, epoch, seq uint64, budget *ViewBudget) (*OutgoingInput, error) {
	if !command.valid() || epoch == 0 || seq == 0 {
		return nil, inputError("copy-command")
	}
	var storage [256]byte
	suffix := append(storage[:0], `,"view_epoch":`...)
	suffix = strconv.AppendUint(suffix, epoch, 10)
	suffix = append(suffix, `,"view_seq":`...)
	suffix = strconv.AppendUint(suffix, seq, 10)
	suffix = append(suffix, `,"copy_action":"`...)
	suffix = append(suffix, copyNames[command.Action]...)
	suffix = append(suffix, '"')
	switch command.Action {
	case CopyMove:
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
	return newInputSuffix(id, binding, "copy", command.Search, suffix, budget)
}
