package wirev2

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestOutgoingInputPreservesTextAndAssignsSequenceOnceWithinSharedBudget(t *testing.T) {
	for _, seq := range []uint64{1, 10, 9999999999999999999, ^uint64(0)} {
		budget := new(ViewBudget)
		text := "public 界🐈\x00\x03\t\r\x1b"
		owner, e := NewTextInput(43, [16]byte{1}, text, budget)
		if e != nil {
			t.Fatal(e)
		}
		if budget.Used() <= uint64(owner.Capacity()) {
			t.Fatal("owner and staging not prepaid")
		}
		if e = owner.AssignSequence(seq); e != nil {
			t.Fatal(e)
		}
		var raw struct {
			Seq  uint64 `json:"input_seq"`
			Text string `json:"payload_b64"`
		}
		if json.Unmarshal(owner.Bytes(), &raw) != nil || raw.Seq != seq {
			t.Fatal("sequence assignment corrupted encoding")
		}
		decoded, e := base64.StdEncoding.DecodeString(raw.Text)
		if e != nil || string(decoded) != text {
			t.Fatal("text bytes changed")
		}
		if e = owner.AssignSequence(1); e == nil {
			t.Fatal("second assignment allowed")
		}
		if strings.Contains(fmt.Sprintf("%v %#v %q", owner, owner, owner), "public") {
			t.Fatal("format exposed input")
		}
		budget.Close()
		owner.Release()
		owner.Release()
		if budget.Used() != 0 {
			t.Fatal("closed final owner leaked budget")
		}
	}
}

func TestOutgoingInputRejectsInvalidOrUnfundedTextBeforeAllocatingOwner(t *testing.T) {
	for _, text := range []string{"", string([]byte{255}), strings.Repeat("x", 65537)} {
		b := new(ViewBudget)
		if _, e := NewTextInput(1, [16]byte{1}, text, b); e == nil || b.Used() != 0 {
			t.Fatal("invalid text retained input memory")
		}
	}
	b := new(ViewBudget)
	b.Close()
	if _, e := NewTextInput(1, [16]byte{1}, "public", b); e == nil || b.Used() != 0 {
		t.Fatal("closed budget admitted an input")
	}
}
