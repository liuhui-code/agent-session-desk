//go:build !windows

package terminal_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Normal no-fault runtime: actual status/tab render, helper processes, two
// private PTYs, AUTH/Main/CONTROL and v2. No Agent or user configuration.
func TestNativeBackgroundHelpersReserveForegroundCapacity(t *testing.T) {
	binary := os.Getenv("ASD_BACKGROUND_CACHE_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated no-fault runtime required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	f.command("set-option", "-g", "-t", f.options.Session, "default-shell", "/bin/sh")
	f.command("split-window", "-h", "-d", "-t", f.options.Session)
	background := ""
	for _, id := range strings.Fields(string(f.command("list-panes", "-t", f.options.Session, "-F", "#{pane_id}"))) {
		n, e := strconv.Atoi(strings.TrimPrefix(id, "%"))
		if e != nil {
			t.Fatal("invalid owned pane")
		}
		if n != f.options.Pane {
			background = id
		}
	}
	if background == "" {
		t.Fatal("background pane absent")
	}
	endpointShellMarker(t, f, `ASD_BACKGROUND_PID=$$; printf '\033[HBACKGROUND_BASE\n'`, "BACKGROUND_BASE")
	peer, first := viewportClient(t, f)
	scope := first.Header().Scope
	f.command("set-option", "-g", "-t", f.options.Session, "status-interval", "10")
	root := t.TempDir()
	paths := []string{filepath.Join(root, "one"), filepath.Join(root, "two"), filepath.Join(root, "three")}
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }
	for index, names := range [][]string{{"status-left"}, {"status-right"}, {"window-status-format", "window-status-current-format"}} {
		p := quote(paths[index])
		format := "#(printf START >> " + p + "; sleep 0.7; printf END >> " + p + "; printf PUBLIC_BG_" + strconv.Itoa(index) + ")"
		for _, name := range names {
			f.command("set-option", "-g", "-t", f.options.Session, name, format)
		}
	}
	f.command("send-keys", "-t", f.options.Session+":."+background, "-l", `i=0; while [ "$i" -lt 200 ]; do printf 'PUBLIC_OUTPUT_%s\n' "$i"; i=$((i+1)); sleep 0.002; done`)
	f.command("send-keys", "-t", f.options.Session+":."+background, "Enter")
	f.command("dump-state", "-t", f.options.Session)
	count := func() (int, int) {
		starts, ends := 0, 0
		for _, p := range paths {
			data, _ := os.ReadFile(p)
			starts += strings.Count(string(data), "START")
			ends += strings.Count(string(data), "END")
		}
		return starts, ends
	}
	until := time.Now().Add(time.Second)
	for {
		n, _ := count()
		if n >= 2 {
			break
		}
		if time.Now().After(until) {
			t.Fatal("actual background helper pressure absent")
		}
		time.Sleep(time.Millisecond)
	}
	time.Sleep(50 * time.Millisecond)
	if n, done := count(); n != 2 || done != 0 {
		t.Fatalf("bounded background pressure differs: started=%d finished=%d", n, done)
	}
	at := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	next, err := peer.Checkpoint(ctx)
	cancel()
	capture := time.Since(at)
	if err != nil {
		t.Fatal("foreground checkpoint blocked", err)
	}
	if next.Header().Scope != scope {
		t.Fatal("original foreground scope changed")
	}
	ackInputClient(t, peer, next)
	next.Release()
	at = time.Now()
	ctx, cancel = context.WithTimeout(context.Background(), 250*time.Millisecond)
	_, err = peer.SubmitText(ctx, "printf '\\033[HBACKGROUND_INPUT_%s\\n' LIVE\r")
	cancel()
	input := time.Since(at)
	if err != nil {
		t.Fatal("foreground input blocked", err)
	}
	at = time.Now()
	out := string(f.command("display-message", "-p", "-t", f.options.Session, "#(printf PUBLIC_FOREGROUND)"))
	control := time.Since(at)
	if !strings.Contains(out, "PUBLIC_FOREGROUND") {
		t.Fatal("foreground format result absent")
	}
	if n, done := count(); n != 2 || done != 0 {
		t.Fatal("helper pressure ended before foreground requests")
	}
	t.Logf("panes=2 active_helpers=2 helper_delay_ms=700 output_rows=200 checkpoint_us=%d input_us=%d foreground_format_us=%d", capture.Microseconds(), input.Microseconds(), control.Microseconds())
	if capture > 250*time.Millisecond || input > 250*time.Millisecond || control > 250*time.Millisecond {
		t.Fatal("background helpers starved foreground")
	}
	until = time.Now().Add(2 * time.Second)
	for {
		_, n := count()
		if n == 2 {
			break
		}
		if time.Now().After(until) {
			t.Fatal("original helpers did not finish")
		}
		time.Sleep(2 * time.Millisecond)
	}
	// A subsequent real render admits the previously refused third command.
	f.command("dump-state", "-t", f.options.Session)
	until = time.Now().Add(2 * time.Second)
	for {
		n, done := count()
		if n == 3 && done == 3 {
			break
		}
		if time.Now().After(until) {
			t.Fatalf("deferred helper did not run once: started=%d finished=%d", n, done)
		}
		time.Sleep(2 * time.Millisecond)
	}
	waitPublicMarker(t, f, "BACKGROUND_INPUT_LIVE")
	endpointShellMarker(t, f, `test "$$" = "$ASD_BACKGROUND_PID" && printf '\033[HBACKGROUND_ORIGINAL\n'`, "BACKGROUND_ORIGINAL")
	for index, p := range paths {
		data, _ := os.ReadFile(p)
		if string(data) != "STARTEND" {
			t.Fatal(fmt.Sprintf("helper %d was duplicated or incomplete", index))
		}
	}
}
