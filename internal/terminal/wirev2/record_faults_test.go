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

type endpointCause struct{ Endpoint string }

func (e endpointCause) Error() string { return e.Endpoint }

func TestWireFailureDiagnosticsRedactCauseInDebugFormattingAndJSON(t *testing.T) {
	cause := endpointCause{"synthetic://private?secret=fixture"}
	err := wirev2.WriteRecord(&partialWriter{0, cause}, wirev2.Record{Kind: wirev2.View,
		ID: 1, Flags: wirev2.First | wirev2.Last, Total: 2, Data: []byte("{}")})
	data, marshalErr := json.Marshal(err)
	if marshalErr != nil {
		t.Fatal(marshalErr)
	}
	for _, value := range []string{err.Error(), fmt.Sprintf("%+v", err), fmt.Sprintf("%#v", err), string(data)} {
		if strings.Contains(value, "private") || strings.Contains(value, "secret") {
			t.Fatal("raw cause escaped through diagnostic formatting")
		}
	}
	if !errors.Is(err, cause) {
		t.Fatal("redaction discarded typed cause")
	}
}

type partialWriter struct {
	left int
	err  error
}

func (w *partialWriter) Write(p []byte) (int, error) {
	n := min(w.left, len(p))
	w.left -= n
	if n < len(p) {
		return n, w.err
	}
	return n, nil
}

func TestWriteFailureDistinguishesHeaderFromBodyAndRedactsCause(t *testing.T) {
	cause := errors.New("synthetic://private?token=not-a-real-secret")
	for _, tc := range []struct {
		name, phase string
		left, read  int
	}{
		{"header", "header-write", 10, 10}, {"body", "body-write", wirev2.HeaderBytes + 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := wirev2.Record{Kind: wirev2.View, ID: 1, Flags: wirev2.First | wirev2.Last, Total: 2, Data: []byte("{}")}
			err := wirev2.WriteRecord(&partialWriter{tc.left, cause}, value)
			var detail *wirev2.Error
			if !errors.As(err, &detail) || detail.Phase != tc.phase || int(detail.Read) != tc.read || !errors.Is(err, cause) {
				t.Fatalf("wrong failure metadata: %v", err)
			}
			if strings.Contains(err.Error(), "private") || strings.Contains(err.Error(), "secret") {
				t.Fatal("cause leaked into diagnostic")
			}
		})
	}
}

func TestReadFailureDistinguishesIdleEOFPartialHeaderAndBody(t *testing.T) {
	var wire bytes.Buffer
	value := wirev2.Record{Kind: wirev2.View, ID: 1, Flags: wirev2.First | wirev2.Last, Total: 2, Data: []byte("{}")}
	if err := wirev2.WriteRecord(&wire, value); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		size  int
		phase string
	}{{0, ""}, {2, "header"}, {10, "header"}, {25, "body"}} {
		_, err := wirev2.ReadRecord(bytes.NewReader(wire.Bytes()[:tc.size]))
		if tc.size == 0 {
			if err != io.EOF {
				t.Fatalf("boundary EOF became frame error: %v", err)
			}
			continue
		}
		var detail *wirev2.Error
		if !errors.As(err, &detail) || detail.Phase != tc.phase {
			t.Fatalf("partial %d: %v", tc.size, err)
		}
	}
}
