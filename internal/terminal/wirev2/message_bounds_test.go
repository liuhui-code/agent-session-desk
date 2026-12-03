package wirev2_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestSecondViewCannotBypassOccupiedAssemblySlot(t *testing.T) {
	var wire bytes.Buffer
	first := wirev2.Record{Kind: wirev2.View, ID: 1, Flags: wirev2.First, Total: 10, Data: []byte("abc")}
	second := wirev2.Record{Kind: wirev2.View, ID: 2, Flags: wirev2.First | wirev2.Last, Total: 2, Data: []byte("{}")}
	for _, record := range []wirev2.Record{first, second} {
		if err := wirev2.WriteRecord(&wire, record); err != nil {
			t.Fatal(err)
		}
	}
	var decoder wirev2.Decoder
	_, err := decoder.Next(&wire)
	var detail *wirev2.Error
	if !errors.As(err, &detail) || detail.Reason != "assembly-slot-full" {
		t.Fatalf("occupied view slot was bypassed: %v", err)
	}
	if _, again := decoder.Next(bytes.NewReader(nil)); again != err {
		t.Fatal("damaged decoder allowed further reads")
	}
}
