//go:build !windows

package terminal_test

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Real private AUTH/Main/PTY. The fault artifact only pauses the original
// parser lock and marks Main entry; it never changes the command or its reply.
func TestDefaultPaneListingCannotBlockAnotherPane(t *testing.T) {
	binary := os.Getenv("ASD_DEFAULT_LISTING_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated parser-pressure runtime required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	root := t.TempDir()
	ready, returned, entered := filepath.Join(root, "ready"), filepath.Join(root, "returned"), filepath.Join(root, "entered")
	f := ownedWriterFixtureEnv(t, []string{"ASD_TEST_METADATA_READY=" + ready, "ASD_TEST_METADATA_RETURNED=" + returned, "ASD_TEST_LISTING_READY=" + entered})
	f.command("set-option", "-g", "-t", f.options.Session, "default-shell", "/bin/sh")
	f.command("split-window", "-h", "-d", "-t", f.options.Session)
	background := ""
	for _, pane := range strings.Fields(string(f.command("list-panes", "-t", f.options.Session, "-F", "#{pane_id}"))) {
		id, err := strconv.Atoi(strings.TrimPrefix(pane, "%"))
		if err != nil {
			t.Fatal("invalid owned pane")
		}
		if id != f.options.Pane {
			background = pane
		}
	}
	if background == "" {
		t.Fatal("background pane absent")
	}
	endpointShellMarker(t, f, `ASD_LISTING_PID=$$; printf '\033[HLISTING_BASE\n'`, "LISTING_BASE")
	peer, first := viewportClient(t, f)
	scope := first.Header().Scope
	waitFile := func(path string) {
		t.Helper()
		until := time.Now().Add(2 * time.Second)
		for {
			if _, err := os.Stat(path); err == nil {
				return
			}
			if time.Now().After(until) {
				t.Fatal("actual listing/parser pressure not established")
			}
			time.Sleep(time.Millisecond)
		}
	}
	f.command("send-keys", "-t", f.options.Session+":."+background, "-l", `printf '\035'`)
	f.command("send-keys", "-t", f.options.Session+":."+background, "Enter")
	waitFile(ready)
	type result struct {
		body    []byte
		err     error
		elapsed time.Duration
	}
	done := make(chan result, 1)
	go func() {
		at := time.Now()
		body, err := ownedRawFormatQuery(t, f, "list-panes")
		done <- result{body, err, time.Since(at)}
	}()
	consumed := false
	defer func() {
		if !consumed {
			select {
			case <-done:
			case <-time.After(6 * time.Second):
				t.Error("owned listing did not retire")
			}
		}
	}()
	waitFile(entered)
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
	_, err = peer.SubmitText(ctx, "printf '\\033[HLISTING_INPUT_%s\\n' LIVE\r")
	cancel()
	input := time.Since(at)
	if err != nil {
		t.Fatal("foreground native input blocked", err)
	}
	at = time.Now()
	f.command("display-message", "-p", "-t", f.options.Session, "PUBLIC_LISTING_CONTROL")
	control := time.Since(at)
	reply := <-done
	consumed = true
	t.Logf("panes=2 parser_hold_ms=900 checkpoint_us=%d input_us=%d control_us=%d listing_us=%d reply_bytes=%d", capture.Microseconds(), input.Microseconds(), control.Microseconds(), reply.elapsed.Microseconds(), len(reply.body))
	if capture > 250*time.Millisecond || input > 250*time.Millisecond || control > 250*time.Millisecond || reply.elapsed > 250*time.Millisecond {
		t.Fatal("default listing blocked foreground Main")
	}
	if reply.err != nil || strings.TrimSpace(string(reply.body)) != "ERROR: terminal format pane busy" {
		t.Fatal("busy listing was not a whole explicit refusal")
	}
	if _, err := os.Stat(returned); !os.IsNotExist(err) {
		t.Fatal("pressure ended before responsive requests")
	}
	if _, err := f.attempt("list-panes", "-t", f.options.Session); err == nil {
		t.Fatal("CLI reported a refused default listing as success")
	}
	ctx, cancel = context.WithTimeout(context.Background(), 250*time.Millisecond)
	controlPeer, err := f.dial(ctx)
	cancel()
	if err != nil {
		t.Fatal("CONTROL connection failed", err)
	}
	defer controlPeer.Close()
	controlPeer.SetDeadline(time.Now().Add(250 * time.Millisecond))
	reader := bufio.NewReader(controlPeer)
	fmt.Fprintf(controlPeer, "AUTH %s\n", f.options.Key)
	if ack, err := reader.ReadString('\n'); err != nil || ack != "OK\n" {
		t.Fatal("CONTROL authentication failed")
	}
	io.WriteString(controlPeer, "CONTROL\n")
	if ack, err := reader.ReadString('\n'); err != nil || ack != "\n" {
		t.Fatal("CONTROL start failed")
	}
	io.WriteString(controlPeer, "list-panes\n")
	var block strings.Builder
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatal("CONTROL refusal incomplete", err)
		}
		block.WriteString(line)
		if block.Len() > 8192 {
			t.Fatal("CONTROL refusal exceeded bound")
		}
		if strings.HasPrefix(line, "%end ") {
			t.Fatal("CONTROL listing refusal was successful")
		}
		if strings.HasPrefix(line, "%error ") {
			break
		}
	}
	if strings.Count(block.String(), "terminal format pane busy") != 1 || strings.Contains(block.String(), "[history") {
		t.Fatal("CONTROL emitted prefix or repeated refusal")
	}
	io.WriteString(controlPeer, "list-panes -s\n")
	if all := controlBlocks(t, reader, 1); !strings.Contains(all, background) || !strings.Contains(all, fmt.Sprintf("%%%d", f.options.Pane)) {
		t.Fatal("CONTROL all-pane metadata lost original identities")
	}

	waitPublicMarker(t, f, "LISTING_INPUT_LIVE")
	waitFile(returned)
	listing := string(f.command("list-panes", "-t", f.options.Session))
	if len(strings.Split(strings.TrimSpace(listing), "\n")) != 2 || strings.Count(listing, " (active)") != 1 || !strings.Contains(listing, background) {
		t.Fatal("healthy default listing lost panes or active marker")
	}
	if data := string(f.command("list-panes", "-t", f.options.Session, "-F", "ERROR: terminal format pane busy")); strings.Count(data, "ERROR: terminal format pane busy") != 2 {
		t.Fatal("custom format text was reclassified as an error")
	}
	endpointShellMarker(t, f, `test "$$" = "$ASD_LISTING_PID" && printf '\033[HLISTING_ORIGINAL\n'`, "LISTING_ORIGINAL")
}
