//go:build !windows

package terminal_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// Unlike format replies, an original auxiliary layout can be <=8MiB. This
// isolated test reader retains that bound; no production wire limit changes.
func typedPreviewQuery(f writerFixture, command string) ([]byte, error) {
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
		return nil, fmt.Errorf("private preview AUTH failed")
	}
	if _, err = fmt.Fprintln(c, command); err != nil {
		return nil, err
	}
	tcp, ok := c.(*net.TCPConn)
	if !ok {
		return nil, fmt.Errorf("private TCP fixture required")
	}
	if err = tcp.CloseWrite(); err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(r, 8*1024*1024+1))
	if len(data) > 8*1024*1024 {
		return nil, fmt.Errorf("private preview exceeded producer bound")
	}
	return data, err
}

func TestNativeTypedPreviewBurstKeepsOriginalInputAndControlResponsive(t *testing.T) {
	binary := os.Getenv("ASD_TYPED_LAYOUT_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated no-fault runtime required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	endpointShellMarker(t, f, `ASD_TYPED_PID=$$; printf '\033[2J\033[HTYPED_BASE\n'`, "TYPED_BASE")
	f.command("set-option", "-g", "-t", f.options.Session, "default-shell", "/bin/sh")
	f.command("split-window", "-h", "-d", "-t", f.options.Session)
	background := 0
	for _, text := range strings.Fields(string(f.command("list-panes", "-t", f.options.Session, "-F", "#{pane_id}"))) {
		id, err := strconv.Atoi(strings.TrimPrefix(text, "%"))
		if err != nil {
			t.Fatal("private pane identity absent")
		}
		if id != f.options.Pane {
			background = id
		}
	}
	if background == 0 {
		t.Fatal("private sibling absent")
	}
	main, first := viewportClient(t, f)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	size, err := main.ResizeViewport(ctx, 500, 200)
	if err != nil || size.State != terminal.ViewportApplied {
		t.Fatal("private large viewport unavailable", err)
	}
	resized, err := main.Checkpoint(ctx)
	if err != nil {
		t.Fatal("large viewport baseline missing", err)
	}
	ackInputClient(t, main, resized)
	resized.Release()
	// Preserve the endpoint's active-pane contract. The auxiliary dump covers
	// both panes; original input stays on the existing active native binding.
	other := main
	_, err = other.SubmitText(ctx, "ASD_TYPED_COUNT=0\r")
	if err != nil {
		t.Fatal("private original setup failed", err)
	}
	wid := strings.TrimSpace(string(f.command("list-windows", "-t", f.options.Session, "-F", "#{window_id}")))
	command := "window-dump " + wid
	body, err := typedPreviewQuery(f, command)
	if err != nil {
		t.Fatal(err)
	}
	var count func(json.RawMessage) int
	count = func(raw json.RawMessage) int {
		var node struct {
			Rows, Cols int
			Children   []json.RawMessage
		}
		if json.Unmarshal(raw, &node) != nil {
			t.Fatal("private complete layout invalid")
		}
		cells := node.Rows * node.Cols
		for _, child := range node.Children {
			cells += count(child)
		}
		return cells
	}
	cells := count(body)
	if cells < 50000 || cells > 100000 {
		t.Fatalf("private large layout has %d cells", cells)
	}
	// Four one-shot query permits are intentional admission, not a Main
	// latency guarantee. Leave one for the independent control request.
	type result struct {
		bytes int
		err   error
	}
	results := make(chan result, 24)
	start := make(chan struct{})
	var joined sync.WaitGroup
	for range 3 {
		joined.Add(1)
		go func() {
			defer joined.Done()
			<-start
			for range 8 {
				body, err := typedPreviewQuery(f, command)
				if err == nil && (!json.Valid(body) || !strings.HasPrefix(strings.TrimSpace(string(body)), `{"type":"split",`)) {
					err = fmt.Errorf("private preview incomplete/refused")
				}
				results <- result{len(body), err}
			}
		}()
	}
	t.Cleanup(func() { joined.Wait() })
	close(start)
	var maxInput, maxControl time.Duration
	for n := 1; n <= 20; n++ {
		at := time.Now()
		deadline, stop := context.WithTimeout(context.Background(), 250*time.Millisecond)
		written, e := other.SubmitText(deadline, "test \"$$\" = \"$ASD_TYPED_PID\" && ASD_TYPED_COUNT=$((ASD_TYPED_COUNT+1)); printf '\\033[HTYPED_SIBLING_%s\\n' \"$ASD_TYPED_COUNT\"\r")
		stop()
		maxInput = max(maxInput, time.Since(at))
		if e != nil || written.State != terminal.InputWritten {
			t.Fatal("large preview blocked original input", e)
		}
		at = time.Now()
		raw, e := ownedRawFormatQuery(t, f, "display-message -p PUBLIC_TYPED_CONTROL")
		maxControl = max(maxControl, time.Since(at))
		if e != nil || strings.TrimSpace(string(raw)) != "PUBLIC_TYPED_CONTROL" || maxControl > 250*time.Millisecond {
			t.Logf("control_sample=%d reply_bytes=%d expected=%t resource_marker=%t format_marker=%t max_control_us=%d", n, len(raw), strings.TrimSpace(string(raw)) == "PUBLIC_TYPED_CONTROL", strings.TrimSpace(string(raw)) == "ERROR: terminal resource limit", strings.HasPrefix(string(raw), "ERROR: terminal format"), maxControl.Microseconds())
			t.Fatal("large preview blocked independent control", e)
		}
	}
	joined.Wait()
	for range 24 {
		if result := <-results; result.err != nil {
			t.Fatal("bounded preview burst failed", result.err, result.bytes)
		}
	}
	until := time.Now().Add(2 * time.Second)
	for {
		next, err := main.Checkpoint(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if next.Header().Scope != first.Header().Scope {
			next.Release()
			t.Fatal("preview replaced original pane/Run")
		}
		found := false
		for _, row := range next.Rows() {
			var text strings.Builder
			for _, run := range row.Runs {
				text.WriteString(run.Text)
			}
			found = found || strings.HasPrefix(text.String(), "TYPED_SIBLING_20")
		}
		ackInputClient(t, main, next)
		next.Release()
		if found {
			break
		}
		if time.Now().After(until) {
			t.Fatal("original pane did not execute exactly 20 inputs")
		}
		time.Sleep(time.Millisecond)
	}

	t.Logf("panes=2 cells=%d preview_workers=3 preview_requests=24 input_requests=20 control_requests=20 max_input_us=%d max_control_us=%d original_scope=true", cells, maxInput.Microseconds(), maxControl.Microseconds())
}
