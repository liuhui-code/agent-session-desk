//go:build !windows

package terminal_test

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Genuine private PTY/parser/Main. Only the fault artifact pauses the original
// parser mutex; ordinary runtimes must fail to establish this test pressure.
func TestBusyBackgroundMetadataKeepsForegroundMainAndInputResponsive(t *testing.T) {
	binary := os.Getenv("ASD_METADATA_FAIRNESS_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated metadata/parser fault runtime required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	root := t.TempDir()
	ready, returned := filepath.Join(root, "ready"), filepath.Join(root, "returned")
	f := ownedWriterFixtureEnv(t, []string{"ASD_TEST_METADATA_READY=" + ready, "ASD_TEST_METADATA_RETURNED=" + returned})
	f.command("set-option", "-g", "-t", f.options.Session, "default-shell", "/bin/sh")
	f.command("set-option", "-g", "-t", f.options.Session, "set-clipboard", "on")
	f.command("split-window", "-h", "-d", "-t", f.options.Session)
	background := ""
	for _, pane := range strings.Fields(string(f.command("list-panes", "-t", f.options.Session, "-F", "#{pane_id}"))) {
		id, err := strconv.Atoi(strings.TrimPrefix(pane, "%"))
		if err != nil {
			t.Fatal("invalid owned pane identity")
		}
		if id != f.options.Pane {
			background = pane
		}
	}
	if background == "" {
		t.Fatal("background pane absent")
	}
	endpointShellMarker(t, f, `ASD_METADATA_PID=$$; printf '\033[HMETADATA_BASE\n'`, "METADATA_BASE")
	peer, first := viewportClient(t, f)
	scope := first.Header().Scope
	f.command("send-keys", "-t", f.options.Session+":."+background, "-l", `printf '\033[?1049h\033[?1003h\033]52;c;UFVCTElDX0JHX0NMSVA=\007\035'`)
	f.command("send-keys", "-t", f.options.Session+":."+background, "Enter")
	until := time.Now().Add(2 * time.Second)
	for {
		if data, err := os.ReadFile(ready); err == nil {
			if strings.TrimSpace(string(data)) != strings.TrimPrefix(background, "%") {
				t.Fatal("wrong pane held")
			}
			break
		}
		if time.Now().After(until) {
			t.Fatal("actual parser pressure not established")
		}
		time.Sleep(time.Millisecond)
	}
	// The original housekeeping interval is 100ms. Reach it while the original
	// background parser still holds its 900ms bounded pause.
	time.Sleep(150 * time.Millisecond)
	if _, err := os.Stat(returned); !os.IsNotExist(err) {
		t.Fatal("pressure ended before measurement")
	}
	at := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	next, err := peer.Checkpoint(ctx)
	cancel()
	capture := time.Since(at)
	if err != nil {
		t.Fatal("foreground checkpoint failed", err)
	}
	if next.Header().Scope != scope {
		t.Fatal("original foreground scope changed")
	}
	ackInputClient(t, peer, next)
	next.Release()
	at = time.Now()
	ctx, cancel = context.WithTimeout(context.Background(), 250*time.Millisecond)
	_, err = peer.SubmitText(ctx, "printf '\\033[HMETADATA_INPUT_%s\\n' LIVE\r")
	cancel()
	input := time.Since(at)
	if err != nil {
		t.Fatal("foreground native input blocked", err)
	}
	at = time.Now()
	if out := string(f.command("display-message", "-p", "-t", f.options.Session, "PUBLIC_METADATA_CONTROL")); !strings.Contains(out, "PUBLIC_METADATA_CONTROL") {
		t.Fatal("independent control failed")
	}
	control := time.Since(at)
	if capture <= 250*time.Millisecond {
		if _, err := os.Stat(returned); !os.IsNotExist(err) {
			t.Fatalf("pressure ended during measured requests: checkpoint_us=%d input_us=%d control_us=%d", capture.Microseconds(), input.Microseconds(), control.Microseconds())
		}
	}
	t.Logf("measurements checkpoint_us=%d input_us=%d control_us=%d", capture.Microseconds(), input.Microseconds(), control.Microseconds())
	waitPublicMarker(t, f, "METADATA_INPUT_LIVE")
	until = time.Now().Add(2 * time.Second)
	for {
		if _, err := os.Stat(returned); err == nil {
			break
		}
		if time.Now().After(until) {
			t.Fatal("owned parser did not retire")
		}
		time.Sleep(time.Millisecond)
	}
	// Original housekeeping consumes the deferred one-shot after unlock. This
	// verifies server paste state only; no OS clipboard or host API is called.
	until = time.Now().Add(2 * time.Second)
	for {
		if body, err := f.attempt("show-buffer", "-t", f.options.Session); err == nil && strings.TrimSpace(string(body)) == "PUBLIC_BG_CLIP" {
			break
		}
		if time.Now().After(until) {
			t.Fatal("deferred clipboard payload lost")
		}
		time.Sleep(20 * time.Millisecond)
	}
	mode := string(f.command("display-message", "-p", "-t", f.options.Session+":."+background, "#{mouse_any_flag}|#{alternate_on}"))
	if !strings.Contains(mode, "1|1") {
		pair := strings.TrimSpace(mode)
		if pair != "0|0" && pair != "0|1" && pair != "1|0" && pair != "1|1" {
			pair = "unrecognized"
		}
		t.Fatalf("deferred background modes differ: recognized_public_pair=%s", pair)
	}
	endpointShellMarker(t, f, `test "$$" = "$ASD_METADATA_PID" && printf '\033[HMETADATA_ORIGINAL\n'`, "METADATA_ORIGINAL")
	t.Logf("panes=2 parser_hold_ms=900 housekeeping_wait_ms=150 checkpoint_us=%d input_us=%d control_us=%d original_scope_and_shell=true deferred_server_clipboard_and_mouse_mode=true", capture.Microseconds(), input.Microseconds(), control.Microseconds())
	if capture > 250*time.Millisecond || input > 250*time.Millisecond || control > 250*time.Millisecond {
		t.Fatal("background metadata blocked foreground Main")
	}
}
