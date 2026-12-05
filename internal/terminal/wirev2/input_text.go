package wirev2

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strconv"
	"unicode/utf8"
	"unsafe"
)

// OutgoingInput owns a prepaid encoding. AssignSequence is called once by the
// original writer. Bytes is a read-only borrow held until that Write exits.
// Release is idempotent, but must not race a borrow; there is no finalizer.
type OutgoingInput struct {
	data           []byte
	budget         *ViewBudget
	charge         uint64
	sequenceOffset int
	assigned       bool
}

func (i *OutgoingInput) Format(s fmt.State, _ rune) { fmt.Fprint(s, "<terminal input>") }
func (i *OutgoingInput) Bytes() []byte              { return i.data }
func (i *OutgoingInput) Capacity() int              { return cap(i.data) }
func inputError(reason string) error                { return NewFailure("input", reason, 0, 0, nil) }

func NewTextInput(id uint64, binding [16]byte, text string, budget *ViewBudget) (*OutgoingInput, error) {
	if len(text) == 0 || len(text) > 65536 || !utf8.ValidString(text) {
		return nil, inputError("invalid-text")
	}
	return newInput(id, binding, "text", text, budget)
}

func NewPasteInput(id uint64, binding [16]byte, text string, budget *ViewBudget) (*OutgoingInput, error) {
	if len(text) == 0 || len(text) > 65536 || !utf8.ValidString(text) {
		return nil, inputError("invalid-paste")
	}
	return newInput(id, binding, "paste", text, budget)
}

func newInput(id uint64, binding [16]byte, operation, text string, budget *ViewBudget) (*OutgoingInput, error) {
	return newInputSuffix(id, binding, operation, text, nil, budget)
}
func newInputSuffix(id uint64, binding [16]byte, operation, text string, suffix []byte, budget *ViewBudget) (*OutgoingInput, error) {
	if id == 0 || binding == [16]byte{} {
		return nil, inputError("identity")
	}
	const prefix = `{"schema":1,"type":"input","request_id":`
	const middle = `,"binding":"`
	const seq = `","input_seq":`
	const payload = `,"operation":"`
	const data = `","payload_b64":"`
	digits := 1
	for n := id; n >= 10; n /= 10 {
		digits++
	}
	size := len(prefix) + digits + len(middle) + 32 + len(seq) + 20 + len(payload) + len(operation) + len(data) + base64.StdEncoding.EncodedLen(len(text)) + len(suffix) + 2
	if size > MaxAction {
		return nil, inputError("capacity")
	}
	cost := uint64(size) + uint64(len(text)) + uint64(unsafe.Sizeof(OutgoingInput{}))
	if budget == nil || !budget.acquire(cost) {
		return nil, inputError("budget-limit")
	}
	i := &OutgoingInput{data: make([]byte, 0, size), budget: budget, charge: cost}
	return fillInput(i, id, binding, operation, text, suffix), nil
}

func (i *OutgoingInput) AssignSequence(seq uint64) error {
	if i.charge == 0 || i.assigned || seq == 0 {
		return inputError("sequence")
	}
	digits := 1
	for n := seq; n >= 10; n /= 10 {
		digits++
	}
	old := len(i.data)
	i.data = i.data[:old+digits-1]
	copy(i.data[i.sequenceOffset+digits:], i.data[i.sequenceOffset+1:old])
	_ = strconv.AppendUint(i.data[:i.sequenceOffset], seq, 10)
	i.assigned = true
	return nil
}
func (i *OutgoingInput) Release() {
	if i.charge == 0 {
		return
	}
	i.data = nil
	i.budget.mu.Lock()
	i.budget.used -= i.charge
	i.budget.mu.Unlock()
	i.charge = 0
}

func fillInput(i *OutgoingInput, id uint64, binding [16]byte, operation, text string, suffix []byte) *OutgoingInput {
	const prefix = `{"schema":1,"type":"input","request_id":`
	const middle = `,"binding":"`
	const seq = `","input_seq":`
	const payload = `,"operation":"`
	const data = `","payload_b64":"`
	i.data = append(i.data, prefix...)
	i.data = strconv.AppendUint(i.data, id, 10)
	i.data = append(i.data, middle...)
	i.data = hex.AppendEncode(i.data, binding[:])
	i.data = append(i.data, seq...)
	i.sequenceOffset = len(i.data)
	i.data = append(i.data, '0')
	i.data = append(i.data, payload...)
	i.data = append(i.data, operation...)
	i.data = append(i.data, data...)
	i.data = base64.StdEncoding.AppendEncode(i.data, []byte(text))
	i.data = append(i.data, '"')
	i.data = append(i.data, suffix...)
	i.data = append(i.data, '}')
	return i
}
