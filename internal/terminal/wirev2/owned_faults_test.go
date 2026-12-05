package wirev2_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"io"
	"testing"
)

func TestOwnedDecoderRejectsInvalidKindsAndHeadersBeforeBody(t *testing.T) {
	for _, test := range []struct {
		name   string
		kind   wirev2.Kind
		events bool
		mutate func([]byte)
		read   int
	}{
		{"unsubscribed-event", wirev2.Event, false, nil, 24},
		{"server-input", wirev2.Input, true, nil, 24},
		{"physical-limit", wirev2.View, false, func(b []byte) { binary.BigEndian.PutUint32(b[:4], wirev2.MaxRecord+1) }, 4},
		{"logical-limit", wirev2.View, false, func(b []byte) { binary.BigEndian.PutUint32(b[20:24], wirev2.MaxView+1) }, 24},
	} {
		t.Run(test.name, func(t *testing.T) {
			b := new(wirev2.ViewBudget)
			plain := new(wirev2.Decoder)
			d, e := plain.Owned(b)
			if e != nil {
				t.Fatal(e)
			}
			defer d.Close()
			fixed := b.Used()
			var frames bytes.Buffer
			payload := []byte(`{}`)
			if test.kind == wirev2.View {
				payload = denseView()
			}
			appendViewRecords(t, &frames, test.kind, 1, payload)
			raw := frames.Bytes()
			if test.mutate != nil {
				test.mutate(raw)
			}
			reader := &quotedViewReader{Reader: bytes.NewReader(raw)}
			if owner, e := d.NextOutput(reader, test.events); e == nil || owner != nil {
				t.Fatal("invalid output admitted")
			}
			if reader.bytes != test.read || b.Used() != fixed {
				t.Fatal("header rejection read/funded a body", reader.bytes, b.Used(), fixed)
			}
			d.Close()
			if b.Used() != 0 {
				t.Fatal("invalid header retained quota")
			}
		})
	}
}
func TestOwnedDecoderHalfMessageReleasesAssemblyAndPreservesOriginalFailure(t *testing.T) {
	var frames bytes.Buffer
	parts, e := wirev2.NewFragments(wirev2.Message{Kind: wirev2.View, ID: 1, Data: denseView()})
	if e != nil {
		t.Fatal(e)
	}
	first, _ := parts.Next()
	if e = wirev2.WriteRecord(&frames, first); e != nil {
		t.Fatal(e)
	}
	b := new(wirev2.ViewBudget)
	plain := new(wirev2.Decoder)
	d, e := plain.Owned(b)
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close()
	fixed := b.Used()
	_, firstError := d.NextOutput(&frames, false)
	if !errors.Is(firstError, io.ErrUnexpectedEOF) || b.Used() != fixed {
		t.Fatal("partial body retained or mislabeled", firstError, b.Used())
	}
	var later bytes.Buffer
	appendViewRecords(t, &later, wirev2.View, 2, smallView())
	left := later.Len()
	if _, again := d.NextOutput(&later, false); again != firstError || later.Len() != left {
		t.Fatal("failed decoder resumed or changed cause")
	}
	d.Close()
	if b.Used() != 0 {
		t.Fatal("closed partial decoder retained quota")
	}
}
func TestOwnedDecoderKeepsPreexistingHandshakeHistoryAndRefusesMixedAPI(t *testing.T) {
	var frames bytes.Buffer
	appendViewRecords(t, &frames, wirev2.Control, 1, []byte(`{"type":"bound"}`))
	plain := new(wirev2.Decoder)
	if _, e := plain.NextControl(&frames); e != nil {
		t.Fatal(e)
	}
	b := new(wirev2.ViewBudget)
	d, e := plain.Owned(b)
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close()
	appendViewRecords(t, &frames, wirev2.Control, 2, []byte(`{"type":"pong"}`))
	before := frames.Len()
	if _, e = plain.Next(&frames); e == nil || frames.Len() != before {
		t.Fatal("unfunded API entered owned stream")
	}
	owner, e := d.NextOutput(&frames, false)
	if e != nil || owner.Borrow().ID != 2 {
		t.Fatal("owned history changed", e)
	}
	owner.Release()
	appendViewRecords(t, &frames, wirev2.Control, 1, []byte(`{"type":"pong"}`))
	if owner, e = d.NextOutput(&frames, false); e == nil || owner != nil {
		t.Fatal("handshake message identity reset at ownership transition")
	}
	d.Close()
	if b.Used() != 0 {
		t.Fatal("history failure retained quota")
	}
}
