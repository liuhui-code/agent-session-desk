package wirev2_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestTypedViewCopyMetadataRejectsMalformedCoordinatesAndPromptOffsets(t *testing.T) {
	base := editView(smallView(), "copy_mode", true)
	base = editView(base, "status_message", "找🙂")
	cases := []struct {
		name, key string
		value     any
	}{
		{"selection-missing", "selection", map[string]any{"start_row": 0, "start_col": 0, "end_row": 0, "mode": "char"}},
		{"selection-row", "selection", map[string]any{"start_row": 0, "start_col": 0, "end_row": 1, "end_col": 0, "mode": "char"}},
		{"selection-col", "selection", map[string]any{"start_row": 0, "start_col": 0, "end_row": 0, "end_col": 10, "mode": "char"}},
		{"selection-mode", "selection", map[string]any{"start_row": 0, "start_col": 0, "end_row": 0, "end_col": 0, "mode": "other"}},
		{"selection-unknown", "selection", map[string]any{"secret": 0}},
		{"cursor-pair", "copy_cursor", map[string]int{"row": 0}},
		{"cursor-negative", "copy_cursor", map[string]int{"row": -1, "col": 0}},
		{"cursor-overflow", "copy_cursor", map[string]int{"row": 65536, "col": 0}},
		{"cursor-unknown", "copy_cursor", map[string]int{"row": 0, "col": 0, "secret": 0}},
		{"highlight-short", "copy_hl", [][]int{{0, 0, 1}}},
		{"highlight-long", "copy_hl", [][]int{{0, 0, 1, 0, 0}}},
		{"highlight-row", "copy_hl", [][4]int{{1, 0, 1, 0}}},
		{"highlight-col", "copy_hl", [][4]int{{0, 0, 10, 0}}},
		{"highlight-reverse", "copy_hl", [][4]int{{0, 2, 1, 0}}},
		{"highlight-kind", "copy_hl", [][4]int{{0, 0, 1, 4}}},
		{"highlight-count", "copy_hl", make([][4]int, 41)},
		{"prompt-pair", "status_label", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := new(wirev2.ViewBudget)
			v, e := wirev2.DecodeView(editView(base, tc.key, tc.value), viewScope(), b)
			if e == nil || v != nil || b.Used() != 0 {
				t.Fatal("invalid metadata admitted", e)
			}
		})
	}
	for _, pair := range [][2]int{{1, 7}, {3, 4}, {4, 3}, {0, 8}, {-1, 7}} {
		t.Run("prompt-byte-boundary", func(t *testing.T) {
			data := editView(editView(base, "status_label", pair[0]), "status_cursor", pair[1])
			b := new(wirev2.ViewBudget)
			if v, e := wirev2.DecodeView(data, viewScope(), b); e == nil || v != nil || b.Used() != 0 {
				t.Fatal("invalid UTF-8 prompt offset admitted")
			}
		})
	}
}

func TestTypedViewLinkOverflowPreservesEarlierTargetsAndExplicitIdentity(t *testing.T) {
	link := "file:///" + strings.Repeat("x", 4096-len("file:///"))
	target, _ := json.Marshal(link)
	run := `{"text":"a.md","fg":"default","bg":"default","flags":0,"width":4,"link":` + string(target) + `}`
	data := viewJSON(1, 100, `[{"runs":[`+strings.TrimSuffix(strings.Repeat(run+",", 17), ",")+`]}]`)
	b := new(wirev2.ViewBudget)
	v, e := wirev2.DecodeView(data, viewScope(), b)
	if e != nil {
		t.Fatal(e)
	}
	defer v.Release()
	for i, r := range v.Rows()[0].Runs {
		want := link
		if i == 16 {
			want = ""
		}
		if !r.HasLink || r.Link != want {
			t.Fatal("overflow corrupted prior target or enabled label fallback", i)
		}
	}
}

func TestTypedViewWireLimitAndUnicodeBackendSessionKey(t *testing.T) {
	b := new(wirev2.ViewBudget)
	data := denseView()
	padded := append(data, []byte(strings.Repeat(" ", wirev2.MaxView-len(data)))...)
	v, e := wirev2.DecodeView(padded, viewScope(), b)
	if e != nil {
		t.Fatal("exact encoded limit refused", e)
	}
	v.Release()
	if v, e := wirev2.DecodeView(append(padded, ' '), viewScope(), b); e == nil || v != nil || b.Used() != 0 {
		t.Fatal("typed path bypassed encoded length")
	}
	scope := viewScope()
	scope.Session = "owned-界"
	data = editView(smallView(), "session_name", scope.Session)
	v, e = wirev2.DecodeView(data, scope, b)
	if e != nil || v.Header().Scope.Session != scope.Session {
		t.Fatal("Unicode backend key changed", e)
	}
	v.Release()
	data = []byte(strings.Replace(string(data), "owned-界", `owned-\u754c`, 1))
	if v, e := wirev2.DecodeView(data, scope, b); e == nil || v != nil {
		t.Fatal("escaped identity alias admitted")
	}
}
