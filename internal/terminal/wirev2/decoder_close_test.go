package wirev2

import (
	"bytes"
	"testing"
)

func TestDecoderCloseDiscardsPartialOwnersAndNeverReadsAgain(t *testing.T) {
	var wire bytes.Buffer
	if e := WriteRecord(&wire, Record{Kind: View, Flags: First, ID: 1, Total: MaxView, Data: []byte("x")}); e != nil {
		t.Fatal(e)
	}
	if e := WriteRecord(&wire, Record{Kind: Control, Flags: First | Last, ID: 2, Total: 2, Data: []byte("{}")}); e != nil {
		t.Fatal(e)
	}
	d := new(Decoder)
	if _, e := d.NextPresentation(&wire); e != nil || d.view == nil {
		t.Fatal("fixture did not retain an incomplete logical view")
	}
	d.Close()
	if d.view != nil || d.action != nil {
		t.Fatal("closed decoder retained assembly buffers")
	}
	wire.WriteString("unread")
	if _, e := d.Next(&wire); e == nil || wire.Len() != 6 {
		t.Fatal("closed decoder resumed or read data")
	}
}
