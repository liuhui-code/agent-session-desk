package terminal_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestStreamFailureCarriesOnlyBoundedStructure(t *testing.T) {
	live, peer, _ := diagnosticStream(t, nil)
	for range 12 {
		if _, err := fmt.Fprintln(peer, "NC"); err != nil {
			t.Fatal(err)
		}
	}
	go func() { fmt.Fprint(peer, `{"private":"NEVER_RECORD_THIS`); peer.Close() }()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_, err := live.Next(ctx)
	var failure *terminal.StreamFailure
	if !errors.As(err, &failure) {
		t.Fatal("missing structural failure", err)
	}
	d := failure.Diagnostics
	if d.Sequence < 14 || d.IncompleteBytes == 0 || len(d.Recent) != 8 || d.Limit != terminal.MaxFrameBytes || d.Connection == 0 || d.Mode != "legacy" {
		t.Fatalf("incorrect structure: %+v", d)
	}
	raw, _ := json.Marshal(d)
	if strings.Contains(string(raw), "NEVER_RECORD") || strings.Contains(string(raw), "synthetic-key") || strings.Contains(string(raw), "127.0.0.1") {
		t.Fatal("content retained")
	}
	if !strings.Contains(terminal.FailureSummary(err), "partial=") {
		t.Fatal("failure metadata not available for UI")
	}
	if err.Error() != "terminal stream ended mid-frame; Run state is unknown" {
		t.Fatal(err)
	}
}
