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
	"strings"
	"testing"
	"time"
)

func ownedRawFormatQuery(t *testing.T, f writerFixture, command string) ([]byte, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, err := f.dial(ctx)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	r := bufio.NewReader(c)
	if _, err = fmt.Fprintf(c, "AUTH %s\n", f.options.Key); err != nil {
		return nil, err
	}
	if ack, err := r.ReadString('\n'); err != nil || ack != "OK\n" {
		return nil, fmt.Errorf("owned raw AUTH failed")
	}
	if _, err = fmt.Fprintln(c, command); err != nil {
		return nil, err
	}
	if tcp, ok := c.(*net.TCPConn); ok {
		if err = tcp.CloseWrite(); err != nil {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("owned TCP fixture required")
	}
	data, err := io.ReadAll(io.LimitReader(r, 65537))
	if len(data) > 65536 {
		return nil, fmt.Errorf("fixture reply exceeded bound")
	}
	return data, err
}

func TestLegacyFormatsCoexistWithFourControlClientsAndRefuseWholeFailures(t *testing.T) {
	binary := os.Getenv("ASD_LEGACY_FORMAT_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated legacy-format runtime required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	for range 4 {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		c, err := f.dial(ctx)
		cancel()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		c.SetDeadline(time.Now().Add(15 * time.Second))
		r := bufio.NewReader(c)
		if _, err = fmt.Fprintf(c, "AUTH %s\n", f.options.Key); err != nil {
			t.Fatal(err)
		}
		if ack, err := r.ReadString('\n'); err != nil || ack != "OK\n" {
			t.Fatal("real CONTROL auth failed")
		}
		if _, err = io.WriteString(c, "CONTROL\n"); err != nil {
			t.Fatal(err)
		}
		if ack, err := r.ReadString('\n'); err != nil || ack != "\n" {
			t.Fatal("real CONTROL start failed")
		}
	}
	// set-buffer writes only the owned backend's internal buffer stack.
	f.command("set-buffer", "-t", f.options.Session, "PUBLIC_BUFFER")
	for _, kind := range []string{"display-message", "list-windows", "list-panes", "list-clients", "list-buffers", "list-sessions"} {
		t.Run(kind, func(t *testing.T) {
			args := []string{kind}
			if kind != "list-sessions" {
				args = append(args, "-t", f.options.Session)
			}
			if kind == "display-message" {
				args = append(args, "-p")
			} else {
				args = append(args, "-F")
			}
			valid := append(append([]string{}, args...), "PUBLIC_LEGACY_FORMAT")
			var body []byte
			var err error
			if kind == "list-sessions" {
				// The forced Unix psmux fixture writes Windows-style registry
				// names; exercise actual authenticated session-info transport,
				// not its unrelated filesystem enumeration front end.
				body, err = ownedRawFormatQuery(t, f, "list-sessions -F 'PUBLIC_LEGACY_FORMAT'")
			} else {
				body, err = f.attempt(valid...)
			}
			if err != nil || !strings.Contains(string(body), "PUBLIC_LEGACY_FORMAT") {
				t.Fatalf("ordinary format unavailable with four real CONTROL clients: error=%v bytes=%d usage=%t no_server=%t invalid=%t", err, len(body), strings.Contains(string(body), "Usage"), strings.Contains(string(body), "no server"), strings.Contains(string(body), "invalid"))
			}
			if kind == "list-sessions" {
				body, err = ownedRawFormatQuery(t, f, "list-sessions -F '#{p9000:session_name}'")
			} else {
				body, err = f.attempt(append(args, "#{p9000:session_name}")...)
			}
			if !strings.Contains(string(body), "terminal format resource limit") || strings.Contains(string(body), "PUBLIC_LEGACY_FORMAT") {
				t.Fatalf("format limit was not one whole error: error=%v bytes=%d", err, len(body))
			}
		})
	}
	statusError, statusErr := ownedRawFormatQuery(t, f, "display-message '#{p9000:session_name}'")
	if statusErr != nil || !strings.Contains(string(statusError), "ERROR: terminal format resource limit") {
		t.Fatalf("non-printing format failure disappeared: error=%v bytes=%d", statusErr, len(statusError))
	}
	late := filepath.Join(t.TempDir(), "late")
	at := time.Now()
	body, err := f.attempt("display-message", "-p", "-t", f.options.Session, fmt.Sprintf("#(sleep 2.5; printf BAD > %s)", late))
	if !strings.Contains(string(body), "terminal format request timed out") || time.Since(at) > 3*time.Second {
		t.Fatalf("legacy deadline lost: error=%v bytes=%d elapsed=%s closed=%t timeout=%t eof=%t", err, len(body), time.Since(at), strings.Contains(string(body), "closed"), strings.Contains(string(body), "timed out"), strings.Contains(string(body), "response"))
	}
	time.Sleep(700 * time.Millisecond)
	if _, err := os.Stat(late); !os.IsNotExist(err) {
		t.Fatal("expired legacy helper continued", err)
	}
	value := string(f.command("display-message", "-p", "-t", f.options.Session, "#{l:\x01ERR\x01literal}"))
	if !strings.Contains(value, `\001ERR\001literal`) {
		t.Fatal("successful sentinel-like data became an error")
	}
	endpointShellMarker(t, f, `printf '\033[HLEGACY_AFTER_%s' ERROR`, "LEGACY_AFTER_ERROR")
}

func TestLegacyCLIFormatKeepsSiblingCaptureAndInputResponsive(t *testing.T) {
	binary := os.Getenv("ASD_LEGACY_FORMAT_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated legacy-format runtime required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	f.command("set-option", "-g", "-t", f.options.Session, "default-shell", "/bin/sh")
	f.command("split-window", "-h", "-d", "-t", f.options.Session)
	target := f.options.Session + ":.1"
	background := strings.TrimSpace(string(f.command("display-message", "-p", "-t", target, "#{pane_id}")))
	if !strings.HasPrefix(background, "%") || background == fmt.Sprint("%", f.options.Pane) {
		t.Fatal("background target not established")
	}
	endpointShellMarker(t, f, `ASD_LEGACY_FORMAT_PID=$$; printf '\033[HLEGACY_FORMAT_READY'`, "LEGACY_FORMAT_READY")
	peer, first := viewportClient(t, f)
	scope := first.Header().Scope
	root := t.TempDir()
	entered, count := filepath.Join(root, "entered"), filepath.Join(root, "count")
	format := fmt.Sprintf("#(printf X >> %s; printf READY > %s; sleep 0.7; printf LEGACY_RESULT)|#{pane_id}", count, entered)
	type outcome struct {
		body []byte
		err  error
	}
	result := make(chan outcome, 1)
	done := make(chan struct{})
	go func() {
		body, err := f.attempt("display-message", "-p", "-t", target, format)
		result <- outcome{body, err}
		close(done)
	}()
	t.Cleanup(func() {
		select {
		case <-done:
		case <-time.After(11 * time.Second):
			t.Error("owned CLI did not finish")
		}
	})
	until := time.Now().Add(2 * time.Second)
	for {
		if _, err := os.Stat(entered); err == nil {
			break
		}
		if time.Now().After(until) {
			t.Fatal("owned format did not enter wait")
		}
		time.Sleep(time.Millisecond)
	}
	at := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	next, err := peer.Checkpoint(ctx)
	cancel()
	captureElapsed := time.Since(at)
	if err != nil {
		t.Fatal("sibling checkpoint failed", err)
	}
	if next.Header().Scope != scope {
		t.Fatal("legacy format changed foreground scope")
	}
	ackInputClient(t, peer, next)
	next.Release()
	at = time.Now()
	ctx, cancel = context.WithTimeout(context.Background(), 250*time.Millisecond)
	_, err = peer.SubmitText(ctx, "printf '\\033[HLEGACY_WHILE_%s\\n' WAITING\r")
	cancel()
	inputElapsed := time.Since(at)
	if err != nil {
		t.Fatal("sibling input blocked", err)
	}
	waitPublicMarker(t, f, "LEGACY_WHILE_WAITING")
	got := <-result
	if got.err != nil || strings.TrimSpace(string(got.body)) != "LEGACY_RESULT|"+background {
		t.Fatalf("original CLI result/target lost: error=%v bytes=%d", got.err, len(got.body))
	}
	data, err := os.ReadFile(count)
	if err != nil || string(data) != "X" {
		t.Fatal("legacy helper replayed", err)
	}
	endpointShellMarker(t, f, `test "$$" = "$ASD_LEGACY_FORMAT_PID" && printf '\033[HLEGACY_ORIGINAL_%s' PID`, "LEGACY_ORIGINAL_PID")
	t.Logf("panes=2 helper_wait_ms=700 capture_us=%d input_us=%d one_execution=true original_identity=true", captureElapsed.Microseconds(), inputElapsed.Microseconds())
	if captureElapsed > 250*time.Millisecond {
		t.Fatalf("legacy format blocked Main for %s", captureElapsed)
	}
}
