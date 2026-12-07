//go:build !windows

package terminal_test

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLegacyPersistentEncodedTextKeepsRecordThroughIdleReadTimeout(t *testing.T) {
	binary := os.Getenv("ASD_CONTROL_RECORDS_BACKEND")
	if binary == "" {
		t.Skip("explicit fixed native runtime required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	readerPath := filepath.Join(t.TempDir(), "public_legacy_reader.py")
	script := `import os, sys, termios, tty
old = termios.tcgetattr(0)
try:
    tty.setraw(0)
    os.write(1, b"\x1b[2J\x1b[HLEGACY_RAW_READY\n")
    got = sys.stdin.buffer.read(8)
finally:
    termios.tcsetattr(0, termios.TCSANOW, old)
print("LEGACY_RAW_OK" if got == bytes.fromhex("e7958cf09f90880d") else "LEGACY_RAW_BAD", flush=True)
`
	if err := os.WriteFile(readerPath, []byte(script), 0600); err != nil {
		t.Fatal(err)
	}
	eventShellCommand(t, f, "python3 '"+strings.ReplaceAll(readerPath, "'", "'\\''")+"'")
	waitPublicMarker(t, f, "LEGACY_RAW_READY")
	ctx, cancel := context.WithTimeout(context.Background(), 18*time.Second)
	defer cancel()
	c, err := f.dial(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(16 * time.Second))
	// Bounded observation also tolerates the legacy initial snapshot; no body
	// or authentication material is written to the test report.
	r := bufio.NewReader(io.LimitReader(c, 64*1024*1024))
	if _, err = fmt.Fprintf(c, "AUTH %s\n", f.options.Key); err != nil {
		t.Fatal("auth write failed")
	}
	if ack, err := r.ReadString('\n'); err != nil || ack != "OK\n" {
		t.Fatal("auth did not complete")
	}
	if _, err = io.WriteString(c, "PERSISTENT\nclient-attach\nclient-size 80 20\ndump-state\n"); err != nil {
		t.Fatal(err)
	}
	type observed struct {
		bytes int64
		err   error
	}
	readDone := make(chan observed, 1)
	go func() { n, err := io.Copy(io.Discard, r); readDone <- observed{n, err} }()
	var ended *observed
	defer func() {
		c.Close()
		if ended == nil {
			d := <-readDone
			ended = &d
		}
		t.Logf("discard-only legacy sink read %d bytes", ended.bytes)
	}()
	// Match the actual ASD v1 SendText representation: literal UTF-8 bytes
	// travel as ASCII hex, so split inside the first CJK byte's hex token.
	var wire strings.Builder
	fmt.Fprintf(&wire, "send-keys -t %%%d -H", f.options.Pane)
	// An actual foreground raw reader checks exact bytes; a shell's local
	// draft echo is not evidence of executed or accepted Unicode input.
	for _, b := range []byte("界🐈") {
		fmt.Fprintf(&wire, " %02x", b)
	}
	wire.WriteByte('\n')
	command := wire.String()
	at := strings.Index(command, "e7") + 1
	if _, err = io.WriteString(c, command[:at]); err != nil {
		t.Fatal(err)
	}
	time.Sleep(40 * time.Millisecond)
	select {
	case d := <-readDone:
		ended = &d
		t.Fatalf("legacy sink ended before command completion: bytes=%d error=%v", d.bytes, d.err)
	default:
	}
	if _, err = io.WriteString(c, command[at:]); err != nil {
		t.Fatal("legacy partial command disconnected")
	}
	if _, err = fmt.Fprintf(c, "send-keys -t %%%d Enter\n", f.options.Pane); err != nil {
		t.Fatal(err)
	}
	waitPublicMarker(t, f, "LEGACY_RAW_OK")
}
