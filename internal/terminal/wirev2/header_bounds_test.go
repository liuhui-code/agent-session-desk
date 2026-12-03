package wirev2_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestPhysicalAndLogicalLimitsRejectBeforeReadingPayload(t *testing.T) {
	for _, size := range []uint32{0, 23, 24, wirev2.MaxRecord + 1, ^uint32(0)} {
		var header [4]byte
		binary.BigEndian.PutUint32(header[:], size)
		_, err := wirev2.ReadRecord(bytes.NewReader(header[:]))
		var detail *wirev2.Error
		if !errors.As(err, &detail) || detail.Reason != "record-limit" || detail.Read != 4 {
			t.Fatalf("size %d: %v", size, err)
		}
	}
	for _, tc := range []struct {
		name   string
		mutate func([]byte)
	}{
		{"unknown-kind", func(h []byte) { h[5] = 255 }},
		{"version", func(h []byte) { h[4] = 3 }},
		{"flags", func(h []byte) { h[7] = 7 }},
		{"zero-id", func(h []byte) { binary.BigEndian.PutUint64(h[8:16], 0) }},
		{"view-budget", func(h []byte) { binary.BigEndian.PutUint32(h[20:24], wirev2.MaxView+1) }},
		{"control-budget", func(h []byte) { h[5] = byte(wirev2.Control); binary.BigEndian.PutUint32(h[20:24], wirev2.MaxControl+1) }},
		{"offset-overflow", func(h []byte) { binary.BigEndian.PutUint32(h[16:20], ^uint32(0)) }},
		{"missing-first", func(h []byte) { h[7] = byte(wirev2.Last) }},
		{"missing-last", func(h []byte) { h[7] = byte(wirev2.First) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var original bytes.Buffer
			if err := wirev2.WriteRecord(&original, wirev2.Record{Kind: wirev2.View, ID: 1, Flags: wirev2.First | wirev2.Last, Total: 2, Data: []byte("{}")}); err != nil {
				t.Fatal(err)
			}
			header := append([]byte(nil), original.Bytes()[:wirev2.HeaderBytes]...)
			tc.mutate(header)
			reader := io.MultiReader(bytes.NewReader(header), panicReader{})
			if _, err := wirev2.ReadRecord(reader); err == nil {
				t.Fatal("invalid header accepted")
			}
		})
	}
}

type panicReader struct{}

func (panicReader) Read([]byte) (int, error) { panic("invalid header reached payload read") }

func TestFragmenterRejectsOversizedMessagesBeforeReturningAnyFragment(t *testing.T) {
	for _, tc := range []struct {
		kind  wirev2.Kind
		limit int
	}{{wirev2.Control, wirev2.MaxControl}, {wirev2.Input, wirev2.MaxAction}, {wirev2.Event, wirev2.MaxAction}, {wirev2.View, wirev2.MaxView}} {
		if _, err := wirev2.NewFragments(wirev2.Message{Kind: tc.kind, ID: 1, Data: make([]byte, tc.limit+1)}); err == nil {
			t.Fatal("logical limit bypassed", tc.kind)
		}
		parts, err := wirev2.NewFragments(wirev2.Message{Kind: tc.kind, ID: 1, Data: make([]byte, tc.limit)})
		if err != nil {
			t.Fatal(err)
		}
		total := 0
		for {
			part, more := parts.Next()
			if !more {
				break
			}
			if len(part.Data)+wirev2.HeaderBytes > wirev2.MaxRecord {
				t.Fatal("physical limit")
			}
			total += len(part.Data)
		}
		if total != tc.limit {
			t.Fatal("message truncated")
		}
	}
}

func FuzzPhysicalRecordBounds(f *testing.F) {
	f.Add([]byte{0, 0, 0, 0})
	f.Add([]byte{255, 255, 255, 255})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > wirev2.MaxRecord*2 {
			return
		}
		record, err := wirev2.ReadRecord(bytes.NewReader(data))
		if err == nil && (len(record.Data)+wirev2.HeaderBytes > wirev2.MaxRecord || uint64(record.Offset)+uint64(len(record.Data)) > uint64(record.Total)) {
			t.Fatal("unsafe record escaped")
		}
	})
}
