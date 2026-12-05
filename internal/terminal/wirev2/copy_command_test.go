package wirev2

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestCopyCommandEnterUsesOriginalInputSequenceAndBaseline(t *testing.T) {
	budget := new(ViewBudget)
	owner, e := NewCopyInput(7, [16]byte{1}, CopyCommand{Action: CopyEnter}, 3, 5, budget)
	if e != nil {
		t.Fatal(e)
	}
	defer owner.Release()
	if e = owner.AssignSequence(11); e != nil {
		t.Fatal(e)
	}
	var raw map[string]json.RawMessage
	if e = json.Unmarshal(owner.Bytes(), &raw); e != nil {
		t.Fatal(e)
	}
	for k, want := range map[string]string{"operation": `"copy"`, "copy_action": `"enter"`, "payload_b64": `""`, "view_epoch": "3", "view_seq": "5", "input_seq": "11"} {
		if string(raw[k]) != want {
			t.Fatal("copy encoding changed", k, string(raw[k]))
		}
	}
	owner.Release()
	if budget.Used() != 0 {
		t.Fatal("copy input owner leaked")
	}
}

func TestCopyStateFeatureRequiresInputReceiptAndDoesNotConsumeUnknownBits(t *testing.T) {
	unknown := uint64(1 << 15)
	f := BaseFeatures | InputReceipt | Features(128)
	if !f.Valid() || (BaseFeatures | Features(128)).Valid() || (f | Features(unknown)).Valid() {
		t.Fatal("copy feature not bounded or dependency absent")
	}
	line, e := f.Capability()
	if e != nil {
		t.Fatal(e)
	}
	got, ok, e := ParseCapability(line)
	if e != nil || !ok || got != f {
		t.Fatal("copy feature round trip failed", e)
	}
}

func TestCopyCommandRejectsInvalidOrUnfundedInputsBeforeRetainingOwner(t *testing.T) {
	bad := []CopyCommand{{}, {Action: CopyAction(255)}, {Action: CopyMove, DX: 501}, {Action: CopyMove, DY: -201}, {Action: CopyScroll}, {Action: CopyScroll, Lines: 201}, {Action: CopyEnter, Search: "untrusted"}, {Action: CopyEnter, Up: true}, {Action: CopySearch}, {Action: CopySearch, Search: string([]byte{255})}}
	for _, command := range bad {
		b := new(ViewBudget)
		if _, e := NewCopyInput(1, [16]byte{1}, command, 1, 1, b); e == nil || b.Used() != 0 {
			t.Fatal("invalid copy command retained memory")
		}
	}
	b := new(ViewBudget)
	b.Close()
	if _, e := NewCopyInput(1, [16]byte{1}, CopyCommand{Action: CopyEnter}, 1, 1, b); e == nil || b.Used() != 0 {
		t.Fatal("unfunded command retained owner")
	}
}

func TestCopyCommandSearchIsLiteralUnicodeAndDoesNotLeakThroughFormatting(t *testing.T) {
	command := CopyCommand{Action: CopySearch, Search: "public 界e\u0301🙂 ; run-shell not-a-command", Forward: true}
	b := new(ViewBudget)
	owner, e := NewCopyInput(7, [16]byte{1}, command, 1, 1, b)
	if e != nil {
		t.Fatal(e)
	}
	defer owner.Release()
	if e = owner.AssignSequence(1); e != nil {
		t.Fatal(e)
	}
	var r struct {
		Payload string `json:"payload_b64"`
		Forward bool   `json:"copy_forward"`
	}
	if e = json.Unmarshal(owner.Bytes(), &r); e != nil {
		t.Fatal(e)
	}
	decoded, e := base64.StdEncoding.DecodeString(r.Payload)
	if e != nil || string(decoded) != command.Search || !r.Forward {
		t.Fatal("search bytes changed")
	}
	if strings.Contains(fmt.Sprintf("%v %#v %q", command, command, owner), "public") {
		t.Fatal("search content leaked")
	}
}
