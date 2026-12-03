//go:build !windows

package terminal_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func exerciseCompactProducerLimit(t *testing.T, live *terminal.PSMux, alive func() bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := live.Resize(ctx, 500, 200); err != nil {
		t.Fatal(err)
	}
	for {
		s, err := live.Next(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if s.Width == 500 && s.Height == 200 {
			break
		}
	}
	// Finite test-owned output: alternating styles force a run per cell. Even
	// compact rows_v2 can exceed the wire budget; do not assume compact is unlimited.
	command := `/usr/bin/awk 'BEGIN {printf "\033[H\033[2J";for(r=0;r<199;r++){for(c=0;c<500;c++){printf "\033[3%dmx",c%2+1}printf "\r\n"}printf "\033[0m"}'`
	if err := live.SendText(ctx, command); err != nil {
		t.Fatal(err)
	}
	if err := live.SendKey(ctx, "Enter"); err != nil {
		t.Fatal(err)
	}
	var failure error
	for failure == nil {
		_, failure = live.Next(ctx)
	}
	if !strings.Contains(failure.Error(), "terminal producer rejected") {
		t.Fatal("dense compact frame did not take producer rejection branch", failure)
	}
	var structured *terminal.StreamFailure
	if !errors.As(failure, &structured) {
		t.Fatal("producer failure lost diagnostic")
	}
	d := structured.Diagnostics
	if d.IncompleteBytes != 0 || d.MaxRecordBytes > terminal.MaxFrameBytes {
		t.Fatal("producer wrote a truncated/oversized record", d)
	}
	if !alive() {
		t.Fatal("view rejection killed original shell")
	}
	if err := live.SendText(ctx, "must-not-replay"); err == nil {
		t.Fatal("rejected stream retained input authority")
	}
	t.Logf("finite dense compact output: %s; max actual record=%d partial=%d shell_alive=true", failure, d.MaxRecordBytes, d.IncompleteBytes)
}
