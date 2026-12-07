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

func TestControlFormatJobsCancelDeletedPaneAndRefuseConcurrentHelper(t *testing.T) {
	binary := os.Getenv("ASD_FORMAT_JOBS_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated format-job runtime required")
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
		t.Fatal("no owned background pane")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	other, err := f.dial(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	other.SetDeadline(time.Now().Add(5 * time.Second))
	r := bufio.NewReader(other)
	fmt.Fprintf(other, "AUTH %s\n", f.options.Key)
	if ack, err := r.ReadString('\n'); err != nil || ack != "OK\n" {
		t.Fatal("second auth failed")
	}
	io.WriteString(other, "CONTROL\n")
	if ack, err := r.ReadString('\n'); err != nil || ack != "\n" {
		t.Fatal("second CONTROL failed")
	}
	root := t.TempDir()
	entered, unexpected := filepath.Join(root, "entered"), filepath.Join(root, "unexpected")
	fmt.Fprintf(control, "display-message -p -t %s '#(printf READY > %s; sleep 2; printf TOO_LATE)'\n", background, entered)
	until := time.Now().Add(time.Second)
	for {
		if _, err := os.Stat(entered); err == nil {
			break
		}
		if time.Now().After(until) {
			t.Fatal("owned helper did not start")
		}
		time.Sleep(time.Millisecond)
	}
	fmt.Fprintf(other, "display-message -p -t %s '#(printf BAD > %s)'\n", background, unexpected)
	if failed, body, err := formatControlReply(r); err != nil || !failed || !strings.Contains(body, "terminal format pane busy") {
		t.Fatal("same-pane concurrent native helper was not refused", err)
	}
	if _, err := fmt.Fprintf(other, "kill-pane -t %s\n", background); err != nil {
		t.Fatal(err)
	}
	if failed, _, err := formatControlReply(r); err != nil || failed {
		t.Fatal("owned background pane deletion failed", err)
	}
	if failed, body, err := formatControlReply(reader); err != nil || !failed || !strings.Contains(body, "terminal format target changed") || strings.Contains(body, "\nTOO_LATE\n") {
		t.Fatalf("deleted pane response: error=%v failed=%t bytes=%d target_changed=%t stale_result_line=%t", err, failed, len(body), strings.Contains(body, "target changed"), strings.Contains(body, "\nTOO_LATE\n"))
	}
	if _, err := os.Stat(unexpected); !os.IsNotExist(err) {
		t.Fatal("refused helper executed", err)
	}
	io.WriteString(control, "display-message -p 'PUBLIC_AFTER_DELETE'\n")
	if failed, body, err := formatControlReply(reader); err != nil || failed || !strings.Contains(body, "\nPUBLIC_AFTER_DELETE\n") {
		t.Fatal("job failure poisoned next generation", err)
	}
	endpointShellMarker(t, f, `printf '\033[HJOB_SIBLING_%s' ALIVE`, "JOB_SIBLING_ALIVE")
}

// Actual CONTROL parser, fixed worker, Main observations and owned auxiliary
// shell. Only public synthetic markers; no user Agent or Windows execution.
func TestControlFormatJobsPreserveLazyEvaluationAndOccurrences(t *testing.T) {
	binary := os.Getenv("ASD_FORMAT_JOBS_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated format-job runtime required")
	}
	t.Setenv("ASD_CONTROL_RECORDS_BACKEND", binary)
	_, control, reader := controlRecordsFixture(t)
	count := filepath.Join(t.TempDir(), "count")
	literal := filepath.Join(t.TempDir(), "literal")
	if err := os.WriteFile(literal, []byte("#{pane_id}"), 0600); err != nil {
		t.Fatal(err)
	}
	for index, tc := range []struct{ format, result, count string }{
		{fmt.Sprintf("#{?#{==:1,0},#(printf BAD >> %s),LAZY_OK}", count), "LAZY_OK", ""},
		{fmt.Sprintf("#(printf X >> %s; printf A)#(printf X >> %s; printf B)", count, count), "AB", "XX"},
		{fmt.Sprintf("#(cat %s)", literal), `#{pane_id}`, "XX"},
		{"#(exit 7)NONZERO_OK", "NONZERO_OK", "XX"},
	} {
		if _, err := fmt.Fprintf(control, "display-message -p '%s'\n", tc.format); err != nil {
			t.Fatal(err)
		}
		failed, body, err := formatControlReply(reader)
		if err != nil || failed || strings.Count(body, "\n"+tc.result+"\n") != 1 {
			t.Fatalf("original lazy/literal semantics lost: case=%d error=%v failed=%t bytes=%d", index, err, failed, len(body))
		}
		data, err := os.ReadFile(count)
		if (err != nil && !os.IsNotExist(err)) || string(data) != tc.count {
			t.Fatal("format occurrence skipped, replayed or eagerly evaluated", err)
		}
	}
}

func TestControlFormatJobsRefuseWholeResultsAndKeepOriginalConnection(t *testing.T) {
	binary := os.Getenv("ASD_FORMAT_JOBS_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated format-job runtime required")
	}
	t.Setenv("ASD_CONTROL_RECORDS_BACKEND", binary)
	f, control, reader := controlRecordsFixture(t)
	endpointShellMarker(t, f, `ASD_JOB_PID=$$; printf '\033[HJOB_READY'`, "JOB_READY")
	after := filepath.Join(t.TempDir(), "after-timeout")
	for _, tc := range []struct{ script, reason string }{
		{"yes P | head -c 70000", "terminal format shell output limit"},
		{fmt.Sprintf("sleep 3.5; printf UNEXPECTED > %s", after), "terminal format request timed out"},
	} {
		at := time.Now()
		if _, err := fmt.Fprintf(control, "display-message -p '#(%s)'\n", tc.script); err != nil {
			t.Fatal(err)
		}
		failed, body, err := formatControlReply(reader)
		if err != nil || !failed || strings.Count(body, "%begin ") != 1 || strings.Count(body, "%error ") != 1 || strings.Contains(body, "%end ") || !strings.Contains(body, tc.reason) {
			t.Fatalf("helper failure was not one whole typed error: error=%v failed=%t bytes=%d", err, failed, len(body))
		}
		if elapsed := time.Since(at); elapsed > 4*time.Second {
			t.Fatalf("helper exceeded absolute job deadline: %s", elapsed)
		}
		if _, err := io.WriteString(control, "display-message -p 'PUBLIC_AFTER_JOB_ERROR'\n"); err != nil {
			t.Fatal(err)
		}
		if failed, body, err := formatControlReply(reader); err != nil || failed || !strings.Contains(body, "\nPUBLIC_AFTER_JOB_ERROR\n") {
			t.Fatal("original command connection did not recover", err)
		}
	}
	// The timed-out owned helper must not run its delayed side effect. No
	// signal is sent by this observer, and the original shell is not replaced.
	time.Sleep(700 * time.Millisecond)
	if _, err := os.Stat(after); !os.IsNotExist(err) {
		t.Fatal("timed-out helper continued its owned script", err)
	}
	endpointShellMarker(t, f, `test "$$" = "$ASD_JOB_PID" && printf '\033[HJOB_ORIGINAL_%s' PID`, "JOB_ORIGINAL_PID")
}
