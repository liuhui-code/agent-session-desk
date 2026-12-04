package cli

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestTerminalHandoffDoesNotWaitForHostWindowLifetime(t *testing.T) {
	if path := os.Getenv("ASD_TERMINAL_HANDOFF_FIXTURE"); path != "" {
		if err := os.WriteFile(path+".ready", []byte("ready"), 0600); err != nil {
			t.Fatal(err)
		}
		until := time.Now().Add(5 * time.Second)
		for {
			if _, err := os.Stat(path + ".release"); err == nil {
				break
			} else if !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if time.Now().After(until) {
				t.Fatal("owned fixture was not released")
			}
			time.Sleep(10 * time.Millisecond)
		}
		if err := os.WriteFile(path, []byte("done"), 0600); err != nil {
			t.Fatal(err)
		}
		return
	}

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	done := filepath.Join(t.TempDir(), "host-ended")
	log, err := os.Create(done + ".log")
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	// Use a file: exec must not create copy goroutines that need cmd.Wait after
	// the product has deliberately released the process handle.
	cmd := exec.Command(exe, "-test.run=^TestTerminalHandoffDoesNotWaitForHostWindowLifetime$")
	cmd.Env = append(os.Environ(), "ASD_TERMINAL_HANDOFF_FIXTURE="+done)
	cmd.Stdout, cmd.Stderr = log, log
	before := time.Now()
	deadline := before.Add(5 * time.Second)
	err = startTerminalHandoff(cmd)
	elapsed := time.Since(before)
	defer os.WriteFile(done+".release", nil, 0600) // bounded owned helper on any failure
	if err != nil {
		t.Fatal(err)
	}
	if elapsed >= 500*time.Millisecond {
		t.Fatalf("handoff waited for host lifetime: %v", elapsed)
	}
	handoffFixtureFlag(t, done+".ready", done, deadline)
	if _, err := os.Stat(done); !os.IsNotExist(err) {
		t.Fatal("owned host must remain alive until explicitly released")
	}
	if err := os.WriteFile(done+".release", nil, 0600); err != nil {
		t.Fatal(err)
	}
	handoffFixtureFlag(t, done, done, deadline) // same original total five-second budget
}

func handoffFixtureFlag(t *testing.T, flag, done string, deadline time.Time) {
	t.Helper()
	for time.Now().Before(deadline) {
		if _, err := os.Stat(flag); err == nil {
			return
		} else if !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if flag != done {
			if _, err := os.Stat(done); err == nil {
				t.Fatal("owned fixture ended before publishing readiness")
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	if f, err := os.Open(done + ".log"); err == nil {
		defer f.Close()
		body, _ := io.ReadAll(io.LimitReader(f, 8192))
		t.Logf("owned fixture diagnostic: %s", body)
	}
	t.Fatalf("owned fixture did not reach %s within the original total budget", filepath.Base(flag))
}
