//go:build !windows

package terminal_test

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNativeFormatHandoffFailureNeverRunsLocally(t *testing.T) {
	binary := os.Getenv("ASD_CHECKED_FORMAT_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated checked-format runtime required")
	}
	for _, name := range []string{"run-shell", "if-shell"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			config, marker := filepath.Join(root, "empty.conf"), filepath.Join(root, "must-not-run")
			if err := os.WriteFile(config, nil, 0600); err != nil {
				t.Fatal(err)
			}
			script := fmt.Sprintf("printf BAD > %s; # public format marker", marker)
			args := []string{"-L", "owned_missing", name, script}
			if name == "if-shell" {
				args = append(args, "display-message -p MUST_NOT_RUN")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			command := exec.CommandContext(ctx, binary, args...)
			command.Dir = root
			command.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + root, "USERPROFILE=" + root,
				"TMPDIR=" + root, "PSMUX_DATA_DIR=" + filepath.Join(root, "registry"),
				"PSMUX_CONFIG_FILE=" + config, "PSMUX_NO_WARM=1", "SHELL=/bin/sh", "TERM=xterm-256color"}
			body, err := command.CombinedOutput()
			_, markerErr := os.Stat(marker)
			if err == nil || !os.IsNotExist(markerErr) || ctx.Err() != nil {
				t.Fatalf("failed handoff ran locally or was not bounded: error=%v bytes=%d marker_exists=%t timeout=%t", err, len(body), markerErr == nil, ctx.Err() != nil)
			}
		})
	}
}

// Real CONTROL -> expansion -> mutation/branch boundary, isolated public
// option only. A failed expansion must never become an assignment or truthy
// error string. Helpers and options are owned public fixtures; no user Agent
// or Windows host is involved.
func TestControlCheckedExpansionFailureNeverMutatesOption(t *testing.T) {
	binary := os.Getenv("ASD_CHECKED_FORMAT_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated checked-format runtime required")
	}
	t.Setenv("ASD_CONTROL_RECORDS_BACKEND", binary)
	f, control, reader := controlRecordsFixture(t)
	const oversized = "#{p9000:session_name}"
	for _, command := range []string{"set-option -gF @public_checked '" + oversized + "'",
		"set-option -gF @public_checked '#(sleep 3.5; printf BAD)'"} {
		if _, err := io.WriteString(control, "set-option -g @public_checked ORIGINAL\n"); err != nil {
			t.Fatal(err)
		}
		if failed, _, err := formatControlReply(reader); err != nil || failed {
			t.Fatal("public baseline assignment failed", err)
		}
		if _, err := fmt.Fprintln(control, command); err != nil {
			t.Fatal(err)
		}
		failed, body, err := formatControlReply(reader)
		if err != nil || !failed {
			t.Fatalf("failed expansion reported success: error=%v failed=%t bytes=%d", err, failed, len(body))
		}
		if _, err := io.WriteString(control, "display-message -p '#{@public_checked}'\n"); err != nil {
			t.Fatal(err)
		}
		if failed, body, err := formatControlReply(reader); err != nil || failed || strings.Count(body, "\nORIGINAL\n") != 1 {
			t.Fatalf("failed expansion mutated or selected a branch: error=%v failed=%t bytes=%d", err, failed, len(body))
		}
	}
	if _, err := io.WriteString(control, "set-option -gF @public_checked '#{session_name}'\n"); err != nil {
		t.Fatal(err)
	}
	if failed, _, err := formatControlReply(reader); err != nil || failed {
		t.Fatal("valid expansion failed", err)
	}
	io.WriteString(control, "display-message -p '#{@public_checked}'\n")
	if failed, body, err := formatControlReply(reader); err != nil || failed || !strings.Contains(body, "\n"+f.options.Session+"\n") {
		t.Fatal("valid expansion lost its target or value", err)
	}
}

func TestControlCheckedEnvironmentFailurePreservesOriginalValue(t *testing.T) {
	binary := os.Getenv("ASD_CHECKED_FORMAT_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated checked-format runtime required")
	}
	t.Setenv("ASD_CONTROL_RECORDS_BACKEND", binary)
	_, control, reader := controlRecordsFixture(t)
	for _, step := range []struct {
		command  string
		failed   bool
		expected string
	}{
		{"set-environment ASD_PUBLIC_CHECKED ORIGINAL", false, ""},
		{"set-environment -F ASD_PUBLIC_CHECKED '#{p9000:session_name}'", true, "terminal format resource limit"},
		{"show-environment ASD_PUBLIC_CHECKED", false, "ASD_PUBLIC_CHECKED=ORIGINAL"},
		{"set-environment -F ASD_PUBLIC_CHECKED '#{session_name}'", false, ""},
	} {
		if _, err := fmt.Fprintln(control, step.command); err != nil {
			t.Fatal(err)
		}
		failed, body, err := formatControlReply(reader)
		if err != nil || failed != step.failed || (step.expected != "" && !strings.Contains(body, step.expected)) {
			t.Fatalf("environment expansion contract failed: error=%v failed=%t expected_error=%t bytes=%d", err, failed, step.failed, len(body))
		}
	}
}

func TestNativeCheckedConditionFailureNeverChoosesEitherBranch(t *testing.T) {
	binary := os.Getenv("ASD_CHECKED_FORMAT_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated checked-format runtime required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	f.command("set-option", "-g", "-t", f.options.Session, "@public_condition", "ORIGINAL")
	body, err := f.attempt("if-shell", "-t", f.options.Session, "-F", "#{p9000:session_name}",
		"set-option -g @public_condition BAD_TRUE", "set-option -g @public_condition BAD_FALSE")
	// Legacy raw command transport reports errors as text at exit zero. Do
	// not invent a typed exit status by interpreting arbitrary branch output.
	if !strings.Contains(string(body), "ERROR: terminal format") {
		t.Fatalf("failed native condition was not an explicit error: error=%v bytes=%d", err, len(body))
	}
	value := string(f.command("display-message", "-p", "-t", f.options.Session, "#{@public_condition}"))
	if strings.TrimSpace(value) != "ORIGINAL" {
		t.Fatal("failed condition chose a branch")
	}
	for _, condition := range []string{"0", "1"} {
		f.command("if-shell", "-t", f.options.Session, "-F", condition,
			"set-option -g @public_condition TRUE_OK", "set-option -g @public_condition FALSE_OK")
		want := "FALSE_OK"
		if condition == "1" {
			want = "TRUE_OK"
		}
		value := string(f.command("display-message", "-p", "-t", f.options.Session, "#{@public_condition}"))
		if strings.TrimSpace(value) != want {
			t.Fatal("valid condition changed branch semantics")
		}
	}
}
