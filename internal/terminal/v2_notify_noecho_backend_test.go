//go:build !windows

package terminal_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNativeNotifiedNoEchoInputDoesNotManufactureCheckpoint(t *testing.T) {
	f := notifyFixture(t)
	receipt := filepath.Join(t.TempDir(), "one-read")
	quoted := "'" + strings.ReplaceAll(receipt, "'", "'\\''") + "'"
	endpointShellMarker(t, f, `ASD_NOECHO_PID=$$; stty -echo -icanon min 1 time 0; printf '\033[2J\033[HNOECHO_READY\n'; dd bs=1 count=1 of=/dev/null 2>/dev/null; printf 'read=1\n' > `+quoted+`; sleep 2; stty echo icanon; printf '\033[HNOECHO_DONE\n'`, "NOECHO_READY")
	c, core, target := openNotify(t, f)
	quietNotify(t, c, target)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	before := notifyStats(t, f)
	if err := c.SendText(ctx, "x"); err != nil {
		t.Fatal(err)
	}
	until := time.Now().Add(time.Second)
	for {
		p, err := os.ReadFile(receipt)
		if err == nil && string(p) == "read=1\n" {
			break
		}
		if time.Now().After(until) {
			t.Fatal("isolated raw reader did not consume its byte")
		}
		time.Sleep(5 * time.Millisecond)
	}
	quiet, cancelQuiet := context.WithTimeout(ctx, 100*time.Millisecond)
	s, err := c.Next(quiet)
	s.Release()
	cancelQuiet()
	if err != context.DeadlineExceeded {
		t.Fatal("native written without output constructed a screen", err)
	}
	if err = core.Probe(ctx, 29); err != nil {
		t.Fatal("silent input damaged transport", err)
	}
	after := notifyStats(t, f)
	if after["notify-captures"] != before["notify-captures"] {
		t.Fatal("silent program caused capture", before, after)
	}
	s = notifyNext(t, c, target, "NOECHO_DONE")
	s.Release()
	c.Close()
	endpointShellMarker(t, f, `test "$$" = "$ASD_NOECHO_PID" && printf '\033[HNOECHO_ORIGINAL\n'`, "NOECHO_ORIGINAL")
	t.Log("actual raw PTY read one byte, no echo/output: capture delta=0; later output wakes view; original shell retained")
}
