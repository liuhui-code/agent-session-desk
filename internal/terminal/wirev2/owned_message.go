package wirev2

import (
	"fmt"
	"io"
	"sync/atomic"
	"unsafe"
)

// OwnedDecoder shares the original record history, while paying the complete
// declared message before any body read. One reader owns it; Close after I/O
// ends. The ordinary Decoder API cannot be mixed into an owned read stream.
type OwnedDecoder struct {
	control             [MaxControl]byte
	controlBusy, closed bool
	wire                *Decoder
	budget              *ViewBudget
	memory              *ViewLease
	eventWindow         atomic.Pointer[ViewBudget]
	eventWindowClosed   atomic.Bool
}

// OwnedMessage is a paid immutable message. Borrow is read-only until Release
// or View transfers it. No returned byte slice may be mutated or retained after
// transfer. It does not authorize an input, view ACK or host effect.
type OwnedMessage struct {
	control *OwnedDecoder
	kind    Kind
	id      uint64
	data    []byte
	memory  *ViewLease
	budget  *ViewBudget
}

func (d *OwnedDecoder) Format(s fmt.State, _ rune) { fmt.Fprint(s, "<owned terminal decoder>") }
func (m *OwnedMessage) Format(s fmt.State, _ rune) { fmt.Fprint(s, "<owned terminal message>") }
func (m *OwnedMessage) Borrow() Message            { return Message{Kind: m.kind, ID: m.id, Data: m.data} }
func (m *OwnedMessage) Release() {
	if m != nil {
		if m.control != nil {
			clear(m.data)
		}
		m.data = nil
		m.memory.Release()
		m.memory = nil
		if d := m.control; d != nil {
			m.control = nil
			d.controlBusy = false
			if d.closed {
				d.memory.Release()
			}
		}
	}
}
func (d *Decoder) Owned(budget *ViewBudget) (*OwnedDecoder, error) {
	if d.failed != nil {
		return nil, d.failed
	}
	if d.owned || d.view != nil || d.action != nil || budget == nil {
		return nil, NewFailure("message", "owner-state", 0, 0, nil)
	}
	memory := budget.Reserve(uint64(unsafe.Sizeof(OwnedDecoder{}) + unsafe.Sizeof(Decoder{}) + unsafe.Sizeof(assembly{}) + unsafe.Sizeof(OwnedMessage{})))
	if memory == nil {
		return nil, viewError("budget-limit")
	}
	d.owned = true
	return &OwnedDecoder{wire: d, budget: budget, memory: memory}, nil
}
func (d *OwnedDecoder) Close() {
	if d != nil {
		d.eventWindowClosed.Store(true)
		d.closed = true
		d.wire.Close()
		if budget := d.eventWindow.Load(); budget != nil {
			budget.Close()
		}
		if !d.controlBusy {
			d.memory.Release()
		}
	}
}
func (d *OwnedDecoder) Fail(err error) error                           { _, e := d.wire.fail(err); return e }
func (d *OwnedDecoder) Next(r io.Reader) (*OwnedMessage, error)        { return d.next(r, 0) }
func (d *OwnedDecoder) NextControl(r io.Reader) (*OwnedMessage, error) { return d.next(r, Control) }
func (d *OwnedDecoder) NextPresentation(r io.Reader) (*OwnedMessage, error) {
	return d.next(r, presentationKinds)
}
func (d *OwnedDecoder) NextOutput(r io.Reader, events bool) (*OwnedMessage, error) {
	if events {
		return d.next(r, eventOutputKinds)
	}
	return d.NextPresentation(r)
}
func (d *OwnedDecoder) next(r io.Reader, expected Kind) (*OwnedMessage, error) {
	if d.wire.failed != nil {
		return nil, d.wire.failed
	}
	if d.controlBusy {
		return nil, NewFailure("message", "control-owner-pending", 0, 0, nil)
	}
	for {
		var owner *assembly
		record, err := readRecordAllocated(r, expected, func(header Record, n int) ([]byte, error) {
			slot := &d.wire.action
			if header.Kind == View {
				slot = &d.wire.view
			}
			if header.Flags&First != 0 {
				if header.Kind != Control && *slot != nil {
					return nil, NewFailure("message", "assembly-slot-full", 0, 0, nil)
				}
				if header.ID <= d.wire.highest {
					return nil, NewFailure("message", "message-id-reused", 0, 0, nil)
				}
				if header.Kind == Control {
					d.controlBusy = true
					owner = &assembly{kind: header.Kind, id: header.ID, total: header.Total, data: d.control[:0]}
				} else {
					budget := d.budget
					if header.Kind == Event {
						if eventBudget := d.eventWindow.Load(); eventBudget != nil {
							budget = eventBudget
						}
					}
					memory := budget.Reserve(uint64(header.Total) + uint64(unsafe.Sizeof(assembly{})+unsafe.Sizeof(OwnedMessage{})))
					if memory == nil {
						// Declared is logical body bytes; none were read. Physical
						// header consumption is independently 24 bytes.
						return nil, NewFailure("message", "budget-limit", header.Total, 0, nil)
					}
					owner = &assembly{kind: header.Kind, id: header.ID, total: header.Total, memory: memory, data: make([]byte, 0, int(header.Total))}
				}
				d.wire.highest = header.ID
				if header.Kind != Control {
					*slot = owner
				}
			} else {
				owner = *slot
			}
			if owner == nil || owner.id != header.ID || owner.kind != header.Kind || owner.total != header.Total || uint64(len(owner.data)) != uint64(header.Offset) {
				return nil, NewFailure("message", "fragment-out-of-order", header.Total, 0, nil)
			}
			return owner.data[len(owner.data) : len(owner.data)+n], nil
		})
		if err != nil {
			if owner != nil && owner != d.wire.view && owner != d.wire.action {
				owner.memory.Release()
				if owner.kind == Control {
					clear(d.control[:owner.total])
					d.controlBusy = false
				}
			}
			if err == io.EOF && d.wire.view == nil && d.wire.action == nil {
				return nil, io.EOF
			}
			if err == io.EOF {
				err = NewFailure("message", "incomplete-message", 0, 0, io.ErrUnexpectedEOF)
			}
			return nil, d.Fail(err)
		}
		owner.data = owner.data[:len(owner.data)+len(record.Data)]
		if record.Flags&Last == 0 {
			continue
		}
		if record.Kind == View {
			d.wire.view = nil
		} else if record.Kind != Control {
			d.wire.action = nil
		}
		message := &OwnedMessage{kind: owner.kind, id: owner.id, data: owner.data[:len(owner.data):len(owner.data)], memory: owner.memory, budget: d.budget}
		if owner.memory != nil {
			message.budget = owner.memory.budget
		}
		if record.Kind == Control {
			message.control = d
		}
		owner.data, owner.memory = nil, nil
		return message, nil
	}
}
