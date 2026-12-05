package wirev2_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"unsafe"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func deltaView(data []byte, seq, base uint64, changes string) []byte {
	data = editView(data, "type", "delta")
	data = editView(data, "seq", seq)
	data = editView(data, "base_seq", base)
	data = editView(data, "rows_v2", nil)
	return editView(data, "changes", json.RawMessage(changes))
}

func TestLineDeltaRejectsWrongBaselineWithoutChangingOwners(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func([]byte) []byte
	}{
		{"gap", func(d []byte) []byte { return editView(d, "base_seq", 2) }},
		{"epoch", func(d []byte) []byte { return editView(d, "view_epoch", 2) }},
		{"resize", func(d []byte) []byte { return editView(d, "cols", 11) }},
		{"alternate", func(d []byte) []byte { return editView(d, "alternate_screen", true) }},
		{"copy", func(d []byte) []byte { return editView(d, "copy_mode", true) }},
		{"origin", func(d []byte) []byte { return editView(d, "scroll_offset", 1) }},
		{"checkpoint", func(d []byte) []byte { return editView(smallView(), "seq", 3) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := new(wirev2.ViewBudget)
			base, err := wirev2.DecodeView(smallView(), viewScope(), b)
			if err != nil {
				t.Fatal(err)
			}
			d, err := wirev2.DecodeView(tc.edit(deltaView(smallView(), 3, 1, `[]`)), viewScope(), b)
			if err != nil {
				t.Fatal(err)
			}
			before := b.Used()
			out, err := wirev2.ApplyLineDelta(base, d)
			if err == nil || out != nil || b.Used() != before || base.Header().Seq != 1 || base.Rows()[0].Runs[0].Text != "界🙂e\u0301" {
				t.Fatal("bad delta changed baseline or leaked ownership", err)
			}
			d.Release()
			base.Release()
			if b.Used() != 0 {
				t.Fatal("owners retained")
			}
		})
	}
}

func TestLineDeltaHasNoRetainedAncestorChain(t *testing.T) {
	b := new(wirev2.ViewBudget)
	base, err := wirev2.DecodeView(smallView(), viewScope(), b)
	if err != nil {
		t.Fatal(err)
	}
	var steady uint64
	for seq := uint64(2); seq <= 1002; seq++ {
		d, err := wirev2.DecodeView(deltaView(smallView(), seq, seq-1, `[]`), viewScope(), b)
		if err != nil {
			t.Fatal(err)
		}
		next, err := wirev2.ApplyLineDelta(base, d)
		if err != nil {
			t.Fatal(err)
		}
		d.Release()
		base.Release()
		base = next
		if seq == 100 {
			steady = b.Used()
		}
		if seq > 100 && b.Used() > steady+16 {
			t.Fatal("ancestor storage accumulates", seq, b.Used(), steady)
		}
	}
	base.Release()
	if b.Used() != 0 {
		t.Fatal("assembled storage not retired")
	}
}

func TestLineDeltaCombinedImageStillEnforcesWireAndLinkLimits(t *testing.T) {
	for _, links := range []bool{false, true} {
		t.Run(fmt.Sprint("links=", links), func(t *testing.T) {
			b := new(wirev2.ViewBudget)
			var row string
			if links {
				link := "file:///" + strings.Repeat("a", 4096-8)
				run := fmt.Sprintf(`{"text":"x","fg":"default","bg":"default","flags":0,"width":1,"link":%q}`, link)
				row = `{"runs":[` + strings.TrimSuffix(strings.Repeat(run+",", 16), ",") + `]}`
			} else {
				row = fmt.Sprintf(`{"runs":[{"text":%q,"fg":"default","bg":"default","flags":0,"width":1}]}`, strings.Repeat("x", 1100*1024))
			}
			data := viewJSON(2, 20, `[`+row+`,{"runs":[]}]`)
			base, err := wirev2.DecodeView(data, viewScope(), b)
			if err != nil {
				t.Fatal(err)
			}
			change := `[{"row":1,` + strings.TrimPrefix(row, "{") + `]`
			d, err := wirev2.DecodeView(deltaView(data, 2, 1, change), viewScope(), b)
			if err != nil {
				t.Fatal(err)
			}
			before := b.Used()
			out, err := wirev2.ApplyLineDelta(base, d)
			if err == nil || out != nil || b.Used() != before || len(base.Rows()[1].Runs) != 0 {
				t.Fatal("combined limits or rollback failed", err)
			}
			d.Release()
			base.Release()
			if b.Used() != 0 {
				t.Fatal("failed image retained")
			}
		})
	}
}

func TestLineDeltaAssemblyThroughFundedRecordDecoder(t *testing.T) {
	b := new(wirev2.ViewBudget)
	d := wirev2.NewViewDecoder(viewScope(), b)
	var wire bytes.Buffer
	first := smallView()
	second := deltaView(first, 2, 1, `[]`)
	for i, data := range [][]byte{first, second} {
		if err := wirev2.WriteRecord(&wire, wirev2.Record{Kind: wirev2.View, Flags: wirev2.First | wirev2.Last, ID: uint64(i + 1), Total: uint32(len(data)), Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	_, base, err := d.Next(&wire)
	if err != nil {
		t.Fatal(err)
	}
	_, change, err := d.Next(&wire)
	if err != nil {
		t.Fatal(err)
	}
	next, err := wirev2.ApplyLineDelta(base, change)
	if err != nil {
		t.Fatal(err)
	}
	base.Release()
	change.Release()
	d.Close()
	if next.Header().Seq != 2 || next.Header().Delta || next.Rows()[0].Runs[0].Link != "file:///C:/owned/a.md" {
		t.Fatal("framed image changed")
	}
	next.Release()
	if b.Used() != 0 {
		t.Fatal("framing/assembly owner retained")
	}
}

func TestLineDeltaCannotReactivatePreviouslyMaskedExplicitTarget(t *testing.T) {
	b := new(wirev2.ViewBudget)
	link := "file:///" + strings.Repeat("a", 4096-8)
	run := fmt.Sprintf(`{"text":"x","fg":"default","bg":"default","flags":0,"width":1,"link":%q}`, link)
	row := `{"runs":[` + strings.TrimSuffix(strings.Repeat(run+",", 16), ",") + `]}`
	data := viewJSON(2, 20, `[`+row+`,`+row+`]`)
	base, err := wirev2.DecodeView(data, viewScope(), b)
	if err != nil {
		t.Fatal(err)
	}
	if !base.Rows()[1].Runs[0].HasLink || base.Rows()[1].Runs[0].Link != "" {
		t.Fatal("mask control failed")
	}
	d, err := wirev2.DecodeView(deltaView(data, 2, 1, `[{"row":0,"runs":[]}]`), viewScope(), b)
	if err != nil {
		t.Fatal(err)
	}
	next, err := wirev2.ApplyLineDelta(base, d)
	if err != nil {
		t.Fatal(err)
	}
	base.Release()
	d.Release()
	if !next.Rows()[1].Runs[0].HasLink || next.Rows()[1].Runs[0].Link != "" {
		t.Fatal("unchanged masked target became clickable")
	}
	next.Release()
	if b.Used() != 0 {
		t.Fatal("owners retained")
	}
}

func TestLineDeltaCapacityAndEndedOwnerPreserveBaseline(t *testing.T) {
	for _, free := range []uint64{1, 64 * 1024} {
		t.Run(fmt.Sprint(free), func(t *testing.T) {
			b := new(wirev2.ViewBudget)
			row := fmt.Sprintf(`[{"runs":[{"text":%q,"fg":"default","bg":"default","flags":0,"width":1}]}]`, strings.Repeat("x", 128*1024))
			data := viewJSON(1, 10, row)
			base, err := wirev2.DecodeView(data, viewScope(), b)
			if err != nil {
				t.Fatal(err)
			}
			d, err := wirev2.DecodeView(deltaView(data, 2, 1, `[]`), viewScope(), b)
			if err != nil {
				t.Fatal(err)
			}
			pressure := b.Reserve(wirev2.MaxJSONBudget - b.Used() - free - uint64(unsafe.Sizeof(wirev2.ViewLease{})))
			if pressure == nil {
				t.Fatal("pressure control")
			}
			before := b.Used()
			out, err := wirev2.ApplyLineDelta(base, d)
			if err == nil || out != nil || b.Used() != before || base.Header().Seq != 1 {
				t.Fatal("capacity refusal mutated/leaked", err)
			}
			pressure.Release()
			out, err = wirev2.ApplyLineDelta(base, d)
			if err != nil {
				t.Fatal("failure revoked valid baseline", err)
			}
			out.Release()
			d.Release()
			base.Release()
			if out, err := wirev2.ApplyLineDelta(base, d); err == nil || out != nil || b.Used() != 0 {
				t.Fatal("ended owner used")
			}
		})
	}
}

func TestLineDeltaMetadataOnlyClearsPriorDecorations(t *testing.T) {
	b := new(wirev2.ViewBudget)
	data := editView(smallView(), "copy_mode", true)
	data = editView(data, "status_message", "find")
	data = editView(data, "status_label", 1)
	data = editView(data, "status_cursor", 2)
	data = editView(data, "selection", map[string]any{"start_row": 0, "start_col": 0, "end_row": 0, "end_col": 1, "mode": "char"})
	data = editView(data, "copy_cursor", map[string]int{"row": 0, "col": 1})
	data = editView(data, "copy_hl", [][4]int{{0, 0, 1, 0}})
	base, err := wirev2.DecodeView(data, viewScope(), b)
	if err != nil {
		t.Fatal(err)
	}
	change := deltaView(data, 2, 1, `[]`)
	for _, key := range []string{"status_message", "status_label", "status_cursor", "selection", "copy_cursor", "copy_hl"} {
		change = editView(change, key, nil)
	}
	change = editView(change, "cursor_col", 7)
	d, err := wirev2.DecodeView(change, viewScope(), b)
	if err != nil {
		t.Fatal(err)
	}
	next, err := wirev2.ApplyLineDelta(base, d)
	if err != nil {
		t.Fatal(err)
	}
	h := next.Header()
	if h.HasSelection || h.HasPrompt || h.HasCopyCursor || h.Status != "" || len(next.Highlights()) != 0 || h.Cursor.Col != 7 || !base.Header().HasSelection {
		t.Fatal("stale decoration or mutated baseline")
	}
	base.Release()
	d.Release()
	next.Release()
	if b.Used() != 0 {
		t.Fatal("owner retained")
	}
}

func TestLineDeltaFragmentedLargeViewportAndTruncatedSuccessor(t *testing.T) {
	b := new(wirev2.ViewBudget)
	decoder := wirev2.NewViewDecoder(viewScope(), b)
	row := fmt.Sprintf(`{"runs":[{"text":%q,"fg":"default","bg":"default","flags":0,"width":500}]}`, strings.Repeat("x", 500))
	first := viewJSON(200, 500, `[`+strings.TrimSuffix(strings.Repeat(row+",", 200), ",")+`]`)
	change := fmt.Sprintf(`[{"row":199,"runs":[{"text":%q,"fg":"idx:3","bg":"default","flags":0,"width":500}]}]`, strings.Repeat("界", 250))
	second := deltaView(first, 2, 1, change)
	var stream bytes.Buffer
	for i, data := range [][]byte{first, second} {
		for offset := 0; offset < len(data); {
			end := offset + wirev2.MaxRecord - wirev2.HeaderBytes
			if end > len(data) {
				end = len(data)
			}
			var flags uint16
			if offset == 0 {
				flags |= wirev2.First
			}
			if end == len(data) {
				flags |= wirev2.Last
			}
			if err := wirev2.WriteRecord(&stream, wirev2.Record{Kind: wirev2.View, Flags: flags, ID: uint64(i + 1), Offset: uint32(offset), Total: uint32(len(data)), Data: data[offset:end]}); err != nil {
				t.Fatal(err)
			}
			offset = end
		}
	}
	_, base, err := decoder.Next(&stream)
	if err != nil {
		t.Fatal(err)
	}
	_, d, err := decoder.Next(&stream)
	if err != nil {
		t.Fatal(err)
	}
	next, err := wirev2.ApplyLineDelta(base, d)
	if err != nil {
		t.Fatal(err)
	}
	if len(next.Rows()) != 200 || next.Rows()[198].Runs[0].Text != strings.Repeat("x", 500) || next.Rows()[199].Runs[0].Text != strings.Repeat("界", 250) {
		t.Fatal("physical row replacement lost grid")
	}
	t.Logf("synthetic cols=500 rows=200 checkpoint_json=%d delta_json=%d simultaneous_logical_bytes=%d", len(first), len(second), b.Used())
	base.Release()
	d.Release()
	decoder.Close()
	broken := wirev2.NewViewDecoder(viewScope(), b)
	stream.Reset()
	_ = wirev2.WriteRecord(&stream, wirev2.Record{Kind: wirev2.View, Flags: wirev2.First | wirev2.Last, ID: 1, Total: uint32(len(second)), Data: second})
	data := stream.Bytes()
	if _, partial, err := broken.Next(bytes.NewReader(data[:len(data)-1])); err == nil || partial != nil || next.Header().Seq != 2 {
		t.Fatal("half record applied")
	}
	broken.Close()
	next.Release()
	if b.Used() != 0 {
		t.Fatal("record/image storage retained")
	}
}

func TestLineDeltaRejectsForeignScopeOrBudget(t *testing.T) {
	for _, separateBudget := range []bool{false, true} {
		t.Run(fmt.Sprint(separateBudget), func(t *testing.T) {
			b := new(wirev2.ViewBudget)
			other := b
			data := deltaView(smallView(), 2, 1, `[]`)
			scope := viewScope()
			if separateBudget {
				other = new(wirev2.ViewBudget)
			} else {
				scope.Binding[0]++
				data = editView(data, "binding", fmt.Sprintf("%x", scope.Binding))
			}
			base, err := wirev2.DecodeView(smallView(), viewScope(), b)
			if err != nil {
				t.Fatal(err)
			}
			d, err := wirev2.DecodeView(data, scope, other)
			if err != nil {
				t.Fatal(err)
			}
			before, otherBefore := b.Used(), other.Used()
			if out, err := wirev2.ApplyLineDelta(base, d); err == nil || out != nil || b.Used() != before || other.Used() != otherBefore {
				t.Fatal("foreign scope/pool accepted")
			}
			d.Release()
			base.Release()
			if b.Used() != 0 || other.Used() != 0 {
				t.Fatal("foreign owners retained")
			}
		})
	}
}

func TestLineDeltaRowsReplaceByPhysicalIndex(t *testing.T) {
	b := new(wirev2.ViewBudget)
	run := func(text string) string {
		return fmt.Sprintf(`{"runs":[{"text":%q,"fg":"default","bg":"default","flags":0,"width":1}]}`, text)
	}
	data := viewJSON(3, 10, `[`+run("A")+`,`+run("B")+`,`+run("C")+`]`)
	base, err := wirev2.DecodeView(data, viewScope(), b)
	if err != nil {
		t.Fatal(err)
	}
	changes := `[{"row":2,` + strings.TrimPrefix(run("Z"), "{") + `,{"row":0,` + strings.TrimPrefix(run("Y"), "{") + `]`
	d, err := wirev2.DecodeView(deltaView(data, 2, 1, changes), viewScope(), b)
	if err != nil {
		t.Fatal(err)
	}
	next, err := wirev2.ApplyLineDelta(base, d)
	if err != nil {
		t.Fatal(err)
	}
	for i, text := range []string{"Y", "B", "Z"} {
		if next.Rows()[i].Index != uint16(i) || next.Rows()[i].Runs[0].Text != text {
			t.Fatal("row order changed")
		}
	}
	if base.Rows()[0].Runs[0].Text != "A" {
		t.Fatal("baseline mutated")
	}
	base.Release()
	d.Release()
	next.Release()
	if b.Used() != 0 {
		t.Fatal("owners retained")
	}
}

func TestLineDeltaBuildsIndependentCompleteView(t *testing.T) {
	b := new(wirev2.ViewBudget)
	baseData := viewJSON(2, 10, `[{"runs":[{"text":"old","fg":"default","bg":"default","flags":0,"width":3}]},{"runs":[]}]`)
	base, err := wirev2.DecodeView(baseData, viewScope(), b)
	if err != nil {
		t.Fatal(err)
	}
	data := deltaView(baseData, 2, 1, `[{"row":1,"runs":[{"text":"界🙂","fg":"idx:2","bg":"default","flags":1,"width":4,"link":"file:///C:/owned/new.md"}]}]`)
	data = editView(data, "status_message", "新状态")
	delta, err := wirev2.DecodeView(data, viewScope(), b)
	if err != nil {
		t.Fatal(err)
	}
	next, err := wirev2.ApplyLineDelta(base, delta)
	if err != nil {
		t.Fatal(err)
	}
	base.Release()
	delta.Release()
	defer next.Release()
	h := next.Header()
	if h.Delta || h.BaseSeq != 0 || h.Seq != 2 || h.Status != "新状态" || len(next.Rows()) != 2 || next.Rows()[0].Runs[0].Text != "old" || next.Rows()[1].Runs[0].Link != "file:///C:/owned/new.md" || next.Rows()[1].Runs[0].Text != "界🙂" {
		t.Fatal("delta did not create a complete independent image", h)
	}
}
