package wirev2_test

import (
	"bytes"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestPhysicalRecordMatchesIndependentHeaderGolden(t *testing.T) {
	const golden = "0000001a02040003000000000000000700000000000000027b7d"
	want, err := hex.DecodeString(golden)
	if err != nil {
		t.Fatal(err)
	}
	var wire bytes.Buffer
	value := wirev2.Record{Kind: wirev2.View, ID: 7, Flags: wirev2.First | wirev2.Last, Total: 2, Data: []byte("{}")}
	if err := wirev2.WriteRecord(&wire, value); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(wire.Bytes(), want) {
		t.Fatalf("header differs from 24-byte ADR golden: %x", wire.Bytes())
	}
	got, err := wirev2.ReadRecord(&wire)
	if err != nil || got.Kind != value.Kind || got.ID != value.ID || got.Offset != 0 || got.Total != 2 || got.Flags != value.Flags || !bytes.Equal(got.Data, value.Data) {
		t.Fatalf("record round trip: %#v, %v", got, err)
	}
}

func TestFragmentedViewAllowsControlDeliveryBeforeCompleteScreen(t *testing.T) {
	body := []byte(strings.Repeat("中文e\u0301", 20000))
	parts, err := wirev2.NewFragments(wirev2.Message{Kind: wirev2.View, ID: 1, Data: body})
	if err != nil {
		t.Fatal(err)
	}
	var wire bytes.Buffer
	first, ok := parts.Next()
	if !ok || first.Flags != wirev2.First {
		t.Fatal("missing first fragment")
	}
	if err := wirev2.WriteRecord(&wire, first); err != nil {
		t.Fatal(err)
	}
	if err := wirev2.WriteRecord(&wire, wirev2.Record{Kind: wirev2.Control, ID: 2, Flags: wirev2.First | wirev2.Last, Total: 4, Data: []byte("ping")}); err != nil {
		t.Fatal(err)
	}
	for {
		record, more := parts.Next()
		if !more {
			break
		}
		if err := wirev2.WriteRecord(&wire, record); err != nil {
			t.Fatal(err)
		}
	}
	var decoder wirev2.Decoder
	control, err := decoder.Next(&wire)
	if err != nil || control.Kind != wirev2.Control || string(control.Data) != "ping" {
		t.Fatalf("control blocked by view: %#v %v", control, err)
	}
	view, err := decoder.Next(&wire)
	if err != nil || view.ID != 1 || view.Kind != wirev2.View || !bytes.Equal(view.Data, body) {
		t.Fatalf("partial or corrupted view: id=%d bytes=%d err=%v", view.ID, len(view.Data), err)
	}
}
