//go:build !windows

package terminal_test

import (
	"bufio"
	"context"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func formatControlOutcome(r *bufio.Reader) (bool, error) {
	failed, _, err := formatControlReply(r)
	return failed, err
}

func formatControlReply(r *bufio.Reader) (bool, string, error) {
	var body strings.Builder
	for bytes := 0; bytes < 8192; {
		line, err := r.ReadString('\n')
		if err != nil {
			return false, body.String(), err
		}
		bytes += len(line)
		body.WriteString(line)
		if strings.HasPrefix(line, "%error ") {
			return true, body.String(), nil
		}
		if strings.HasPrefix(line, "%end ") {
			return false, body.String(), nil
		}
	}
	return false, body.String(), io.ErrShortBuffer
}

// Actual AUTH/CONTROL -> original Main formatter -> complete command response,
// plus a different live v2 connection to the same original shell. Public fixture
// input only; no Agent, clipboard or Windows execution.
func TestControlFormatRefusalPreservesOriginalPaneAndCommandConnection(t *testing.T) {
	binary := os.Getenv("ASD_CONTROL_FORMAT_BACKEND")
	if binary == "" {
		t.Skip("explicit fingerprinted format-budget runtime required")
	}
	t.Setenv("ASD_CONTROL_RECORDS_BACKEND", binary)
	f, control, reader := controlRecordsFixture(t)
	endpointShellMarker(t, f, `ASD_FORMAT_PID=$$; printf '\033[HFORMAT_READY'`, "FORMAT_READY")
	peer, first := viewportClient(t, f)
	scope := first.Header().Scope
	formats := []string{"#{e|+|f|1048576:1,2}",
		"#{=1:#{s|(a+)|" + strings.Repeat("$1", 128) + "|:" + strings.Repeat("a", 4096) + "}}"}
	for _, format := range formats {
		control.SetDeadline(time.Now().Add(time.Second))
		if _, err := io.WriteString(control, "display-message -p '"+format+"'\n"); err != nil {
			t.Fatal("controlled command was not submitted")
		}
		rejected, replyErr := formatControlOutcome(reader)
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		next, err := peer.Checkpoint(ctx)
		cancel()
		if err != nil {
			t.Fatal("one invalid CONTROL format ended original Main/pane", err)
		}
		if next.Header().Scope != scope {
			t.Fatal("format refusal changed original pane scope")
		}
		ackInputClient(t, peer, next)
		next.Release()
		if replyErr != nil || !rejected {
			t.Fatal("format resource failure was not one complete error response", replyErr)
		}
	}
	if _, err := io.WriteString(control, "display-message -p '#{=-2147483648:abc}'\n"); err != nil {
		t.Fatal("minimum trim command was not submitted")
	}
	if failed, body, err := formatControlReply(reader); err != nil || failed || !strings.Contains(body, "\nabc\n") {
		t.Fatal("minimum trim did not return its complete original value", err)
	}
	// Genuine data with the legacy error spelling must still be visually
	// escaped as successful data. Only the original operation's failure flag
	// can bypass that escaping; matching arbitrary visible text is unsafe.
	if _, err := io.WriteString(control, "display-message -p '#{l:\x01ERR\x01valid}'\n"); err != nil {
		t.Fatal("controlled literal command was not submitted")
	}
	failed, body, err := formatControlReply(reader)
	if err != nil || failed || !strings.Contains(body, `\001ERR\001valid`) {
		t.Fatal("literal data collided with the command failure marker", err)
	}
	if _, err := io.WriteString(control, "display-message -p 'FORMAT_AFTER_REFUSAL'\n"); err != nil {
		t.Fatal("format refusal closed otherwise usable command connection")
	}
	if rejected, err := formatControlOutcome(reader); err != nil || rejected {
		t.Fatal("ordinary command failed after refused format", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, err = peer.SubmitText(ctx, "test \"$$\" = \"$ASD_FORMAT_PID\" && printf '\\033[HFORMAT_ORIGINAL_%s' PID\r"); err != nil {
		t.Fatal("format refusal stopped original native input", err)
	}
	waitPublicMarker(t, f, "FORMAT_ORIGINAL_PID")
}
