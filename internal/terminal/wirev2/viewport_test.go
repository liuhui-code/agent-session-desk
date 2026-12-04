package wirev2

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestViewportInputKeepsOrderedIdentityAndPrepaidEncoding(t *testing.T) {
	b := new(ViewBudget)
	in, e := NewViewportInput(12, [16]byte{1}, 191, 69, 4, 7, b)
	if e != nil {
		t.Fatal(e)
	}
	defer in.Release()
	if e = in.AssignSequence(99); e != nil {
		t.Fatal(e)
	}
	var fields map[string]json.RawMessage
	if e = json.Unmarshal(in.Bytes(), &fields); e != nil {
		t.Fatal(e)
	}
	want := map[string]string{"operation": `"resize"`, "payload_b64": `""`, "cols": "191", "rows": "69", "view_epoch": "4", "view_seq": "7", "input_seq": "99", "request_id": "12"}
	for name, value := range want {
		if string(fields[name]) != value {
			t.Fatalf("%s: %s", name, fields[name])
		}
	}
	if len(in.Bytes()) > in.Capacity() || b.Used() <= uint64(in.Capacity()) {
		t.Fatal("encoding not prepaid")
	}
	in.Release()
	if b.Used() != 0 {
		t.Fatal("budget retained after final owner")
	}
}

func TestViewportFeatureRequiresInputReceiptAndCanonicalOrder(t *testing.T) {
	good := BaseFeatures | InputReceipt | Features(64)
	if !good.Valid() || (BaseFeatures | Features(64)).Valid() {
		t.Fatal("viewport dependency not enforced")
	}
	line, e := good.Capability()
	if e != nil {
		t.Fatal(e)
	}
	f, ok, e := ParseCapability(line)
	if e != nil || !ok || f != good {
		t.Fatal("viewport feature did not round trip")
	}
}

func TestViewportReplyRejectsMalformedDimensionsAndUnknownFields(t *testing.T) {
	good := `{"schema":1,"type":"viewport_result","request_id":3,"input_seq":1,"binding":"01010101010101010101010101010101","cols":191,"rows":69,"native_calls":0}`
	if r, e := DecodeViewportResult([]byte(good)); e != nil || r.Cols != 191 || r.NativeCalls != 0 {
		t.Fatal("valid unchanged native result rejected", e)
	}
	for _, pair := range [][2]string{{`"cols":191`, `"cols":501`}, {`"rows":69`, `"rows":0`}, {`"cols":191`, `"cols":null`}, {`"native_calls":0`, `"native_calls":4294967296`}, {`"input_seq":1`, `"input_seq":0`}, {`"schema":1`, `"schema":1,"private":1`}, {`"native_calls":0`, `"native_calls":0,"native_calls":1`}} {
		if _, e := DecodeViewportResult([]byte(strings.Replace(good, pair[0], pair[1], 1))); e == nil {
			t.Fatal("bad viewport result accepted")
		}
	}
}

func TestViewportInputRejectsInvalidGridWithoutRetainedAllocation(t *testing.T) {
	for _, v := range [][4]uint64{{0, 1, 1, 1}, {501, 1, 1, 1}, {1, 0, 1, 1}, {1, 201, 1, 1}, {1, 1, 0, 1}, {1, 1, 1, 0}} {
		b := new(ViewBudget)
		if _, e := NewViewportInput(1, [16]byte{1}, uint16(v[0]), uint16(v[1]), v[2], v[3], b); e == nil || b.Used() != 0 {
			t.Fatal("invalid grid retained an owner")
		}
	}
}
