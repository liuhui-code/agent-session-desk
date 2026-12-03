//go:build !windows

package terminal_test

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestWriterBackendFailedCaptureStopsOneShotCommandChain(t *testing.T) {
	f := ownedWriterFixture(t)
	ctx, stop := context.WithTimeout(context.Background(), 20*time.Second)
	defer stop()
	live, err := terminal.DialPSMux(ctx, f.dial, f.options)
	if err != nil {
		t.Fatal(err)
	}
	defer live.Close()
	if err = live.Resize(ctx, 500, 110); err == nil {
		err = live.EnterCopyMode(ctx)
	}
	if err != nil {
		t.Fatal(err)
	}
	for {
		frame, e := live.Next(ctx)
		if e != nil {
			t.Fatal(e)
		}
		if frame.Width == 500 && frame.Height == 110 && frame.CopyMode {
			break
		}
	}
	// The fixed legacy representation includes a per-cell content array and
	// exceeds this consumer's 8MiB allowance. The next command is read-only;
	// no terminal input, host clipboard or user files are involved.
	conn, e := f.dial(ctx)
	if e != nil {
		t.Fatal("owned one-shot connection failed")
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	reader := bufio.NewReaderSize(conn, 512)
	fmt.Fprintf(conn, "AUTH %s\n", f.options.Key)
	line, e := reader.ReadSlice('\n')
	if e != nil || string(line) != "OK\n" {
		t.Fatal("owned one-shot authentication failed")
	}
	fmt.Fprintln(conn, "dump-state ; display-message -p AFTER_FAILED_CAPTURE")
	out, e := io.ReadAll(io.LimitReader(reader, 64*1024+1))
	if e != nil || len(out) > 64*1024 {
		t.Fatal("capture refusal response not bounded")
	}
	if s := f.stats(t); s["reply-bytes-refused"] == 0 {
		t.Fatal("fixture did not exercise payload refusal", s)
	}
	memory := f.memoryStats(t)
	if memory["capture-refused"] == 0 || memory["capture-capacity-high"] > memory["capture-limit"] || memory["transport-high"] > memory["transport-limit"] {
		t.Fatal("large legacy capture was not refused within construction budget", memory)
	}
	t.Logf("construction refusal: capacity_high=%d capacity_limit=%d transport_high=%d transport_limit=%d", memory["capture-capacity-high"], memory["capture-limit"], memory["transport-high"], memory["transport-limit"])
	if bytes.Contains(out, []byte("AFTER_FAILED_CAPTURE")) {
		t.Fatal("failed capture executed the rest of its one-shot chain")
	}
	if !bytes.HasPrefix(out, []byte("ERROR: terminal resource limit\n")) {
		t.Fatalf("capture did not fail as a native command (%d diagnostic bytes omitted)", len(out))
	}
	cliOutput, cliErr := f.attempt("dump-state", "-t", f.options.Session)
	if cliErr == nil || !bytes.Contains(cliOutput, []byte("terminal resource limit")) {
		t.Fatalf("native CLI refusal mismatch: nonzero=%t bytes=%d resource=%t native-error=%t", cliErr != nil, len(cliOutput), bytes.Contains(cliOutput, []byte("terminal resource limit")), bytes.Contains(cliOutput, []byte("ERROR")))
	}
	// A no-change refresh may legitimately return NC; make a visible native
	// mode transition, then require shell output rather than input echo.
	if err = live.SendKey(ctx, "Escape"); err == nil {
		err = live.SendText(ctx, "printf '\\033[HAFTER_CAPTURE_OK\\n'")
	}
	if err == nil {
		err = live.SendKey(ctx, "Enter")
	}
	if err != nil {
		t.Fatal("capture refusal poisoned compact view", err)
	}
	for {
		frame, e := live.Next(ctx)
		if e != nil {
			t.Fatal(e)
		}
		if !frame.CopyMode && writerRowStarts(frame, "AFTER_CAPTURE_OK") {
			break
		}
	}
	t.Log("large legacy copy capture refused; subsequent read-only command not executed; compact view survives")
}
