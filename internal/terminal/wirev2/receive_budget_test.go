package wirev2_test

import (
	"bytes"
	"errors"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"io"
	"testing"
)

type quotedViewReader struct {
	io.Reader
	bytes int
}

func (r *quotedViewReader) Read(data []byte) (int, error) {
	n, e := r.Reader.Read(data)
	r.bytes += n
	return n, e
}
func TestViewDecoderFundsAssemblyBeforeReadingItsBody(t *testing.T) {
	budget := new(wirev2.ViewBudget)
	decoder := wirev2.NewViewDecoder(viewScope(), budget)
	if closer, ok := any(decoder).(interface{ Close() }); ok {
		defer closer.Close()
	}
	fixed := budget.Used()
	pressure := budget.Reserve(uint64(wirev2.MaxJSONBudget) - fixed - 4096)
	if pressure == nil {
		t.Fatal("failed controlled pressure lease")
	}
	defer pressure.Release()
	var frames bytes.Buffer
	appendViewRecords(t, &frames, wirev2.View, 1, denseView())
	reader := &quotedViewReader{Reader: bytes.NewReader(frames.Bytes())}
	_, view, err := decoder.Next(reader)
	if view != nil {
		view.Release()
		t.Fatal("view admitted without assembly budget")
	}
	if err == nil {
		t.Fatal("unfunded assembly accepted")
	}
	var failure *wirev2.Error
	if !errors.As(err, &failure) || failure.Phase != "message" || failure.Reason != "budget-limit" || failure.Declared != uint32(len(denseView())) || failure.Read != 0 {
		t.Fatal("unfunded body lacks exact structural extent", err)
	}
	t.Logf("exhausted budget: wire_body=%d read=%d header=%d fixed=%d", len(denseView()), reader.bytes, wirev2.HeaderBytes, fixed)
	if reader.bytes != wirev2.HeaderBytes {
		t.Fatalf("unfunded view consumed %d bytes before refusal; header=%d", reader.bytes, wirev2.HeaderBytes)
	}
}
