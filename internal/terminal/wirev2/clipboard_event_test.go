package wirev2_test

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func clipboardFixture(text []byte) []byte {
	return []byte(fmt.Sprintf(`{"schema":1,"type":"clipboard","binding":"01000000000000000000000000000000","backend_epoch":"02000000000000000000000000000000","pane_epoch":"03000000000000000000000000000000","event_id":9,"delivery_seq":1,"source":"program_osc52","audience":"pane_subscribers","request_id":0,"selector":"c","text_b64":"%s"}`, base64.StdEncoding.EncodeToString(text)))
}
func clipboardScope() wirev2.ViewScope {
	return wirev2.ViewScope{Binding: [16]byte{1}, BackendEpoch: [16]byte{2}, PaneEpoch: [16]byte{3}, Session: "owned", PaneID: 0}
}

func TestClipboardTypedEventStrictSchemaAndOwnedBudget(t *testing.T) {
	data := clipboardFixture([]byte("public Unicode 界"))
	budget := new(wirev2.ViewBudget)
	value, e := wirev2.DecodeClipboardEvent(data, clipboardScope(), budget)
	if e != nil {
		t.Fatal(e)
	}
	if value.Header().Scope != clipboardScope() || value.Header().DeliverySeq != 1 || value.Text() != "public Unicode 界" || budget.Used() == 0 {
		t.Fatal("typed custody lost scope/text/budget")
	}
	// The caller's wire bytes are not its immutable decoded payload.
	for i := range data {
		data[i] = 'x'
	}
	if value.Text() != "public Unicode 界" {
		t.Fatal("caller wire mutation changed decoded text")
	}
	held := budget.Used()
	if !value.Retain() {
		t.Fatal("owner retention failed")
	}
	budget.Close()
	value.Release()
	if budget.Used() != held {
		t.Fatal("close or partial release returned live owner capacity")
	}
	if strings.Contains(fmt.Sprintf("%v %#v %q", value, value, value), "public Unicode") {
		t.Fatal("event diagnostic leaked payload")
	}
	value.Release()
	value.Release()
	if budget.Used() != 0 || value.Retain() {
		t.Fatal("final event owner did not retire")
	}
	if next, e := wirev2.DecodeClipboardEvent(clipboardFixture(nil), clipboardScope(), budget); next != nil || e == nil {
		t.Fatal("closed budget accepted new event")
	}
}

func TestClipboardTypedEventRejectsMalformedOrUnsupportedWithoutRetention(t *testing.T) {
	valid := string(clipboardFixture([]byte("public")))
	mutations := map[string]string{
		"unknown":        strings.Replace(valid, `"schema":1`, `"extra":0,"schema":1`, 1),
		"duplicate":      strings.Replace(valid, `"event_id":9`, `"event_id":9,"event_id":9`, 1),
		"scope":          strings.Replace(valid, `"binding":"01`, `"binding":"04`, 1),
		"upper-hex":      strings.Replace(valid, `"binding":"01000000000000000000000000000000"`, `"binding":"A1000000000000000000000000000000"`, 1),
		"missing":        strings.Replace(valid, `"selector":"c",`, "", 1),
		"selector":       strings.Replace(valid, `"selector":"c"`, `"selector":"x"`, 1),
		"unknown-source": strings.Replace(valid, `"source":"program_osc52"`, `"source":"user_yank"`, 1),
		"audience":       strings.Replace(valid, `"audience":"pane_subscribers"`, `"audience":"origin_binding"`, 1),
		"request":        strings.Replace(valid, `"request_id":0`, `"request_id":1`, 1),
		"null":           strings.Replace(valid, `"event_id":9`, `"event_id":null`, 1),
		"decimal":        strings.Replace(valid, `"event_id":9`, `"event_id":9.0`, 1),
		"zero":           strings.Replace(valid, `"delivery_seq":1`, `"delivery_seq":0`, 1),
		"escaped":        strings.Replace(valid, `"selector":"c"`, `"selector":"\u0063"`, 1),
	}
	for _, bad := range []string{"YQ=", "YR==", "YQ", "YQ==AA==", "YQ==\\n", "YWJj?==="} {
		mutations["base64-"+bad] = strings.Replace(valid, `"text_b64":"cHVibGlj"`, `"text_b64":"`+bad+`"`, 1)
	}
	mutations["nul"] = string(clipboardFixture([]byte{0}))
	mutations["utf8"] = string(clipboardFixture([]byte{0xff}))
	mutations["limit"] = string(clipboardFixture(bytes.Repeat([]byte{'x'}, 65537)))
	for name, data := range mutations {
		t.Run(name, func(t *testing.T) {
			budget := new(wirev2.ViewBudget)
			v, e := wirev2.DecodeClipboardEvent([]byte(data), clipboardScope(), budget)
			if v != nil {
				v.Release()
			}
			if e == nil || v != nil || budget.Used() != 0 {
				t.Fatal("invalid event retained custody")
			}
			if strings.Contains(e.Error(), "cHVibGlj") {
				t.Fatal("diagnostic exposed encoded payload")
			}
		})
	}
	for _, n := range []int{0, 65536} {
		budget := new(wirev2.ViewBudget)
		v, e := wirev2.DecodeClipboardEvent(clipboardFixture(bytes.Repeat([]byte{'x'}, n)), clipboardScope(), budget)
		if e != nil {
			t.Fatal("legal text boundary rejected", n, e)
		}
		v.Release()
		if budget.Used() != 0 {
			t.Fatal("boundary event leaked budget")
		}
	}
}

func TestOutputKindGateRejectsUnsubscribedEventAndInputAtHeader(t *testing.T) {
	for _, kind := range []wirev2.Kind{wirev2.Input, wirev2.Event} {
		var buf bytes.Buffer
		data := clipboardFixture(nil)
		if e := wirev2.WriteRecord(&buf, wirev2.Record{Kind: kind, ID: 1, Flags: wirev2.First | wirev2.Last, Total: uint32(len(data)), Data: data}); e != nil {
			t.Fatal(e)
		}
		size := buf.Len()
		d := new(wirev2.Decoder)
		if _, e := d.NextOutput(&buf, kind == wirev2.Input); e == nil || buf.Len() != size-wirev2.HeaderBytes {
			t.Fatal("kind refusal consumed/allocated the body")
		}
	}
}

func TestUserYankHasOriginAudienceAndNonzeroRequest(t *testing.T) {
	base := string(clipboardFixture([]byte("public yank")))
	valid := strings.NewReplacer(`"source":"program_osc52"`, `"source":"user_yank"`, `"audience":"pane_subscribers"`, `"audience":"origin_binding"`, `"request_id":0`, `"request_id":7`).Replace(base)
	budget := new(wirev2.ViewBudget)
	event, e := wirev2.DecodeClipboardEvent([]byte(valid), clipboardScope(), budget)
	if e != nil {
		t.Fatal(e)
	}
	h := event.Header()
	if h.Source != "user_yank" || h.Audience != "origin_binding" || h.RequestID != 7 {
		t.Fatal("lost original yank identity")
	}
	event.Release()
	for _, bad := range []string{strings.Replace(valid, `"request_id":7`, `"request_id":0`, 1), strings.Replace(valid, `"audience":"origin_binding"`, `"audience":"pane_subscribers"`, 1), strings.Replace(base, `"request_id":0`, `"request_id":7`, 1)} {
		if ev, e := wirev2.DecodeClipboardEvent([]byte(bad), clipboardScope(), budget); e == nil {
			ev.Release()
			t.Fatal("invalid yank/program identity accepted")
		}
	}
	if budget.Used() != 0 {
		t.Fatal("yank decoding retained owner")
	}
}
