package wirev2

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

func TestNamedInputHasStrictFiniteGrammarAndUsesSharedBudget(t *testing.T) {
	for _, single := range []bool{false, true} {
		for _, name := range []string{"BTab", "Enter", "C-S-c", "C-Space", "M-Escape", "C-M-S-Left", "C-/", "S--", "F12"} {
			b := new(ViewBudget)
			i, e := NewKeyInput(3, [16]byte{1}, name, single, b)
			if e != nil {
				t.Fatal(name, e)
			}
			if e = i.AssignSequence(^uint64(0)); e != nil {
				t.Fatal(e)
			}
			var q struct {
				Operation string `json:"operation"`
				Payload   string `json:"payload_b64"`
				Seq       uint64 `json:"input_seq"`
			}
			if json.Unmarshal(i.Bytes(), &q) != nil {
				t.Fatal("invalid named encoding")
			}
			operation := "keys"
			if single {
				operation = "key"
			}
			data, e := base64.StdEncoding.DecodeString(q.Payload)
			if e != nil || string(data) != name || q.Operation != operation || q.Seq != ^uint64(0) {
				t.Fatal("named encoding changed")
			}
			if b.Used() <= uint64(i.Capacity()) {
				t.Fatal("named staging and owner not prepaid")
			}
			i.Release()
			if b.Used() != 0 {
				t.Fatal("named owner not retired")
			}
		}
	}
	for _, name := range []string{"", "Enter\nkill-server", "Enter Tab", "F13", "C-C-c", "M-C-c", "S-M-c", "界", "C-", strings.Repeat("x", 65)} {
		b := new(ViewBudget)
		if _, e := NewKeyInput(3, [16]byte{1}, name, false, b); e == nil || b.Used() != 0 {
			t.Fatal("invalid name retained data", name)
		}
	}
}
