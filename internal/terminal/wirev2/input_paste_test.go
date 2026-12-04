package wirev2

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

func TestPasteInputRetainsWholeSourceAndPaysEncodingBeforeNativeNormalization(t *testing.T) {
	for _, text := range []string{"public 界🐈\r\nnext\n\x00\x03", strings.Repeat("P", 65536)} {
		budget := new(ViewBudget)
		body, e := NewPasteInput(9, [16]byte{1}, text, budget)
		if e != nil {
			t.Fatal(e)
		}
		if e = body.AssignSequence(^uint64(0)); e != nil {
			t.Fatal(e)
		}
		var raw struct {
			Operation string `json:"operation"`
			Payload   string `json:"payload_b64"`
		}
		if json.Unmarshal(body.Bytes(), &raw) != nil || raw.Operation != "paste" {
			t.Fatal("paste is not a distinct whole operation")
		}
		data, e := base64.StdEncoding.DecodeString(raw.Payload)
		if e != nil || string(data) != text {
			t.Fatal("source was normalized or split before live pane mode")
		}
		if budget.Used() <= uint64(body.Capacity()) {
			t.Fatal("owner and staging were unpaid")
		}
		body.Release()
		if budget.Used() != 0 {
			t.Fatal("paste owner retained after release")
		}
	}
	for _, text := range []string{"", string([]byte{255}), strings.Repeat("P", 65537)} {
		budget := new(ViewBudget)
		if _, e := NewPasteInput(9, [16]byte{1}, text, budget); e == nil || budget.Used() != 0 {
			t.Fatal("invalid paste retained an owner")
		}
	}
}
