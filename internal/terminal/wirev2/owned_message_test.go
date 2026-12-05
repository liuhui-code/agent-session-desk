package wirev2_test

import (
	"bytes"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"runtime"
	"testing"
	"unsafe"
)

func TestOwnedDecoderControlKeepsProgressWhenViewBudgetIsFull(t *testing.T) {
	b := new(wirev2.ViewBudget)
	plain := new(wirev2.Decoder)
	d, e := plain.Owned(b)
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close()
	// Reserve uses a charged lease too; leave exactly no ordinary byte free.
	pressure := b.Reserve(uint64(wirev2.MaxJSONBudget) - b.Used() - uint64(unsafe.Sizeof(wirev2.ViewLease{})))
	if pressure == nil {
		t.Fatal("controlled pressure unavailable")
	}
	defer pressure.Release()
	if b.Used() != wirev2.MaxJSONBudget {
		t.Fatal("fixture did not fill original budget", b.Used())
	}
	var frames bytes.Buffer
	appendViewRecords(t, &frames, wirev2.Control, 1, []byte(`{"type":"pong"}`))
	owner, e := d.NextOutput(&frames, false)
	if e != nil || owner == nil {
		t.Fatal("funded control stalled behind view budget", e)
	}
	owner.Release()
}

func TestOwnedDecoderControlOwnerSurvivesCloseWithoutEarlyBudgetReturn(t *testing.T) {
	b := new(wirev2.ViewBudget)
	plain := new(wirev2.Decoder)
	d, e := plain.Owned(b)
	if e != nil {
		t.Fatal(e)
	}
	fixed := b.Used()
	var frames bytes.Buffer
	appendViewRecords(t, &frames, wirev2.Control, 1, []byte(`{"type":"pong"}`))
	owner, e := d.NextOutput(&frames, false)
	if e != nil {
		t.Fatal(e)
	}
	remaining := frames.Len()
	if _, e = d.NextOutput(&frames, false); e == nil || frames.Len() != remaining {
		t.Fatal("second read consumed a live control owner's buffer")
	}
	d.Close()
	if b.Used() != fixed {
		t.Fatal("decoder close retired active control storage", b.Used(), fixed)
	}
	if string(owner.Borrow().Data) != `{"type":"pong"}` {
		t.Fatal("close changed existing immutable custody")
	}
	owner.Release()
	owner.Release()
	d.Close()
	if b.Used() != 0 {
		t.Fatal("control owner failed to retire", b.Used())
	}
}

func TestOwnedDecoderTwoDenseViewsKeepOriginalBudgetAndIndependentStorage(t *testing.T) {
	b := new(wirev2.ViewBudget)
	plain := new(wirev2.Decoder)
	d, e := plain.Owned(b)
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close()
	var frames bytes.Buffer
	appendViewRecords(t, &frames, wirev2.View, 1, denseView())
	appendViewRecords(t, &frames, wirev2.Control, 2, []byte(`{"type":"pong"}`))
	appendViewRecords(t, &frames, wirev2.View, 3, editView(denseView(), "seq", 2))
	views := make([]*wirev2.DecodedView, 0, 2)
	defer func() {
		for _, v := range views {
			v.Release()
		}
	}()
	for i := 0; i < 2; i++ {
		if i == 1 {
			owner, e := d.NextOutput(&frames, false)
			if e != nil {
				t.Fatal(e)
			}
			if owner.Borrow().Kind != wirev2.Control {
				t.Fatal("control order")
			}
			owner.Release()
		}
		owner, e := d.NextOutput(&frames, false)
		if e != nil {
			t.Fatal("raw dense owner refused", e)
		}
		v, e := owner.View(viewScope())
		if e != nil {
			t.Fatal("typed dense owner refused", e)
		}
		owner.Release()
		if owner.Borrow().Data != nil {
			t.Fatal("wire owner retained transferred body")
		}
		views = append(views, v)
	}
	runtime.GC()
	for _, v := range views {
		if len(v.Rows()) != 200 || v.Rows()[0].Runs[0].Text != "x" {
			t.Fatal("later reads or GC changed retained raw storage")
		}
	}
	t.Logf("owned two dense views: wire=%d retained_with_decoder=%d", len(denseView()), b.Used())
	d.Close()
	for _, v := range views {
		v.Release()
	}
	views = nil
	if b.Used() != 0 {
		t.Fatal("dense owned storage retained", b.Used())
	}
}

func TestOwnedDecoderFormattingAndControlBorrowNeverExposeRetiredStorage(t *testing.T) {
	b := new(wirev2.ViewBudget)
	plain := new(wirev2.Decoder)
	d, e := plain.Owned(b)
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close()
	var frames bytes.Buffer
	appendViewRecords(t, &frames, wirev2.Control, 1, []byte(`{"type":"pong","fixture":"PUBLIC_DIAGNOSTIC"}`))
	owner, e := d.NextOutput(&frames, false)
	if e != nil {
		t.Fatal(e)
	}
	for _, format := range []string{"%v", "%+v", "%#v"} {
		if fmt.Sprintf(format, d) != "<owned terminal decoder>" {
			owner.Release()
			t.Fatal("decoder formatting is not redacted")
		}
	}
	borrow := owner.Borrow().Data
	if cap(borrow) != len(borrow) {
		owner.Release()
		t.Fatal("borrow can reach unrelated control storage")
	}
	owner.Release()
	// Inspection only in this lifetime regression: production borrows end at
	// Release. The fixed scratch must clear its previous body before reuse.
	if !bytes.Equal(borrow, make([]byte, len(borrow))) {
		t.Fatal("retired fixed control storage was not cleared")
	}
}
