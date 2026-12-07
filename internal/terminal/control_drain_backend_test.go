//go:build !windows

package terminal_test

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestControlCoalescedLiteralSendReturnsEndForQueuedWholeBytes(t *testing.T) {
	_, c, r := controlRecordsFixture(t)
	if _, err := io.WriteString(c, "send-keys -l 'PUBLIC_COALESCED_ACK'\n"); err != nil {
		t.Fatal(err)
	}
	controlBlocks(t, r, 1) // %end means command handoff, not native write success.
}

func TestControlNormalEOFDrainsWholeCommandWaitingBehindMain(t *testing.T) {
	f, c, r := controlRecordsFixture(t)
	root := t.TempDir()
	entered, release := filepath.Join(root, "entered"), filepath.Join(root, "release")
	quote := func(p string) string { return "'" + strings.ReplaceAll(p, "'", "'\\''") + "'" }
	defer os.WriteFile(release, nil, 0600)
	// Deliberately hold the ORIGINAL Main via its existing synchronous format
	// expansion. Receipt/release files are private synthetic synchronization,
	// not a product hook or a simulated Main/native writer.
	format := fmt.Sprintf("#(printf x > %s; while test ! -e %s; do sleep 0.01; done)", quote(entered), quote(release))
	done := make(chan error, 1)
	go func() { _, err := f.attempt("display-message", "-p", "-t", f.options.Session, format); done <- err }()
	until := time.Now().Add(2 * time.Second)
	for {
		if _, err := os.Stat(entered); err == nil {
			break
		}
		select {
		case err := <-done:
			t.Fatal("controlled Main blocker did not enter", err)
		default:
		}
		if time.Now().After(until) {
			t.Fatal("controlled Main receipt missing")
		}
		time.Sleep(5 * time.Millisecond)
	}
	const marker = "PUBLIC_COMPLETE_COMMAND_DRAINS_AFTER_EOF"
	if _, err := io.WriteString(c, "send-keys -l '"+marker+"'\n"); err != nil {
		t.Fatal(err)
	}
	controlBlocks(t, r, 1)
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	// Observe original reader retirement while Main remains blocked. Socket
	// EOF alone is insufficient when subprocess/connection handles survive.
	until = time.Now().Add(time.Second)
	for {
		counts := f.memoryStats(t)
		if counts["connection-readers"] <= 2 {
			break
		} // blocker + this query
		if time.Now().After(until) {
			t.Fatal("closed peer reader did not retire before Main resumed", counts["connection-readers"])
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := os.WriteFile(release, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal("original Main did not resume", err)
	}
	until = time.Now().Add(time.Second)
	for {
		text := f.command("capture-pane", "-p", "-t", f.options.Session)
		if strings.Contains(string(text), marker) {
			break
		}
		if time.Now().After(until) {
			t.Fatal("normal EOF discarded an already-queued whole command")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
