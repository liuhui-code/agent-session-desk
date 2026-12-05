package wirev2_test

import (
	"bytes"
	"io"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func appendViewRecords(t *testing.T, w *bytes.Buffer, kind wirev2.Kind, id uint64, data []byte) {
	t.Helper()
	f, e := wirev2.NewFragments(wirev2.Message{Kind: kind, ID: id, Data: data})
	if e != nil {
		t.Fatal(e)
	}
	for {
		r, ok := f.Next()
		if !ok {
			break
		}
		if e := wirev2.WriteRecord(w, r); e != nil {
			t.Fatal(e)
		}
	}
}

func TestViewDecoderFragmentedDenseViewWithInterleavedControl(t *testing.T) {
	var w bytes.Buffer
	f, e := wirev2.NewFragments(wirev2.Message{Kind: wirev2.View, ID: 1, Data: denseView()})
	if e != nil {
		t.Fatal(e)
	}
	r, _ := f.Next()
	if e := wirev2.WriteRecord(&w, r); e != nil {
		t.Fatal(e)
	}
	appendViewRecords(t, &w, wirev2.Control, 2, []byte(`{"type":"pong"}`))
	for {
		r, ok := f.Next()
		if !ok {
			break
		}
		if e := wirev2.WriteRecord(&w, r); e != nil {
			t.Fatal(e)
		}
	}
	b := new(wirev2.ViewBudget)
	d := wirev2.NewViewDecoder(viewScope(), b)
	defer d.Close()
	fixed := b.Used()
	m, v, e := d.Next(&w)
	if e != nil || v != nil || m.ID != 2 || m.Kind != wirev2.Control {
		t.Fatal("control did not pass view assembly", e)
	}
	if b.Used() < fixed+uint64(len(denseView())) {
		t.Fatal("partial view has no paid declared storage")
	}
	m, v, e = d.Next(&w)
	if e != nil || m.ID != 1 || m.Data != nil || v == nil || len(v.Rows()) != 200 {
		t.Fatal("full view failed", e)
	}
	v.Release()
	if b.Used() != fixed {
		t.Fatal("owner not released")
	}
	if _, _, e = d.Next(&w); e != io.EOF {
		t.Fatal("clean record boundary EOF changed", e)
	}
	d.Close()
	if b.Used() != 0 {
		t.Fatal("decoder storage not released")
	}
}

func TestViewDecoderSchemaFailureSealsAndPreservesPriorOwner(t *testing.T) {
	var w bytes.Buffer
	appendViewRecords(t, &w, wirev2.View, 1, smallView())
	appendViewRecords(t, &w, wirev2.View, 2, editView(smallView(), "session_name", "wrong"))
	appendViewRecords(t, &w, wirev2.View, 3, smallView())
	b := new(wirev2.ViewBudget)
	d := wirev2.NewViewDecoder(viewScope(), b)
	defer d.Close()
	fixed := b.Used()
	_, old, e := d.Next(&w)
	if e != nil {
		t.Fatal(e)
	}
	used := b.Used()
	_, v, first := d.Next(&w)
	if first == nil || v != nil || b.Used() != used {
		t.Fatal("schema failure published or retained owner")
	}
	left := w.Len()
	_, v, e = d.Next(&w)
	if e != first || v != nil || left != w.Len() {
		t.Fatal("failed decoder consumed or reopened")
	}
	if old.Rows()[0].Runs[0].Text != "界🙂é" {
		t.Fatal("last complete owner damaged")
	}
	old.Release()
	if b.Used() != fixed {
		t.Fatal("last owner leaked")
	}
	d.Close()
	if b.Used() != 0 {
		t.Fatal("failed decoder storage retained")
	}
}

func TestViewDecoderMalformedControlAndHalfViewFailClosed(t *testing.T) {
	for _, bad := range [][]byte{[]byte(`{"x":0,"x":1}`), []byte(`{"x":"\uD800"}`)} {
		var w bytes.Buffer
		f, e := wirev2.NewFragments(wirev2.Message{Kind: wirev2.View, ID: 1, Data: denseView()})
		if e != nil {
			t.Fatal(e)
		}
		r, _ := f.Next()
		if e := wirev2.WriteRecord(&w, r); e != nil {
			t.Fatal(e)
		}
		appendViewRecords(t, &w, wirev2.Control, 2, bad)
		appendViewRecords(t, &w, wirev2.Control, 3, []byte(`{}`))
		b := new(wirev2.ViewBudget)
		d := wirev2.NewViewDecoder(viewScope(), b)
		defer d.Close()
		fixed := b.Used()
		_, v, first := d.Next(&w)
		if first == nil || v != nil || b.Used() != fixed {
			t.Fatal("invalid control published partial view")
		}
		left := w.Len()
		_, _, again := d.Next(&w)
		if again != first || w.Len() != left {
			t.Fatal("decoder not sealed")
		}
	}
	var w bytes.Buffer
	appendViewRecords(t, &w, wirev2.View, 1, smallView())
	raw := w.Bytes()
	d := wirev2.NewViewDecoder(viewScope(), new(wirev2.ViewBudget))
	defer d.Close()
	if _, v, e := d.Next(bytes.NewReader(raw[:len(raw)-1])); e == nil || v != nil {
		t.Fatal("half record published")
	}
}
