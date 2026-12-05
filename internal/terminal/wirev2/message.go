package wirev2

import (
	"errors"
	"io"
)

type Message struct {
	Kind Kind
	ID   uint64
	Data []byte
}

// Fragments borrows an immutable payload owned by the caller. Only one small
// record is exposed at a time; it never constructs a list of all wire copies.
type Fragments struct {
	message Message
	offset  int
}

func NewFragments(message Message) (*Fragments, error) {
	limit := logicalLimit(message.Kind)
	if message.ID == 0 || len(message.Data) == 0 || uint64(len(message.Data)) > uint64(limit) {
		return nil, &Error{Phase: "message", Reason: "message-limit"}
	}
	return &Fragments{message: message}, nil
}

func (f *Fragments) Next() (Record, bool) {
	if f.offset >= len(f.message.Data) {
		return Record{}, false
	}
	end := min(f.offset+MaxRecord-HeaderBytes, len(f.message.Data))
	flags := uint16(0)
	if f.offset == 0 {
		flags |= First
	}
	if end == len(f.message.Data) {
		flags |= Last
	}
	value := Record{Kind: f.message.Kind, ID: f.message.ID, Flags: flags,
		Offset: uint32(f.offset), Total: uint32(len(f.message.Data)), Data: f.message.Data[f.offset:end]}
	f.offset = end
	return value, true
}

type assembly struct {
	memory *ViewLease
	kind   Kind
	id     uint64
	total  uint32
	data   []byte
}

// Decoder has exactly two assembly slots. Control records can pass an
// incomplete view; they cannot allocate arbitrary per-message state.
type Decoder struct {
	owned        bool
	highest      uint64
	view, action *assembly
	failed       error
}

func (d *Decoder) Next(r io.Reader) (Message, error) { return d.next(r, 0) }

// NextPresentation allows only the two implemented read-only service kinds.
// Reject input/events at the header before allocating their payload.
func (d *Decoder) NextPresentation(r io.Reader) (Message, error) { return d.next(r, presentationKinds) }

// NextOutput admits Event only after the endpoint validated its subscription.
// Input is always refused at the header, before allocating its payload.
func (d *Decoder) NextOutput(r io.Reader, events bool) (Message, error) {
	if events {
		return d.next(r, eventOutputKinds)
	}
	return d.NextPresentation(r)
}

// NextControl keeps this decoder's history while refusing other kinds before
// payload allocation. Use only when the protocol phase requires control.
func (d *Decoder) NextControl(r io.Reader) (Message, error) { return d.next(r, Control) }
func (d *Decoder) next(r io.Reader, expected Kind) (Message, error) {
	if d.owned {
		return Message{}, NewFailure("message", "owned-reader-required", 0, 0, nil)
	}
	if d.failed != nil {
		return Message{}, d.failed
	}
	for {
		record, err := readRecord(r, expected)
		if err != nil {
			if errors.Is(err, io.EOF) && d.view == nil && d.action == nil && err == io.EOF {
				return Message{}, io.EOF
			}
			if err == io.EOF {
				err = &Error{Phase: "message", Reason: "incomplete-message", cause: io.ErrUnexpectedEOF}
			}
			return d.fail(err)
		}
		message, complete, err := d.accept(record)
		if err != nil {
			return d.fail(err)
		}
		if complete {
			return message, nil
		}
	}
}

// Close is called by the sole decoder owner after its I/O loop ends. Retained
// incomplete assemblies are discarded; a closed decoder never resumes reads.
func (d *Decoder) Close() {
	d.releaseAssemblies()
	if d.failed == nil {
		d.failed = &Error{Phase: "message", Reason: "closed"}
	}
}

func (d *Decoder) fail(err error) (Message, error) {
	d.releaseAssemblies()
	d.failed = err
	return Message{}, err
}

func (d *Decoder) accept(r Record) (Message, bool, error) {
	first := r.Flags&First != 0
	slot := &d.action
	if r.Kind == View {
		slot = &d.view
	}
	if first {
		if r.Kind != Control && *slot != nil {
			return Message{}, false, &Error{Phase: "message", Reason: "assembly-slot-full"}
		}
		if r.ID <= d.highest {
			return Message{}, false, &Error{Phase: "message", Reason: "message-id-reused"}
		}
		d.highest = r.ID
		if r.Flags&Last != 0 {
			return Message{Kind: r.Kind, ID: r.ID, Data: r.Data}, true, nil
		}
	}
	if first {
		*slot = &assembly{kind: r.Kind, id: r.ID, total: r.Total, data: make([]byte, 0, int(r.Total))}
	}
	a := *slot
	if a == nil || a.id != r.ID || a.kind != r.Kind || a.total != r.Total || uint64(len(a.data)) != uint64(r.Offset) {
		return Message{}, false, &Error{Phase: "message", Reason: "fragment-out-of-order", Declared: r.Total}
	}
	a.data = append(a.data, r.Data...)
	if r.Flags&Last == 0 {
		return Message{}, false, nil
	}
	*slot = nil
	return Message{Kind: a.kind, ID: a.id, Data: a.data}, true, nil
}

func (d *Decoder) releaseAssemblies() {
	for _, a := range []*assembly{d.view, d.action} {
		if a != nil {
			a.data = nil
			a.memory.Release()
		}
	}
	d.view, d.action = nil, nil
}
