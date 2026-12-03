package wirev2_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func bindRequest() wirev2.BindRequest {
	return wirev2.BindRequest{RequestID: 1, Features: wirev2.BaseFeatures, Session: "owned", PaneID: 0, Cols: 10, Rows: 1}
}

func TestBindSchemaFailureNeverReturnsPartialRequestOrIdentity(t *testing.T) {
	req, _ := wirev2.EncodeBindRequest(bindRequest())
	ack, _ := wirev2.EncodeBound(boundAck())
	for _, root := range [][]byte{req, ack} {
		for _, tc := range []struct {
			key   string
			value any
		}{
			{"schema", nil}, {"schema", 2}, {"request_id", 0}, {"request_id", -1}, {"pane_id", -0.1}, {"features", "checkpoint-v1"},
			{"features", "bounded-control-v1,event-v1,checkpoint-v1,health-v1"}, {"cols", 0}, {"cols", 501}, {"rows", 201}, {"session_name", ""}, {"session_name", "a\nb"}, {"session_name", strings.Repeat("a", 257)}, {"secret", true},
		} {
			t.Run(fmt.Sprint(len(root), tc.key), func(t *testing.T) {
				data := editView(root, tc.key, tc.value)
				if len(root) == len(req) {
					r, e := wirev2.DecodeBindRequest(data)
					if e == nil || r != (wirev2.BindRequest{}) {
						t.Fatal("invalid request retained partial data")
					}
				} else {
					b, e := wirev2.DecodeBound(data)
					if e == nil || b != (wirev2.Bound{}) {
						t.Fatal("invalid ack retained partial data")
					}
				}
			})
		}
	}
	for _, id := range []string{strings.Repeat("0", 32), strings.Repeat("A", 32), "01"} {
		for _, key := range []string{"binding", "backend_epoch", "pane_epoch"} {
			data := editView(ack, key, id)
			if b, e := wirev2.DecodeBound(data); e == nil || b != (wirev2.Bound{}) {
				t.Fatal("invalid epoch accepted")
			}
		}
	}
}

func TestBindingWrongAckAndLateCallbacksCannotReopen(t *testing.T) {
	ack, _ := wirev2.EncodeBound(boundAck())
	for _, mutate := range []func(*wirev2.Binding){
		func(b *wirev2.Binding) { _ = b.AcceptBound(ack) },
		func(b *wirev2.Binding) { _, _ = b.Begin(); _, _ = b.Begin() },
		func(b *wirev2.Binding) { _, _ = b.Begin(); b.Close() },
		func(b *wirev2.Binding) { _, _ = b.Begin(); _ = b.AcceptBound(editView(ack, "request_id", 2)) },
		func(b *wirev2.Binding) { _, _ = b.Begin(); _ = b.AcceptBound(editView(ack, "cols", 9)) },
		func(b *wirev2.Binding) { _, _ = b.Begin(); _ = b.AcceptInitialView(nil) },
	} {
		b, e := wirev2.NewBinding(bindRequest(), wirev2.BaseFeatures)
		if e != nil {
			t.Fatal(e)
		}
		mutate(b)
		if b.AcceptBound(ack) == nil || b.BaselineReady() {
			t.Fatal("late bound revived failed binding")
		}
		if _, ok := b.ExpectedScope(); ok {
			t.Fatal("failed binding exposed scope")
		}
	}
}

func TestBindingRejectsFirstDeltaWrongGeometryAndOtherBinding(t *testing.T) {
	for _, which := range []string{"delta", "geometry", "scope"} {
		t.Run(which, func(t *testing.T) {
			b, _ := wirev2.NewBinding(bindRequest(), wirev2.BaseFeatures)
			_, _ = b.Begin()
			ack, _ := wirev2.EncodeBound(boundAck())
			if e := b.AcceptBound(ack); e != nil {
				t.Fatal(e)
			}
			scope := viewScope()
			data := smallView()
			switch which {
			case "geometry":
				data = editView(data, "cols", 9)
			case "scope":
				scope.Binding[0] = 9
				data = editView(data, "binding", fmt.Sprintf("%x", scope.Binding))
			case "delta":
				data = editView(data, "type", "delta")
				data = editView(data, "seq", 2)
				data = editView(data, "base_seq", 1)
				data = editView(data, "rows_v2", nil)
				data = editView(data, "changes", []any{})
			}
			budget := new(wirev2.ViewBudget)
			v, e := wirev2.DecodeView(data, scope, budget)
			if e != nil {
				t.Fatal("fixture is not a valid individual view", e)
			}
			if e = b.AcceptInitialView(v); e == nil || b.BaselineReady() {
				t.Fatal("bad initial checkpoint authorized binding")
			}
			v.Release()
			if budget.Used() != 0 {
				t.Fatal("view leaked")
			}
		})
	}
}

func FuzzHandshakeSchemasStayBoundedAndNeverReturnPartialIdentity(f *testing.F) {
	r, _ := wirev2.EncodeBindRequest(bindRequest())
	b, _ := wirev2.EncodeBound(boundAck())
	f.Add(r)
	f.Add(b)
	f.Add([]byte(baseCapability))
	f.Add([]byte(`{}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		if req, e := wirev2.DecodeBindRequest(data); e == nil {
			encoded, e := wirev2.EncodeBindRequest(req)
			if e != nil {
				t.Fatal("decoded request cannot encode")
			}
			again, e := wirev2.DecodeBindRequest(encoded)
			if e != nil || again != req {
				t.Fatal("request round trip changed")
			}
		} else if req != (wirev2.BindRequest{}) {
			t.Fatal("failed request returned partial data")
		}
		if bound, e := wirev2.DecodeBound(data); e == nil {
			encoded, e := wirev2.EncodeBound(bound)
			if e != nil {
				t.Fatal("decoded bound cannot encode")
			}
			again, e := wirev2.DecodeBound(encoded)
			if e != nil || again != bound {
				t.Fatal("bound round trip changed")
			}
		} else if bound != (wirev2.Bound{}) {
			t.Fatal("failed bound returned partial data")
		}
		if features, ok, e := wirev2.ParseCapability(data); e == nil && ok {
			encoded, e := features.Capability()
			if e != nil {
				t.Fatal(e)
			}
			again, ok, e := wirev2.ParseCapability(encoded)
			if e != nil || !ok || again != features {
				t.Fatal("capability round trip changed")
			}
		}
	})
}
func boundAck() wirev2.Bound {
	r := bindRequest()
	return wirev2.Bound{RequestID: r.RequestID, Features: r.Features, Scope: viewScope(), Cols: r.Cols, Rows: r.Rows}
}

func TestBindingUsesAcknowledgedEffectivePaneSize(t *testing.T) {
	req := bindRequest()
	req.Cols = 120
	req.Rows = 32
	b, e := wirev2.NewBinding(req, wirev2.BaseFeatures)
	if e != nil {
		t.Fatal(e)
	}
	_, _ = b.Begin()
	ack := wirev2.Bound{RequestID: req.RequestID, Features: req.Features, Scope: viewScope(), Cols: 200, Rows: 60}
	data, e := wirev2.EncodeBound(ack)
	if e != nil {
		t.Fatal(e)
	}
	if e = b.AcceptBound(data); e != nil {
		t.Fatal("valid backend-effective largest pane size refused", e)
	}
	rows := `[` + strings.TrimSuffix(strings.Repeat(`{"runs":[]},`, 60), ",") + `]`
	budget := new(wirev2.ViewBudget)
	v, e := wirev2.DecodeView(viewJSON(60, 200, rows), viewScope(), budget)
	if e != nil {
		t.Fatal(e)
	}
	defer v.Release()
	if e = b.AcceptInitialView(v); e != nil || !b.BaselineReady() {
		t.Fatal("effective checkpoint refused", e)
	}
	other, _ := wirev2.NewBinding(req, wirev2.BaseFeatures)
	_, _ = other.Begin()
	if e = other.AcceptBound(data); e != nil {
		t.Fatal(e)
	}
	oldRows := `[` + strings.TrimSuffix(strings.Repeat(`{"runs":[]},`, 32), ",") + `]`
	old, e := wirev2.DecodeView(viewJSON(32, 120, oldRows), viewScope(), budget)
	if e != nil {
		t.Fatal(e)
	}
	if other.AcceptInitialView(old) == nil || other.BaselineReady() {
		t.Fatal("old requested geometry bypassed acknowledged baseline")
	}
	old.Release()
}

func TestBindingActualRecordsRequireBoundAndCompleteInitialCheckpoint(t *testing.T) {
	b, e := wirev2.NewBinding(bindRequest(), wirev2.BaseFeatures)
	if e != nil {
		t.Fatal(e)
	}
	if b.BaselineReady() {
		t.Fatal("new binding is ready")
	}
	if _, ok := b.ExpectedScope(); ok {
		t.Fatal("unauthenticated scope exposed")
	}
	req, e := b.Begin()
	if e != nil {
		t.Fatal(e)
	}
	var records bytes.Buffer
	appendViewRecords(t, &records, wirev2.Control, 1, req)
	decoder := new(wirev2.Decoder)
	m, e := decoder.Next(&records)
	if e != nil {
		t.Fatal(e)
	}
	got, e := wirev2.DecodeBindRequest(m.Data)
	if e != nil || got != bindRequest() {
		t.Fatal("bind request changed", e)
	}
	ack, e := wirev2.EncodeBound(boundAck())
	if e != nil {
		t.Fatal(e)
	}
	var inbound bytes.Buffer
	appendViewRecords(t, &inbound, wirev2.Control, 1, ack)
	appendViewRecords(t, &inbound, wirev2.View, 2, smallView())
	inDecoder := new(wirev2.Decoder)
	ackMessage, e := inDecoder.Next(&inbound)
	if e != nil {
		t.Fatal(e)
	}
	if e = b.AcceptBound(ackMessage.Data); e != nil {
		t.Fatal(e)
	}
	if b.BaselineReady() {
		t.Fatal("bound alone authorized baseline")
	}
	scope, ok := b.ExpectedScope()
	if !ok || scope != viewScope() {
		t.Fatal("bound scope changed")
	}
	budget := new(wirev2.ViewBudget)
	viewMessage, e := inDecoder.Next(&inbound)
	if e != nil {
		t.Fatal(e)
	}
	view, e := wirev2.DecodeView(viewMessage.Data, scope, budget)
	if e != nil {
		t.Fatal(e)
	}
	defer view.Release()
	if e = b.AcceptInitialView(view); e != nil || !b.BaselineReady() {
		t.Fatal("initial checkpoint refused", e)
	}
	b.Close()
	if b.BaselineReady() {
		t.Fatal("closed binding reopened")
	}
	if _, ok := b.ExpectedScope(); ok {
		t.Fatal("closed scope exposed")
	}
}

func TestBindingCannotSelectUnadvertisedExtension(t *testing.T) {
	r := bindRequest()
	r.Features |= wirev2.LineDelta
	if b, e := wirev2.NewBinding(r, wirev2.BaseFeatures); e == nil || b != nil {
		t.Fatal("unadvertised extension selected")
	}
}

func TestBoundFailureReturnsNoPartialIdentity(t *testing.T) {
	data, e := wirev2.EncodeBound(boundAck())
	if e != nil {
		t.Fatal(e)
	}
	data = editView(data, "pane_epoch", strings.Repeat("0", 32))
	b, e := wirev2.DecodeBound(data)
	if e == nil || b != (wirev2.Bound{}) {
		t.Fatal("bad bound returned partial identity")
	}
}
