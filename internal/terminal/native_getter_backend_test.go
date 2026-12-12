//go:build !windows

package terminal_test

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Delays only the existing native-getter boundary on an owned background PID.
// Real AUTH/Main/PTY/format dispatch, synthetic delay; not a Windows OS claim.
func TestSlowNativeFormatGetterKeepsSiblingPaneAndControlResponsive(t *testing.T) {
	f, control, reader, background, entered := nativeGetterFixture(t, 700)
	endpointShellMarker(t, f, `ASD_GETTER_PID=$$; printf '\033[HGETTER_BASE\n'`, "GETTER_BASE")
	peer, first := viewportClient(t, f)
	scope := first.Header().Scope
	if _, err := fmt.Fprintf(control, "display-message -p -t %s '#{pane_current_path}'\n", background); err != nil {
		t.Fatal(err)
	}
	waitNativeGetterEntered(t, entered)
	at := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	next, err := peer.Checkpoint(ctx)
	cancel()
	captureTime := time.Since(at)
	if err != nil || next.Header().Scope != scope {
		t.Fatal("native getter changed or blocked original sibling view", err)
	}
	ackInputClient(t, peer, next)
	next.Release()
	at = time.Now()
	ctx, cancel = context.WithTimeout(context.Background(), 250*time.Millisecond)
	_, err = peer.SubmitText(ctx, "printf '\\033[HGETTER_WHILE_%s\\n' WAITING\r")
	cancel()
	inputTime := time.Since(at)
	if err != nil {
		t.Fatal("native getter blocked original sibling input", err)
	}
	waitPublicMarker(t, f, "GETTER_WHILE_WAITING")
	at = time.Now()
	text := f.command("display-message", "-p", "-t", f.options.Session, "PUBLIC_GETTER_CONTROL")
	controlTime := time.Since(at)
	if !strings.Contains(string(text), "PUBLIC_GETTER_CONTROL") || controlTime > 250*time.Millisecond {
		t.Fatal("native getter blocked independent control", controlTime)
	}
	if failed, _, err := metadataControlReply(reader); err != nil || failed {
		t.Fatal("original format request did not finish once", err)
	}
	endpointShellMarker(t, f, `test "$$" = "$ASD_GETTER_PID" && printf '\033[HGETTER_ORIGINAL_SHELL\n'`, "GETTER_ORIGINAL_SHELL")
	t.Logf("native_delay_ms=700 capture_us=%d input_us=%d control_us=%d original_scope=true original_shell=true", captureTime.Microseconds(), inputTime.Microseconds(), controlTime.Microseconds())
	if captureTime > 250*time.Millisecond {
		t.Fatal("native getter occupied Main during background wait", captureTime)
	}
}

func nativeGetterFixture(t *testing.T, delay int) (writerFixture, net.Conn, *bufio.Reader, string, string) {
	t.Helper()
	binary := os.Getenv("ASD_NATIVE_GETTER_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated native-getter boundary-delay runtime required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	root := t.TempDir()
	arm, entered := filepath.Join(root, "arm"), filepath.Join(root, "entered")
	f := ownedWriterFixtureEnv(t, []string{"ASD_TEST_GETTER_ARM=" + arm, "ASD_TEST_GETTER_ENTERED=" + entered})
	f.command("set-option", "-g", "-t", f.options.Session, "default-shell", "/bin/sh")
	f.command("split-window", "-h", "-d", "-t", f.options.Session)
	var background string
	var pid uint64
	for _, row := range strings.Fields(string(f.command("list-panes", "-t", f.options.Session, "-F", "#{pane_id}:#{pane_pid}"))) {
		pane, rawPID, ok := strings.Cut(row, ":")
		id, err := strconv.Atoi(strings.TrimPrefix(pane, "%"))
		if !ok || err != nil {
			t.Fatal("invalid owned pane identity")
		}
		if id != f.options.Pane {
			background = pane
			pid, err = strconv.ParseUint(rawPID, 10, 32)
			if err != nil || pid == 0 {
				t.Fatal("invalid original native PID")
			}
		}
	}
	if background == "" {
		t.Fatal("owned background pane absent")
	}
	if err := os.WriteFile(arm, []byte(fmt.Sprintf("%d %d", pid, delay)), 0600); err != nil {
		t.Fatal(err)
	}
	control, reader := nativeGetterControl(t, f)
	return f, control, reader, background, entered
}

func nativeGetterControl(t *testing.T, f writerFixture) (net.Conn, *bufio.Reader) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	control, err := f.dial(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { control.Close() })
	control.SetDeadline(time.Now().Add(15 * time.Second))
	reader := bufio.NewReader(control)
	if _, err := fmt.Fprintf(control, "AUTH %s\n", f.options.Key); err != nil {
		t.Fatal("owned auth write failed")
	}
	if line, err := reader.ReadString('\n'); err != nil || line != "OK\n" {
		t.Fatal("owned authentication failed")
	}
	if _, err := io.WriteString(control, "CONTROL\n"); err != nil {
		t.Fatal(err)
	}
	if line, err := reader.ReadString('\n'); err != nil || line != "\n" {
		t.Fatal("owned control not ready")
	}
	return control, reader
}

func waitNativeGetterEntered(t *testing.T, path string) {
	t.Helper()
	until := time.Now().Add(2 * time.Second)
	for {
		if _, err := os.Stat(path); err == nil {
			return
		}
		if time.Now().After(until) {
			t.Fatal("owned native getter did not reach boundary")
		}
		time.Sleep(time.Millisecond)
	}
}

func TestNativeFormatTimeoutRepliesOnceWhileNativeCallStillRetainsItsSlot(t *testing.T) {
	f, control, reader, background, entered := nativeGetterFixture(t, 3500)
	at := time.Now()
	if _, err := fmt.Fprintf(control, "display-message -p -t %s '#{pane_current_path}'\n", background); err != nil {
		t.Fatal(err)
	}
	waitNativeGetterEntered(t, entered)
	failed, body, err := metadataControlReply(reader)
	elapsed := time.Since(at)
	if err != nil || !failed || !strings.Contains(body, "request timed out") {
		t.Fatalf("native deadline did not yield one typed refusal: error=%v failed=%t bytes=%d", err, failed, len(body))
	}
	if elapsed > 3300*time.Millisecond {
		t.Fatal("caller waited for the overdue native function to return", elapsed)
	}
	busyAt := time.Now()
	if _, err := fmt.Fprintf(control, "display-message -p -t %s '#{pane_current_path}'\n", background); err != nil {
		t.Fatal(err)
	}
	if failed, body, err := metadataControlReply(reader); err != nil || !failed || !strings.Contains(body, "pane busy") || time.Since(busyAt) > 250*time.Millisecond {
		t.Fatal("timed-out native function lost its original pane permit or queued another call", err)
	}
	if _, err := io.WriteString(control, "display-message -p PUBLIC_AFTER_NATIVE_TIMEOUT\n"); err != nil {
		t.Fatal(err)
	}
	if failed, body, err := metadataControlReply(reader); err != nil || failed || strings.Count(body, "\nPUBLIC_AFTER_NATIVE_TIMEOUT\n") != 1 {
		t.Fatal("timed-out worker blocked next independent command", err)
	}
	// The controlled native call returns at 3.5s. Its late Complete must not
	// publish a second error into this same connection's next command.
	time.Sleep(700 * time.Millisecond)
	if _, err := fmt.Fprintf(control, "display-message -p -t %s '#{pane_current_path}'\n", background); err != nil {
		t.Fatal(err)
	}
	if failed, _, err := metadataControlReply(reader); err != nil || failed {
		t.Fatal("late completion polluted the next original-pane reply or retained slot", err)
	}
	t.Logf("native_delay_ms=3500 caller_timeout_ms=%d late_completion_not_published=true original_pane=%d", elapsed.Milliseconds(), f.options.Pane)
}

func TestDeletedNativeGetterCannotPublishLateResultOrRevivePane(t *testing.T) {
	f, control, reader, background, entered := nativeGetterFixture(t, 700)
	other, replies := nativeGetterControl(t, f)
	endpointShellMarker(t, f, `ASD_GETTER_DELETE_PID=$$; printf '\033[HGETTER_DELETE_BASE\n'`, "GETTER_DELETE_BASE")
	if _, err := fmt.Fprintf(control, "display-message -p -t %s '#{pane_current_path}'\n", background); err != nil {
		t.Fatal(err)
	}
	waitNativeGetterEntered(t, entered)
	at := time.Now()
	if _, err := fmt.Fprintf(other, "kill-pane -t %s\n", background); err != nil {
		t.Fatal(err)
	}
	if failed, _, err := metadataControlReply(replies); err != nil || failed {
		t.Fatal("owned delete failed", err)
	}
	if failed, body, err := metadataControlReply(reader); err != nil || !failed || !strings.Contains(body, "target changed") {
		t.Fatal("deleted native observation was not invalidated", err)
	}
	elapsed := time.Since(at)
	if elapsed > 250*time.Millisecond {
		t.Fatal("deletion waited for native function", elapsed)
	}
	time.Sleep(750 * time.Millisecond)
	if _, err := io.WriteString(control, "display-message -p PUBLIC_AFTER_GETTER_DELETE\n"); err != nil {
		t.Fatal(err)
	}
	if failed, body, err := metadataControlReply(reader); err != nil || failed || strings.Count(body, "\nPUBLIC_AFTER_GETTER_DELETE\n") != 1 {
		t.Fatal("late native completion polluted next command", err)
	}
	for _, pane := range strings.Fields(string(f.command("list-panes", "-t", f.options.Session, "-F", "#{pane_id}"))) {
		if pane == background {
			t.Fatal("deleted background pane revived")
		}
	}
	endpointShellMarker(t, f, `test "$$" = "$ASD_GETTER_DELETE_PID" && printf '\033[HGETTER_DELETE_ORIGINAL\n'`, "GETTER_DELETE_ORIGINAL")
	t.Logf("native_delay_ms=700 delete_cancel_us=%d late_result=false original_shell=true", elapsed.Microseconds())
}

func TestNativeFormatMultipleObservationsShareOneWorkspaceAndKeepOrder(t *testing.T) {
	_, control, reader, background, _ := nativeGetterFixture(t, 700)
	if _, err := fmt.Fprintf(control, "display-message -p -t %s '#{pane_current_command}|#{pane_current_path}|#{pane_current_path}'\n", background); err != nil {
		t.Fatal(err)
	}
	failed, body, err := metadataControlReply(reader)
	if err != nil || failed {
		t.Fatal("sequential native reads exhausted/reused the wrong job workspace", err)
	}
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "shell|") {
			parts := strings.Split(line, "|")
			if len(parts) == 3 && parts[1] != "" && parts[1] == parts[2] {
				return
			}
		}
	}
	t.Fatal("native observations lost original variable order or repeated path value")
}
