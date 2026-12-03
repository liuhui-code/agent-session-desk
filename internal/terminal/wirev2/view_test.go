package wirev2_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"unsafe"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func viewScope() wirev2.ViewScope {
	return wirev2.ViewScope{Binding: [16]byte{1}, BackendEpoch: [16]byte{2}, PaneEpoch: [16]byte{3}, Session: "owned", PaneID: 0}
}

func TestTypedViewPreservesNativeUnsetCursorWithoutOverridingHost(t *testing.T) {
	for _, shape := range []int{0, 1, 2, 3, 4, 5, 6, 255} {
		budget := new(wirev2.ViewBudget)
		v, err := wirev2.DecodeView(editView(smallView(), "cursor_shape", shape), viewScope(), budget)
		if err != nil {
			t.Fatalf("valid native cursor shape %d rejected: %v", shape, err)
		}
		if int(v.Header().Cursor.Shape) != shape {
			t.Fatal("native unset cursor normalized into an override")
		}
		v.Release()
		if budget.Used() != 0 {
			t.Fatal("cursor owner retained")
		}
	}
	for _, shape := range []int{7, 254, 256} {
		budget := new(wirev2.ViewBudget)
		if v, err := wirev2.DecodeView(editView(smallView(), "cursor_shape", shape), viewScope(), budget); err == nil || v != nil || budget.Used() != 0 {
			t.Fatal("unknown cursor shape accepted")
		}
	}
}
func viewJSON(rows, cols int, collection string) []byte {
	s := viewScope()
	return []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint","binding":"%x","backend_epoch":"%x","pane_epoch":"%x","session_name":"owned","pane_id":0,"view_epoch":1,"seq":1,"base_seq":0,"cols":%d,"rows":%d,"cursor_row":0,"cursor_col":0,"hide_cursor":false,"cursor_shape":0,"alternate_screen":false,"wants_mouse":false,"copy_mode":false,"scroll_offset":0,"rows_v2":%s}`, s.Binding, s.BackendEpoch, s.PaneEpoch, cols, rows, collection))
}
func denseView() []byte {
	run := `{"text":"x","fg":"default","bg":"default","flags":0,"width":1}`
	row := `{"runs":[` + strings.TrimSuffix(strings.Repeat(run+",", 160), ",") + `]}`
	return viewJSON(200, 500, `[`+strings.TrimSuffix(strings.Repeat(row+",", 200), ",")+`]`)
}
func TestTypedViewDenseUnderWireRetainsExactRows(t *testing.T) {
	data := denseView()
	if len(data) > wirev2.MaxView {
		t.Fatal("fixture exceeds wire limit", len(data))
	}
	budget := new(wirev2.ViewBudget)
	v, err := wirev2.DecodeView(data, viewScope(), budget)
	if err != nil {
		t.Fatalf("valid dense view (%d bytes) rejected: %v", len(data), err)
	}
	if v == nil || len(v.Rows()) != 200 || len(v.Rows()[199].Runs) != 160 || v.Rows()[199].Runs[159].Text != "x" {
		t.Fatal("typed content changed")
	}
	v.Release()
}

func TestTypedViewLinkBudgetAndEscapedTargets(t *testing.T) {
	link := `file:///` + strings.Repeat("a", 4096-len("file:///"))
	encoded, _ := json.Marshal(link)
	encoded = []byte(strings.Replace(string(encoded), "a", `\u0061`, 1))
	run := `{"text":"x","fg":"default","bg":"default","flags":0,"width":1,"link":` + string(encoded) + `}`
	data := viewJSON(1, 20, `[{"runs":[`+strings.TrimSuffix(strings.Repeat(run+",", 16), ",")+`]}]`)
	b := new(wirev2.ViewBudget)
	v, e := wirev2.DecodeView(data, viewScope(), b)
	if e != nil {
		t.Fatal(e)
	}
	defer v.Release()
	for _, r := range v.Rows()[0].Runs {
		if !r.HasLink || r.Link != link {
			t.Fatal("explicit target lost")
		}
	}
}

func editView(data []byte, key string, value any) []byte {
	var root map[string]json.RawMessage
	if e := json.Unmarshal(data, &root); e != nil {
		panic(e)
	}
	if value == nil {
		delete(root, key)
	} else {
		root[key], _ = json.Marshal(value)
	}
	result, e := json.Marshal(root)
	if e != nil {
		panic(e)
	}
	return result
}
func smallView() []byte {
	return viewJSON(1, 10, `[{"runs":[{"text":"界🙂e\u0301","fg":"idx:255","bg":"rgb:1,2,3","flags":255,"width":5,"link":"file:///C:/owned/a.md","ul":3,"ulc":"rgb:4,5,6"}]}]`)
}

func TestTypedViewUnicodeDecorationAndImmutableStorage(t *testing.T) {
	data := editView(smallView(), "copy_mode", true)
	data = editView(data, "cursor_col", 10)
	data = editView(data, "selection", map[string]any{"start_row": 0, "start_col": 0, "end_row": 0, "end_col": 4, "mode": "char"})
	data = editView(data, "copy_cursor", map[string]int{"row": 2, "col": 100}) // stale resize caret
	data = editView(data, "copy_hl", [][4]int{{0, 0, 4, 3}})
	data = editView(data, "status_message", "找🙂")
	data = editView(data, "status_label", 3)
	data = editView(data, "status_cursor", 7)
	b := new(wirev2.ViewBudget)
	v, e := wirev2.DecodeView(data, viewScope(), b)
	if e != nil {
		t.Fatal(e)
	}
	defer v.Release()
	for i := range data {
		data[i] = 'x'
	} // decoder owns its retained strings
	h := v.Header()
	r := v.Rows()[0].Runs[0]
	if r.Text != "界🙂é" || r.Foreground != 1<<24|255 || r.Background != 2<<24|0x010203 || r.UnderlineColor != 2<<24|0x040506 || r.Underline != 3 || r.Flags != 255 || !r.HasLink || r.Link != "file:///C:/owned/a.md" {
		t.Fatal("run semantics", r)
	}
	if h.Cursor.Col != 10 || !h.HasSelection || h.Selection.EndCol != 4 || h.HasCopyCursor || !h.HasPrompt || h.Status != "找🙂" || h.StatusLabel != 3 || h.StatusCursor != 7 || len(v.Highlights()) != 1 || v.Highlights()[0].Kind != 3 {
		t.Fatal("metadata semantics", h)
	}
}

func TestTypedViewActualCapacityOldAndNewOwners(t *testing.T) {
	data := denseView()
	b := new(wirev2.ViewBudget)
	old, e := wirev2.DecodeView(data, viewScope(), b)
	if e != nil {
		t.Fatal(e)
	}
	want := uint64(len(data)) + uint64(unsafe.Sizeof(wirev2.DecodedView{})) + 200*uint64(unsafe.Sizeof(wirev2.ViewRow{})) + 32000*uint64(unsafe.Sizeof(wirev2.ViewRun{}))
	if b.Used() != want {
		t.Fatalf("capacity charge %d want %d", b.Used(), want)
	}
	newer, e := wirev2.DecodeView(data, viewScope(), b)
	if e != nil {
		t.Fatal("old+new owners rejected", e)
	}
	if b.Used() != 2*want {
		t.Fatal("old+new not both charged")
	}
	third, e := wirev2.DecodeView(data, viewScope(), b)
	if e == nil || third != nil || b.Used() != 2*want {
		t.Fatal("third owner bypassed budget", e, b.Used())
	}
	if !old.Retain() {
		t.Fatal("cannot retain")
	}
	old.Release()
	if b.Used() != 2*want {
		t.Fatal("early capacity return")
	}
	old.Release()
	old.Release()
	if old.Retain() || b.Used() != want {
		t.Fatal("released owner reopened")
	}
	b.Close()
	if v, e := wirev2.DecodeView(data, viewScope(), b); e == nil || v != nil || b.Used() != want {
		t.Fatal("closed budget reopened")
	}
	newer.Release()
	if b.Used() != 0 {
		t.Fatal("capacity leak", b.Used())
	}
	t.Logf("wire=%d run-size=%d row-size=%d one-owner=%d two-owners=%d", len(data), unsafe.Sizeof(wirev2.ViewRun{}), unsafe.Sizeof(wirev2.ViewRow{}), want, 2*want)
}

func TestTypedViewConcurrentLeasesAndReferenceLifetime(t *testing.T) {
	b := new(wirev2.ViewBudget)
	data := smallView()
	v, e := wirev2.DecodeView(data, viewScope(), b)
	if e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 30 {
				if !v.Retain() {
					t.Error("live reference refused")
					return
				}
				if v.Rows()[0].Runs[0].Text != "界🙂é" {
					t.Error("data changed")
				}
				v.Release()
				x, e := wirev2.DecodeView(data, viewScope(), b)
				if e != nil {
					t.Error(e)
					return
				}
				x.Release()
			}
		})
	}
	wg.Wait()
	v.Release()
	if b.Used() != 0 {
		t.Fatal("lease leak")
	}
}

func TestTypedViewRejectsSchemaBeforeRetainedAllocation(t *testing.T) {
	base := smallView()
	cases := []struct {
		name, key string
		value     any
	}{
		{"missing", "schema", nil}, {"schema", "schema", 2}, {"unknown", "secret", true},
		{"wrong-kind", "type", "arbitrary"}, {"binding", "binding", strings.Repeat("a", 32)},
		{"epoch", "backend_epoch", strings.Repeat("0", 32)}, {"pane", "pane_id", 1}, {"session", "session_name", "other"},
		{"negative", "cols", -1}, {"float", "cols", 10.0 / 3}, {"overflow", "seq", json.Number("18446744073709551616")},
		{"zero-epoch", "view_epoch", 0}, {"checkpoint-base", "base_seq", 1}, {"cols", "cols", 501}, {"rows", "rows", 0},
		{"cursor", "cursor_row", 1}, {"wrap-over", "cursor_col", 11}, {"shape", "cursor_shape", 7}, {"bool", "hide_cursor", 1},
		{"missing-rows", "rows_v2", nil}, {"row-count", "rows_v2", []any{}}, {"conflict", "changes", []any{}},
		{"status-control", "status_message", "a\nb"}, {"status-type", "status_message", 1},
		{"selection-live", "selection", map[string]any{}}, {"copy-cursor-live", "copy_cursor", map[string]any{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := new(wirev2.ViewBudget)
			v, e := wirev2.DecodeView(editView(base, tc.key, tc.value), viewScope(), b)
			if e == nil || v != nil || b.Used() != 0 {
				t.Fatal("invalid view retained", e, b.Used())
			}
			if strings.Contains(fmt.Sprintf("%+v", e), "file:///") {
				t.Fatal("error leaked body")
			}
		})
	}
	for _, row := range []string{
		`{"runs":[{}]}`, `{"runs":[{"text":"x","fg":"default","bg":"default","flags":0,"width":0}]}`,
		`{"runs":[{"text":"\u001b","fg":"default","bg":"default","flags":0,"width":1}]}`,
		`{"runs":[{"text":"x","fg":"idx:256","bg":"default","flags":0,"width":1}]}`,
		`{"runs":[{"text":"x","fg":"default","bg":"rgb:1,2,3,4","flags":0,"width":1}]}`,
		`{"runs":[{"text":"x","fg":"default","bg":"default","flags":256,"width":1}]}`,
		`{"runs":[{"text":"x","fg":"default","bg":"default","flags":0,"width":11}]}`,
		`{"runs":[{"text":"x","fg":"default","bg":"default","flags":0,"width":1,"link":7}]}`,
	} {
		t.Run(row, func(t *testing.T) {
			b := new(wirev2.ViewBudget)
			v, e := wirev2.DecodeView(viewJSON(1, 10, "["+row+"]"), viewScope(), b)
			if e == nil || v != nil || b.Used() != 0 {
				t.Fatal("invalid run retained", e)
			}
		})
	}
}

func TestTypedViewExplicitInvalidLinksNeverBecomeLabelTargets(t *testing.T) {
	for _, link := range []string{"a\nb", strings.Repeat("a", 4097), ""} {
		encoded, _ := json.Marshal(link)
		data := viewJSON(1, 10, `[{"runs":[{"text":"a.md","fg":"default","bg":"default","flags":0,"width":4,"link":`+string(encoded)+`}]}]`)
		b := new(wirev2.ViewBudget)
		v, e := wirev2.DecodeView(data, viewScope(), b)
		if e != nil {
			t.Fatal(e)
		}
		r := v.Rows()[0].Runs[0]
		if !r.HasLink || r.Link != "" {
			t.Fatal("invalid explicit metadata became implicit", r)
		}
		v.Release()
	}
}

func TestTypedViewDeltaValidatesRowsAndFullMetadata(t *testing.T) {
	base := editView(viewJSON(2, 10, `[]`), "type", "delta")
	base = editView(base, "rows_v2", nil)
	base = editView(base, "seq", 2)
	base = editView(base, "base_seq", 1)
	run := json.RawMessage(`{"text":"x","fg":"default","bg":"default","flags":0,"width":1}`)
	valid := editView(base, "changes", []any{map[string]any{"row": 1, "runs": []any{run}}})
	b := new(wirev2.ViewBudget)
	v, e := wirev2.DecodeView(valid, viewScope(), b)
	if e != nil {
		t.Fatal(e)
	}
	if !v.Header().Delta || v.Header().BaseSeq != 1 || v.Rows()[0].Index != 1 {
		t.Fatal("delta changed")
	}
	v.Release()
	for _, changes := range []any{[]any{map[string]any{"runs": []any{}}}, []any{map[string]any{"row": 2, "runs": []any{}}}, []any{map[string]any{"row": 1, "runs": []any{}}, map[string]any{"row": 1, "runs": []any{}}}} {
		if v, e := wirev2.DecodeView(editView(base, "changes", changes), viewScope(), b); e == nil || v != nil {
			t.Fatal("bad delta admitted")
		}
	}
	data := editView(valid, "base_seq", 2)
	if v, e := wirev2.DecodeView(data, viewScope(), b); e == nil || v != nil {
		t.Fatal("invalid base admitted")
	}
}

func FuzzTypedViewSchemaNeverPanics(f *testing.F) {
	f.Add(smallView())
	f.Add(denseView())
	f.Add([]byte(`{}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		b := new(wirev2.ViewBudget)
		v, e := wirev2.DecodeView(data, viewScope(), b)
		if e == nil {
			v.Release()
		}
		if b.Used() != 0 {
			t.Fatal("failed or released decode retained capacity")
		}
	})
}

func TestTypedViewRefusalDoesNotAllocateRetainedLayout(t *testing.T) {
	data := denseView()
	b := new(wirev2.ViewBudget)
	b.Close()
	allocs := testing.AllocsPerRun(3, func() {
		v, e := wirev2.DecodeView(data, viewScope(), b)
		if e == nil || v != nil {
			panic("closed budget admitted owner")
		}
	})
	// Only the structural Error may allocate. The plan is stack-bounded, and
	// no raw string, rows, runs or escape arena may precede admission.
	if allocs > 1 {
		t.Fatalf("pre-admission allocated typed storage: %g allocations", allocs)
	}
	t.Logf("closed-budget dense decode allocations=%g", allocs)
}

func BenchmarkTypedView(b *testing.B) {
	for _, tc := range []struct {
		name string
		data []byte
	}{{"small", smallView()}, {"dense", denseView()}} {
		b.Run(tc.name, func(b *testing.B) {
			budget := new(wirev2.ViewBudget)
			b.ReportAllocs()
			b.SetBytes(int64(len(tc.data)))
			for b.Loop() {
				v, e := wirev2.DecodeView(tc.data, viewScope(), budget)
				if e != nil {
					b.Fatal(e)
				}
				v.Release()
			}
		})
	}
}
