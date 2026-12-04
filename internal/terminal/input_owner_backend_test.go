//go:build !windows

package terminal_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestInputOriginFailureIsVisibleAndKeepsOriginalShell(t *testing.T) {
	binary := os.Getenv("ASD_INPUT_FAULT_BACKEND")
	if binary == "" {
		t.Skip("set ASD_INPUT_FAULT_BACKEND to isolated fault-instrumented candidate")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	families := []string{"bytes", "named-keys", "paste", "text", "key", "literal-keys"}
	for _, fault := range []string{"SEND", "HANDLER"} {
		for _, family := range families {
			t.Run(strings.ToLower(fault)+"/"+family, func(t *testing.T) {
				inputOriginFailure(t, fault, family)
			})
		}
	}
}

func inputOriginFailure(t *testing.T, fault, family string) {
	t.Helper()
	f := ownedWriterFixture(t)
	ctx, stop := context.WithTimeout(context.Background(), 15*time.Second)
	defer stop()
	var raw net.Conn
	a, err := terminal.DialPSMux(ctx, func(ctx context.Context) (net.Conn, error) {
		c, e := f.dial(ctx)
		raw = c
		return c, e
	}, f.options)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	c, err := f.dial(ctx)
	if err != nil {
		t.Fatal(err)
	}
	b, err := terminal.OpenPSMux(ctx, c, f.options)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	send := func(client *terminal.PSMux, text string) {
		if err := client.SendText(ctx, text); err != nil {
			t.Fatal(err)
		}
		if err := client.SendKey(ctx, "Enter"); err != nil {
			t.Fatal(err)
		}
	}
	wait := func(client *terminal.PSMux, prefix string) {
		for {
			s, e := client.Next(ctx)
			if e != nil {
				t.Fatal(e)
			}
			if writerRowStarts(s, prefix) {
				return
			}
		}
	}
	send(b, `ASD_INPUT_PID=$$; ASD_INPUT_TOKEN=kept; unset ASD_GHOST; printf '\033[2J\033[HINPUT_BEFORE\n'`)
	wait(b, "INPUT_BEFORE")
	args := []string{"send-keys", "-t", f.options.Session, "-H"}
	for _, byte := range []byte("ASD_FAULT_" + fault) {
		args = append(args, fmt.Sprintf("%02x", byte))
	}
	f.command(args...)
	f.command("display-message", "-p", "-t", f.options.Session, "ASD_ARM_SYNC")
	// IPC completion precedes real handler execution; it is not Agent acceptance.
	switch family {
	case "bytes":
		_ = a.SendText(ctx, "not-delivered")
	case "named-keys":
		_ = a.SendKey(ctx, "Left")
	case "paste":
		_ = a.Paste(ctx, "not-delivered")
	default:
		command := map[string]string{
			"text": "send-text not-delivered",
			"key":  "send-key left",
			// -- deliberately bypasses upstream literal-byte coalescing.
			"literal-keys": "send-keys -l -- not-delivered",
		}[family]
		_ = raw.SetWriteDeadline(time.Now().Add(time.Second))
		_, _ = fmt.Fprintln(raw, command)
		_ = raw.SetWriteDeadline(time.Time{})
	}
	// A hard-failed owner must not execute following work on the original shell.
	_ = a.SendText(ctx, "ASD_GHOST=wrong\r")
	failureCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	for {
		_, e := a.Next(failureCtx)
		if errors.Is(e, context.DeadlineExceeded) {
			t.Fatal("input refusal was not reported to its originating connection")
		}
		if e != nil {
			if !strings.Contains(e.Error(), "input") || strings.Contains(e.Error(), "private synthetic") {
				_, probeErr := f.attempt("list-panes", "-t", f.options.Session, "-F", "#{pane_id}")
				t.Fatalf("unsafe or unclassified input failure; original backend probe succeeded: %t", probeErr == nil)
			}
			break
		}
	}
	if a.SendKey(ctx, "Enter") == nil {
		t.Fatal("failed origin retained input permission")
	}
	send(b, `test "$$" = "$ASD_INPUT_PID" && test -z "$ASD_GHOST" && printf '\033[HINPUT_AFTER_%s\n' "$ASD_INPUT_TOKEN"`)
	wait(b, "INPUT_AFTER_kept")
	t.Log("origin readonly failure; mixed legacy peer, original PID/non-exported state and absence of late input verified")
}
