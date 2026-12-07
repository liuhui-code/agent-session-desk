//go:build !windows

package terminal_test

import (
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

// One actual background-pane CONTROL format, shared Main, foreground view and
// original native shell. The command is finite and writes only public markers
// in its owned directory. No Agent, user files, clipboard or Windows claims.
func TestControlShellFormatDoesNotBlockSiblingPaneAndExecutesOnce(t *testing.T) {
	exerciseSlowControlFormat(t, os.Getenv("ASD_CONTROL_SHELL_BACKEND"), false)
}

func TestControlCheckedSlowExpansionKeepsSiblingResponsiveAndCommitsOnce(t *testing.T) {
	exerciseSlowControlFormat(t, os.Getenv("ASD_CHECKED_FORMAT_BACKEND"), true)
}

func TestLegacyCheckedSlowExpansionKeepsSiblingResponsiveAndCommitsOnce(t *testing.T) {
	exerciseSlowControlFormat(t, os.Getenv("ASD_LEGACY_CHECKED_BACKEND"), true, true)
}

func exerciseSlowControlFormat(t *testing.T, binary string, checked bool, raw ...bool) {
	legacy := len(raw) > 0 && raw[0]
	t.Helper()
	if binary == "" {
		t.Skip("explicit isolated shell-format runtime required")
	}
	t.Setenv("ASD_CONTROL_RECORDS_BACKEND", binary)
	f, control, reader := controlRecordsFixture(t)
	f.command("set-option", "-g", "-t", f.options.Session, "default-shell", "/bin/sh")
	f.command("split-window", "-h", "-d", "-t", f.options.Session)
	var background string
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
		t.Fatal("background pane was not established")
	}
	endpointShellMarker(t, f, `ASD_FORMAT_SHELL_PID=$$; printf '\033[HFORMAT_SHELL_BASE'`, "FORMAT_SHELL_BASE")
	peer, first := viewportClient(t, f)
	scope := first.Header().Scope
	if _, err := io.WriteString(control, "display-message -p 'PUBLIC_CONTROL_BASE'\n"); err != nil {
		t.Fatal("baseline control write failed")
	}
	if failed, body, err := formatControlReply(reader); err != nil || failed || strings.Count(body, "\nPUBLIC_CONTROL_BASE\n") != 1 {
		t.Fatalf("baseline control result failed: error=%v failed=%t bytes=%d", err, failed, len(body))
	}
	root := t.TempDir()
	entered, count := filepath.Join(root, "entered"), filepath.Join(root, "count")
	command := fmt.Sprintf("display-message -p -t %s '#(printf X >> %s; printf ready > %s; sleep 0.7; printf PUBLIC_SHELL_RESULT)'\n", background, count, entered)
	if checked {
		command = fmt.Sprintf("set-option -gF -t %s @public_slow '#(printf X >> %s; printf ready > %s; sleep 0.7; printf PUBLIC_SHELL_RESULT)'\n", background, count, entered)
	}
	type outcome struct {
		body []byte
		err  error
	}
	var rawReply chan outcome
	if legacy {
		rawReply = make(chan outcome, 1)
		script := fmt.Sprintf("#(printf X >> %s; printf ready > %s; sleep 0.7; printf PUBLIC_SHELL_RESULT)", count, entered)
		done := make(chan struct{})
		go func() {
			body, err := ownedRawFormatQuery(t, f, fmt.Sprintf("set-option -gF -t %s @public_slow '%s'", background, script))
			rawReply <- outcome{body, err}
			close(done)
		}()
		t.Cleanup(func() {
			select {
			case <-done:
			case <-time.After(11 * time.Second):
				t.Error("owned legacy expansion did not finish")
			}
		})
	} else if _, err := io.WriteString(control, command); err != nil {
		t.Fatal("owned format command was not submitted")
	}
	until := time.Now().Add(2 * time.Second)
	for {
		if _, err := os.Stat(entered); err == nil {
			break
		}
		if time.Now().After(until) {
			t.Fatal("actual format child did not enter controlled wait")
		}
		time.Sleep(time.Millisecond)
	}
	started := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	next, err := peer.Checkpoint(ctx)
	cancel()
	elapsed := time.Since(started)
	if err != nil {
		t.Fatal("sibling Main checkpoint failed", err)
	}
	if next.Header().Scope != scope {
		t.Fatal("format operation changed original foreground scope")
	}
	ackInputClient(t, peer, next)
	next.Release()
	started = time.Now()
	ctx, cancel = context.WithTimeout(context.Background(), 250*time.Millisecond)
	_, err = peer.SubmitText(ctx, "printf '\\033[HFORMAT_WHILE_%s\\n' WAITING\r")
	cancel()
	inputElapsed := time.Since(started)
	if err != nil {
		t.Fatal("sibling input blocked behind format helper", err)
	}
	waitPublicMarker(t, f, "FORMAT_WHILE_WAITING")
	started = time.Now()
	ordinary := string(f.command("display-message", "-p", "-t", f.options.Session, "PUBLIC_SIBLING_CONTROL"))
	controlElapsed := time.Since(started)
	if !strings.Contains(ordinary, "PUBLIC_SIBLING_CONTROL") || controlElapsed > 250*time.Millisecond {
		t.Fatalf("independent CONTROL blocked behind format helper: elapsed=%s", controlElapsed)
	}
	var failed bool
	var body string
	if legacy {
		result := <-rawReply
		if result.err != nil {
			t.Fatalf("legacy expansion failed: error=%v bytes=%d", result.err, len(result.body))
		}
	} else {
		failed, body, err = formatControlReply(reader)
	}
	if checked && err == nil && !failed {
		if _, err = io.WriteString(control, "display-message -p '#{@public_slow}'\n"); err == nil {
			failed, body, err = formatControlReply(reader)
		}
	}
	if err != nil || failed || strings.Count(body, "\nPUBLIC_SHELL_RESULT\n") != 1 {
		t.Fatalf("one-shot format lost its actual result: error=%v failed=%t bytes=%d begin=%d end=%d capture_us=%d", err, failed, len(body), strings.Count(body, "%begin "), strings.Count(body, "%end "), elapsed.Microseconds())
	}
	data, err := os.ReadFile(count)
	if err != nil || string(data) != "X" {
		t.Fatal("format shell command was executed more than once", err)
	}
	ctx, cancel = context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, err = peer.SubmitText(ctx, "test \"$$\" = \"$ASD_FORMAT_SHELL_PID\" && printf '\\033[HFORMAT_SHELL_ORIGINAL_%s\\n' PID\r"); err != nil {
		t.Fatal("foreground native input failed", err)
	}
	waitPublicMarker(t, f, "FORMAT_SHELL_ORIGINAL_PID")
	t.Logf("panes=2 finite_shell_wait_ms=700 sibling_main_capture_us=%d sibling_input_us=%d independent_control_us=%d actual_shell_executions=1 original_scope=true", elapsed.Microseconds(), inputElapsed.Microseconds(), controlElapsed.Microseconds())
	if elapsed > 250*time.Millisecond {
		t.Fatalf("synchronous background format blocked sibling Main for %s", elapsed)
	}
}
