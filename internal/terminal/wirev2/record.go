// Package wirev2 implements the bounded ADR-0097 record envelope. It does not
// imply that an endpoint has negotiated or implemented this protocol.
package wirev2

import (
	"encoding/binary"
	"fmt"
	"io"
)

const (
	HeaderBytes        = 24
	MaxRecord          = 64 * 1024
	MaxView            = 2 * 1024 * 1024
	MaxControl         = 8 * 1024
	MaxAction          = 96 * 1024
	First       uint16 = 1
	Last        uint16 = 2
)

type Kind uint8

const presentationKinds Kind = 255 // private phase masks; never wire kinds
const eventOutputKinds Kind = 254

const (
	Control Kind = iota + 1
	Input
	Event
	View
)

type Record struct {
	Kind          Kind
	Flags         uint16
	ID            uint64
	Offset, Total uint32
	Data          []byte
}

// Error exposes only structural metadata. Unwrap preserves typed classification;
// the private cause must never enter JSON or debug formatting of diagnostics.
type Error struct {
	Phase, Reason  string
	Declared, Read uint32
	cause          error
}

func (e *Error) Error() string {
	return fmt.Sprintf("terminal v2 %s: %s (declared=%d read=%d)", e.Phase, e.Reason, e.Declared, e.Read)
}
func (e *Error) Unwrap() error { return e.cause }

// NewFailure lets endpoint adapters preserve typed causes without formatting
// OS errors, endpoints or payload into diagnostics. Phase/reason are protocol
// constants supplied by trusted code, never peer text.
func NewFailure(phase, reason string, declared, read uint32, cause error) error {
	return &Error{Phase: phase, Reason: reason, Declared: declared, Read: read, cause: cause}
}

func (e *Error) Format(state fmt.State, verb rune) {
	if verb == 'q' {
		_, _ = fmt.Fprintf(state, "%q", e.Error())
		return
	}
	_, _ = io.WriteString(state, e.Error())
}

func logicalLimit(kind Kind) uint32 {
	switch kind {
	case Control:
		return MaxControl
	case Input, Event:
		return MaxAction
	case View:
		return MaxView
	}
	return 0
}

func validate(r Record, payload int) error {
	limit := logicalLimit(r.Kind)
	if payload < 1 || payload > MaxRecord-HeaderBytes {
		return &Error{Phase: "header", Reason: "record-limit"}
	}
	if limit == 0 || r.Total == 0 || r.Total > limit || r.ID == 0 || r.Flags & ^(First|Last) != 0 {
		return &Error{Phase: "header", Reason: "invalid-header", Declared: r.Total}
	}
	end := uint64(r.Offset) + uint64(payload)
	if end > uint64(r.Total) || (r.Flags&First != 0) != (r.Offset == 0) || (r.Flags&Last != 0) != (end == uint64(r.Total)) {
		return &Error{Phase: "header", Reason: "invalid-fragment", Declared: r.Total}
	}
	if r.Kind == Control && r.Flags != First|Last {
		return &Error{Phase: "header", Reason: "fragmented-control", Declared: r.Total}
	}
	return nil
}

func WriteRecord(w io.Writer, r Record) error {
	if err := validate(r, len(r.Data)); err != nil {
		return err
	}
	var header [HeaderBytes]byte
	binary.BigEndian.PutUint32(header[:4], uint32(HeaderBytes+len(r.Data)))
	header[4], header[5] = 2, byte(r.Kind)
	binary.BigEndian.PutUint16(header[6:8], r.Flags)
	binary.BigEndian.PutUint64(header[8:16], r.ID)
	binary.BigEndian.PutUint32(header[16:20], r.Offset)
	binary.BigEndian.PutUint32(header[20:24], r.Total)
	if err := writeAll(w, header[:], "header-write"); err != nil {
		return err
	}
	return writeAll(w, r.Data, "body-write")
}

func writeAll(w io.Writer, data []byte, phase string) error {
	declared, done := len(data), 0
	for len(data) > 0 {
		n, err := w.Write(data)
		if n < 0 || n > len(data) {
			n, err = 0, io.ErrShortWrite
		}
		done += n
		data = data[n:]
		if err == nil && n == 0 {
			err = io.ErrNoProgress
		}
		if err != nil {
			return &Error{Phase: phase, Reason: "write-failed", Declared: uint32(declared), Read: uint32(done), cause: err}
		}
	}
	return nil
}

func ReadRecord(r io.Reader) (Record, error) { return readRecord(r, 0) }
func readRecord(r io.Reader, expected Kind) (Record, error) {
	return readRecordAllocated(r, expected, nil)
}

func readRecordAllocated(r io.Reader, expected Kind, allocate func(Record, int) ([]byte, error)) (Record, error) {
	var header [HeaderBytes]byte
	n, err := io.ReadFull(r, header[:4])
	if n == 0 && err == io.EOF {
		return Record{}, io.EOF
	}
	if err != nil {
		return Record{}, &Error{Phase: "header", Reason: "read-failed", Read: uint32(n), Declared: HeaderBytes, cause: err}
	}
	size := binary.BigEndian.Uint32(header[:4])
	if size <= HeaderBytes || size > MaxRecord {
		return Record{}, &Error{Phase: "header", Reason: "record-limit", Declared: size, Read: 4}
	}
	n, err = io.ReadFull(r, header[4:])
	if err != nil {
		return Record{}, &Error{Phase: "header", Reason: "read-failed", Declared: size, Read: uint32(n + 4), cause: err}
	}
	value := Record{Kind: Kind(header[5]), Flags: binary.BigEndian.Uint16(header[6:8]),
		ID: binary.BigEndian.Uint64(header[8:16]), Offset: binary.BigEndian.Uint32(header[16:20]), Total: binary.BigEndian.Uint32(header[20:24])}
	if header[4] != 2 {
		return Record{}, &Error{Phase: "header", Reason: "version-changed", Declared: size, Read: HeaderBytes}
	}
	if err := validate(value, int(size)-HeaderBytes); err != nil {
		return Record{}, err
	}
	if expected != 0 && value.Kind != expected && !(expected == presentationKinds && (value.Kind == Control || value.Kind == View)) && !(expected == eventOutputKinds && (value.Kind == Control || value.Kind == View || value.Kind == Event)) {
		return Record{}, &Error{Phase: "header", Reason: "unexpected-kind", Declared: size, Read: HeaderBytes}
	}
	if allocate == nil {
		value.Data = make([]byte, int(size)-HeaderBytes)
	} else {
		value.Data, err = allocate(value, int(size)-HeaderBytes)
		if err != nil {
			return Record{}, err
		}
		if len(value.Data) != int(size)-HeaderBytes {
			return Record{}, NewFailure("body", "capacity-plan", size, HeaderBytes, nil)
		}
	}
	n, err = io.ReadFull(r, value.Data)
	if err != nil {
		return Record{}, &Error{Phase: "body", Reason: "read-failed", Declared: size, Read: uint32(n + HeaderBytes), cause: err}
	}
	return value, nil
}
