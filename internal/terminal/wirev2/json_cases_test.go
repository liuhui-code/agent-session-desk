package wirev2_test

import (
	"fmt"
	"strings"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type jsonCase struct {
	name   string
	kind   wirev2.Kind
	data   []byte
	reason string
}

func jsonCases() []jsonCase {
	object := func(parts int) string {
		var p []string
		for i := 0; i < parts; i++ {
			p = append(p, fmt.Sprintf(`"k%d":0`, i))
		}
		return `{` + strings.Join(p, ",") + `}`
	}
	array := func(item string, count int) string {
		return `[` + strings.TrimSuffix(strings.Repeat(item+",", count), ",") + `]`
	}
	rows := func(count, runs int) string { return array(`{"runs":`+array(`{}`, runs)+`}`, count) }
	value := func(name, data, reason string) jsonCase { return jsonCase{name, wirev2.View, []byte(data), reason} }
	return []jsonCase{
		value("empty-envelope", `{}`, ""),
		value("unicode-and-controls", `{"x":"中é🙂e\u0301\u0000\b\f\n\r\t\/\\\""}`, ""),
		value("surrogate-pair", `{"x":"\uD83D\uDE42"}`, ""),
		value("scalar-grammar", `{"x":[true,false,null,-0,1.25,-3e+12,1e99999]}`, ""),
		value("depth-16", strings.Repeat(`{"x":`, 16)+`0`+strings.Repeat(`}`, 16), ""),
		value("depth-17", strings.Repeat(`{"x":`, 17)+`0`+strings.Repeat(`}`, 17), "depth-limit"),
		value("fields-64", object(64), ""),
		value("fields-65", object(65), "field-limit"),
		value("key-64", `{"`+strings.Repeat("x", 64)+`":0}`, ""),
		value("key-65", `{"`+strings.Repeat("x", 65)+`":0}`, "field-limit"),
		value("duplicate-binding", `{"binding":1,"binding":2}`, "duplicate-key"),
		value("escaped-key", `{"binding":1,"b\u0069nding":2}`, "invalid-key"),
		value("uppercase-alias", `{"Binding":1}`, "invalid-key"),
		value("empty-key", `{"":1}`, "invalid-key"),
		value("rows-200", `{"rows_v2":`+rows(200, 1)+`}`, ""),
		value("rows-201", `{"rows_v2":`+rows(201, 1)+`}`, "collection-limit"),
		value("runs-500", `{"rows_v2":[{"runs":`+array(`{}`, 500)+`}]}`, ""),
		value("runs-501", `{"rows_v2":[{"runs":`+array(`{}`, 501)+`}]}`, "collection-limit"),
		value("runs-total-100000", `{"rows_v2":`+rows(200, 500)+`}`, ""),
		value("runs-total-over", `{"rows_v2":`+rows(200, 500)+`,"runs":[{}]}`, "collection-limit"),
		value("delta-row", `{"changes":[{"row":0,"runs":[{"text":"界","width":2,"fg":"default","bg":"default","flags":0,"link":"file:///C:/owned/a.md","ul":3,"ulc":"idx:4"}]}]}`, ""),
		value("combined-row-cap", `{"rows_v2":`+rows(200, 0)+`,"changes":[{}]}`, "collection-limit"),
		value("row-shape", `{"rows_v2":[0]}`, "collection-shape"),
		value("run-shape", `{"rows_v2":[{"runs":[null]}]}`, "collection-shape"),
		value("runs-null", `{"rows_v2":[{"runs":null}]}`, "collection-shape"),
		value("unknown-row-field", `{"rows_v2":[{"row":1}]}`, "unknown-field"),
		value("unknown-run-field", `{"rows_v2":[{"runs":[{"secret":0}]}]}`, "unknown-field"),
		value("object-expansion", `{"x":`+array(`{}`, 160000)+`}`, "budget-limit"),
		value("dense-under-wire-conservative-refusal", `{"rows_v2":`+array(`{"runs":`+array(`{"text":"x","fg":"default","bg":"default","flags":0,"width":1}`, 160)+`}`, 200)+`}`, "budget-limit"),
		value("missing-pair", `{"x":"\uD800"}`, "invalid-json"),
		value("wrong-pair", `{"x":"\uD800\u0041"}`, "invalid-json"),
		value("low-surrogate", `{"x":"\uDC00"}`, "invalid-json"),
		value("bad-hex", `{"x":"\u12Z4"}`, "invalid-json"),
		value("raw-control", "{\"x\":\"\x1b\"}", "invalid-json"),
		value("leading-zero", `{"x":01}`, "invalid-json"),
		value("bad-fraction", `{"x":1.}`, "invalid-json"),
		value("bad-exponent", `{"x":1e+}`, "invalid-json"),
		value("trailing-comma", `{"x":[1,]}`, "invalid-json"),
		value("second-document", `{} {}`, "invalid-json"),
		value("array-root", `[]`, "invalid-json"),
		value("incomplete", `{"x":"private_owned_marker`, "invalid-json"),
		{"invalid-utf8", wirev2.View, []byte{'{', '"', 'x', '"', ':', '"', 255, '"', '}'}, "invalid-utf8"},
		{"control-over-wire", wirev2.Control, []byte(strings.Repeat(" ", wirev2.MaxControl+1)), "message-limit"},
		{"unknown-kind", wirev2.Kind(255), []byte(`{}`), "message-limit"},
	}
}
