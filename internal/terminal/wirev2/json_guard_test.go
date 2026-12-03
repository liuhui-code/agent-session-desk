package wirev2_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestJSONPreflightRejectsValidButOverdeepJSON(t *testing.T) {
	value := []byte(strings.Repeat(`{"x":`, 17) + `0` + strings.Repeat(`}`, 17))
	if !json.Valid(value) {
		t.Fatal("fixture must be syntactically valid JSON")
	}
	if _, err := wirev2.InspectJSON(wirev2.View, value); err == nil {
		t.Fatal("valid JSON bypassed the fixed depth budget before typed allocation")
	}
}

func TestJSONPreflightMatrixAndAllocationBounds(t *testing.T) {
	for _, tc := range jsonCases() {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "dense-under-wire-conservative-refusal" && len(tc.data) >= wirev2.MaxView {
				t.Fatal("dense admission frontier must fit the encoded wire limit")
			}
			usage, err := wirev2.InspectJSON(tc.kind, tc.data)
			if tc.reason == "" {
				if err != nil {
					t.Fatal(err)
				}
				if !json.Valid(tc.data) || usage.BudgetBytes > wirev2.MaxJSONBudget || usage.Depth > wirev2.MaxJSONDepth {
					t.Fatal("invalid acceptance/budget")
				}
				return
			}
			var problem *wirev2.Error
			if !errors.As(err, &problem) || problem.Phase != "json" || problem.Reason != tc.reason || usage != (wirev2.JSONUsage{}) {
				t.Fatalf("reason=%v usage=%+v", err, usage)
			}
		})
	}
	data := []byte(`{"rows_v2":[{"runs":[{"text":"界e\u0301","width":3,"fg":"default","link":"file:///owned/a.md"}]}]}`)
	var result wirev2.JSONUsage
	var err error
	allocations := testing.AllocsPerRun(100, func() { result, err = wirev2.InspectJSON(wirev2.View, data) })
	if err != nil || result.Rows != 1 || result.Runs != 1 || allocations != 0 {
		t.Fatalf("preflight allocation or shape: alloc=%v stats=%+v error=%v", allocations, result, err)
	}
}

func TestJSONDecoderClearsAssembliesAndNeverPublishesPartialOrReusesFailure(t *testing.T) {
	var wire bytes.Buffer
	// Keep both view/action incomplete, then finish malformed control JSON.
	_ = wirev2.WriteRecord(&wire, wirev2.Record{Kind: wirev2.View, ID: 1, Flags: wirev2.First, Total: 4, Data: []byte("{\"")})
	_ = wirev2.WriteRecord(&wire, wirev2.Record{Kind: wirev2.Input, ID: 2, Flags: wirev2.First, Total: 4, Data: []byte("{\"")})
	_ = wirev2.WriteRecord(&wire, wirev2.Record{Kind: wirev2.Control, ID: 3, Flags: wirev2.First | wirev2.Last, Total: 1, Data: []byte("{")})
	_ = wirev2.WriteRecord(&wire, wirev2.Record{Kind: wirev2.Control, ID: 4, Flags: wirev2.First | wirev2.Last, Total: 2, Data: []byte("{}")})
	var decoder wirev2.JSONDecoder
	message, usage, first := decoder.Next(&wire)
	if first == nil || message.Data != nil || usage != (wirev2.JSONUsage{}) {
		t.Fatal("invalid JSON escaped as a message")
	}
	left := wire.Len()
	if _, _, err := decoder.Next(&wire); err != first || wire.Len() != left {
		t.Fatal("failed decoder resumed input")
	}
	var fresh wirev2.JSONDecoder
	m, _, err := fresh.Next(&wire)
	if err != nil || string(m.Data) != "{}" {
		t.Fatal("fixture control not independent", err)
	}
	if _, _, err = fresh.Next(&wire); err != io.EOF {
		t.Fatal(err)
	}
}

func TestJSONDiagnosticsContainStructureOnly(t *testing.T) {
	_, err := wirev2.InspectJSON(wirev2.View, []byte(`{"private_owned_marker":"unterminated`))
	for _, value := range []string{fmt.Sprint(err), fmt.Sprintf("%#v", err), fmt.Sprintf("%+v", err)} {
		if strings.Contains(value, "private_owned_marker") || strings.Contains(value, "unterminated") {
			t.Fatal("JSON diagnostics retained payload")
		}
	}
	encoded, _ := json.Marshal(err)
	if bytes.Contains(encoded, []byte("private_owned_marker")) {
		t.Fatal("structured JSON diagnostics retained payload")
	}
}

func TestJSONIndependentUsageGoldenAndKindLimits(t *testing.T) {
	for _, data := range []string{`{"x":"é🙂é"}`, `{"x":"\u00e9\uD83D\uDE42e\u0301"}`} {
		usage, err := wirev2.InspectJSON(wirev2.View, []byte(data))
		want := wirev2.JSONUsage{Nodes: 2, Objects: 1, Fields: 1, Strings: 1, DecodedBytes: 10, BudgetBytes: 114, Depth: 1}
		if err != nil || usage != want {
			t.Fatalf("independent Unicode byte/cost golden differs: %+v %v", usage, err)
		}
	}
	for _, tc := range []struct {
		kind  wirev2.Kind
		limit int
	}{{wirev2.Control, wirev2.MaxControl}, {wirev2.Input, wirev2.MaxAction}, {wirev2.Event, wirev2.MaxAction}, {wirev2.View, wirev2.MaxView}} {
		data := []byte(`{"x":"` + strings.Repeat("x", tc.limit-8) + `"}`)
		if len(data) != tc.limit {
			t.Fatal("wrong fixture size")
		}
		if _, err := wirev2.InspectJSON(tc.kind, data); err != nil {
			t.Fatal(err)
		}
		if _, err := wirev2.InspectJSON(tc.kind, append(data, ' ')); err == nil {
			t.Fatal("JSON whitespace bypassed encoded total limit")
		}
	}
}

func FuzzJSONPreflight(f *testing.F) {
	for _, tc := range jsonCases() {
		if len(tc.data) < 1024 {
			f.Add(tc.data)
		}
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		usage, err := wirev2.InspectJSON(wirev2.View, data)
		if err == nil && (!json.Valid(data) || usage.BudgetBytes > wirev2.MaxJSONBudget || usage.Depth > wirev2.MaxJSONDepth) {
			t.Fatal("unbounded or invalid JSON accepted")
		}
	})
}
