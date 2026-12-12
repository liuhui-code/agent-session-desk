//go:build !windows

package terminal_test

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Genuine CONTROL subscription, helper and Main. Only owned public markers.
func TestControlSubscriptionSlowExpansionKeepsMainAndInputResponsive(t *testing.T) {
	binary := os.Getenv("ASD_SUBSCRIPTION_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated subscription runtime required")
	}
	t.Setenv("ASD_CONTROL_RECORDS_BACKEND", binary)
	f, control, reader := controlRecordsFixture(t)
	f.command("set-option", "-g", "-t", f.options.Session, "default-shell", "/bin/sh")
	f.command("split-window", "-h", "-d", "-t", f.options.Session)
	endpointShellMarker(t, f, `ASD_SUBSCRIPTION_PID=$$; printf '\033[HSUBSCRIPTION_BASE\n'`, "SUBSCRIPTION_BASE")
	peer, first := viewportClient(t, f)
	scope := first.Header().Scope
	root := t.TempDir()
	entered, count := filepath.Join(root, "entered"), filepath.Join(root, "count")
	if _, err := fmt.Fprintf(control, "refresh-client -B 'public::#(printf X >> %s; printf ready > %s; sleep 0.7; printf PUBLIC_SUB_VALUE)'\n", count, entered); err != nil {
		t.Fatal(err)
	}
	until := time.Now().Add(2 * time.Second)
	for {
		if _, err := os.Stat(entered); err == nil {
			break
		}
		if time.Now().After(until) {
			t.Fatal("subscription helper did not enter")
		}
		time.Sleep(time.Millisecond)
	}
	started := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	next, err := peer.Checkpoint(ctx)
	cancel()
	elapsed := time.Since(started)
	if err != nil {
		t.Fatal("sibling checkpoint failed", err)
	}
	if next.Header().Scope != scope {
		t.Fatal("subscription changed foreground identity")
	}
	ackInputClient(t, peer, next)
	next.Release()
	started = time.Now()
	ctx, cancel = context.WithTimeout(context.Background(), 250*time.Millisecond)
	_, err = peer.SubmitText(ctx, "printf '\\033[HSUBSCRIPTION_INPUT_%s\\n' LIVE\r")
	cancel()
	input := time.Since(started)
	if err != nil {
		t.Fatal("foreground input blocked", err)
	}
	started = time.Now()
	ordinary := string(f.command("display-message", "-p", "-t", f.options.Session, "PUBLIC_SUB_CONTROL"))
	independent := time.Since(started)
	if !strings.Contains(ordinary, "PUBLIC_SUB_CONTROL") || independent > 250*time.Millisecond {
		t.Fatalf("independent control elapsed=%s", independent)
	}
	// Stop recurring work before its next one-second cadence; in-flight work
	// may retire but cannot publish into a replacement subscription.
	if _, err := io.WriteString(control, "refresh-client -B public:\n"); err != nil {
		t.Fatal(err)
	}
	controlBlocks(t, reader, 2)
	// The first evaluation is either complete already (RED) or cancelled by
	// unsubscribe (GREEN). Both must execute this original helper only once.
	time.Sleep(750 * time.Millisecond)
	data, err := os.ReadFile(count)
	if err != nil || string(data) != "X" {
		t.Fatal("subscription helper repeated", err)
	}
	waitPublicMarker(t, f, "SUBSCRIPTION_INPUT_LIVE")
	endpointShellMarker(t, f, `test "$$" = "$ASD_SUBSCRIPTION_PID" && printf '\033[HSUBSCRIPTION_ORIGINAL\n'`, "SUBSCRIPTION_ORIGINAL")
	t.Logf("panes=2 subscription_wait_ms=700 main_checkpoint_us=%d input_us=%d independent_control_us=%d helper_executions=1 original_scope=true", elapsed.Microseconds(), input.Microseconds(), independent.Microseconds())
	if elapsed > 250*time.Millisecond {
		t.Fatalf("subscription blocked Main: %s", elapsed)
	}
}

func TestControlSubscriptionPublishesCompletedHelperOnceAndRejectsLateReplacement(t *testing.T) {
	binary := os.Getenv("ASD_SUBSCRIPTION_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated subscription runtime required")
	}
	for _, replace := range []bool{false, true} {
		t.Run(fmt.Sprint(replace), func(t *testing.T) {
			t.Setenv("ASD_CONTROL_RECORDS_BACKEND", binary)
			f, control, reader := controlRecordsFixture(t)
			endpointShellMarker(t, f, `printf '\033[HSUB_LIFECYCLE\n'`, "SUB_LIFECYCLE")
			root := t.TempDir()
			entered, count := filepath.Join(root, "entered"), filepath.Join(root, "count")
			if _, err := fmt.Fprintf(control, "refresh-client -B 'public::#(printf X >> %s; printf ready > %s; sleep 0.2; printf PUBLIC_OLD)'\n", count, entered); err != nil {
				t.Fatal(err)
			}
			until := time.Now().Add(2 * time.Second)
			for {
				if _, err := os.Stat(entered); err == nil {
					break
				}
				if time.Now().After(until) {
					t.Fatal("helper did not enter")
				}
				time.Sleep(time.Millisecond)
			}
			want := "PUBLIC_OLD"
			if replace {
				want = "PUBLIC_NEW"
				if _, err := io.WriteString(control, "refresh-client -B public:; refresh-client -B 'public::PUBLIC_NEW'\n"); err != nil {
					t.Fatal(err)
				}
			}
			found := false
			for total := 0; total < 2*1024*1024; {
				line, err := reader.ReadString('\n')
				total += len(line)
				if err != nil {
					t.Fatal("subscription notification absent", err)
				}
				if strings.HasPrefix(line, "%error ") {
					t.Fatal("subscription command rejected")
				}
				if strings.HasPrefix(line, "%subscription-changed public ") {
					if !strings.HasSuffix(line, " : "+want+"\n") {
						t.Fatal("obsolete or incorrect subscription value")
					}
					found = true
					break
				}
			}
			if !found {
				t.Fatal("subscription observation budget exceeded")
			}
			if _, err := io.WriteString(control, "refresh-client -B public:\n"); err != nil {
				t.Fatal(err)
			}
			controlBlocks(t, reader, 1)
			time.Sleep(250 * time.Millisecond)
			if data, err := os.ReadFile(count); err != nil || string(data) != "X" {
				t.Fatal("helper was repeated", err)
			}
			// A later complete command fences retirement on the original sender.
			if _, err := io.WriteString(control, "display-message -p PUBLIC_FENCE\n"); err != nil {
				t.Fatal(err)
			}
			_, body, err := metadataControlReply(reader)
			if err != nil || strings.Contains(body, "%subscription-changed ") || !strings.Contains(body, "\nPUBLIC_FENCE\n") {
				t.Fatal("late notification or broken source", err)
			}
		})
	}
}
