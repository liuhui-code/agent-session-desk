//go:build windows

package backend

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/shellintegration"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// Uses the pinned runtime and an explicitly selected real Windows PowerShell.
// A live backend frame is evidence of terminal output, independent of host paint.
func TestWindowsShellCompletionNative(t *testing.T) {
	shell := os.Getenv("ASD_SHELL_TEST_BINARY")
	if shell == "" {
		t.Skip("set ASD_SHELL_TEST_BINARY to a real PowerShell executable")
	}
	if !filepath.IsAbs(shell) {
		t.Fatal("ASD_SHELL_TEST_BINARY must be absolute")
	}
	h := newNativeHarness(t)
	l, err := session.InitialCommandLaunch(strings.Join([]string{
		"$ErrorActionPreference = 'Stop'",
		"PSReadLine\\Set-PSReadLineOption -HistorySavePath (Join-Path $PWD 'history.txt') -HistorySaveStyle SaveNothing",
		"function global:ASDCompletionAlpha { Add-Content -LiteralPath 'completed.txt' -Value 'alpha' }",
		"function global:ASDCompletionBeta { Add-Content -LiteralPath 'completed.txt' -Value 'beta' }",
		"function global:prompt { 'ASD_COMPLETION> ' }",
		"$o = PSReadLine\\Get-PSReadLineOption",
		"$tab = (PSReadLine\\Get-PSReadLineKeyHandler -Chord Tab).Function",
		"[IO.File]::WriteAllText('options.txt', (@([string](Get-Module PSReadLine).Version, [string]$o.PredictionSource, [string]$o.PredictionViewStyle, $tab, $PSVersionTable.PSEdition) -join ','))",
	}, "; "))
	if err != nil {
		t.Fatal(err)
	}
	l.Executable, l.Name, l.Dir = shell, "Synthetic completion", h.dir
	l.Env = []string{"APPDATA=" + h.dir, "LOCALAPPDATA=" + h.dir, "USERPROFILE=" + h.dir, "HOME=" + h.dir, "XDG_DATA_HOME=" + h.dir}
	var eligible bool
	l.Args, eligible, err = shellintegration.Prepare(shell, l.Args, filepath.Join(h.dir, "cache"))
	if err != nil || !eligible {
		t.Fatal("prepare ordinary shell", eligible, err)
	}
	s := h.start(l)
	open := func() terminal.Connection {
		c, err := h.b.OpenTerminal(h.ctx, s, 120, 30)
		if err != nil {
			t.Fatal(err)
		}
		return observeBundleTest(t, h.ctx, c, s)
	}
	c := open()
	defer func() { c.Close() }()
	bundleWaitText(t, h.ctx, c, "ASD_COMPLETION>")
	options, err := os.ReadFile(filepath.Join(h.dir, "options.txt"))
	fields := strings.Split(string(options), ",")
	if err != nil || len(fields) != 5 || fields[0] == "" || fields[1] != "History" || fields[3] != "MenuComplete" {
		t.Fatalf("native history/menu options: %q, %v", options, err)
	}
	// The initial prediction release on Windows PowerShell had only inline
	// suggestions and did not expose a view-style option. The frame below
	// must still show the actual inline suggestion.
	if (fields[4] != "Desktop" && fields[0] != "2.4.5") ||
		(fields[2] != "InlineView" && !(fields[4] == "Desktop" && fields[2] == "")) {
		t.Fatalf("native reader version or prediction style: %q", options)
	}

	key := func(name string) {
		t.Helper()
		if err := c.SendKey(h.ctx, name); err != nil {
			t.Fatal(err)
		}
	}
	input := func(text string) {
		t.Helper()
		if err := c.SendText(h.ctx, text); err != nil {
			t.Fatal(err)
		}
	}
	absent := func(name string) {
		t.Helper()
		if _, err := os.Stat(filepath.Join(h.dir, name)); !os.IsNotExist(err) {
			t.Fatalf("%s changed before explicit submission: %v", name, err)
		}
	}
	const marker = "ASD_HISTORY_TEST_ONLY"
	const command = "Add-Content -LiteralPath 'accepted.txt' -Value '" + marker + "'"
	bundleSubmit(t, h, c, command)
	newShellFile(t, h, "accepted.txt", marker)
	if err := os.Remove(filepath.Join(h.dir, "accepted.txt")); err != nil {
		t.Fatal(err)
	}
	bundleSubmit(t, h, c, "Clear-Host")
	completionFrame(t, h.ctx, c, "fresh prompt", func(text, rendered string, cursor terminal.Cursor) bool {
		return strings.TrimSpace(text) == "ASD_COMPLETION>"
	})
	input("Add-Con")
	// The native inline style may be dim white or gray. Look for its
	// visible attributes in the terminal frame, not in the option value.
	inline := regexp.MustCompile("\\x1b\\[(?:(?:[0-9]+;)*2(?:;[0-9]+)*|(?:[0-9]+;)*(?:90|38;5;8))m[^\\x1b\\n]*" + marker)
	completionFrame(t, h.ctx, c, "gray history suffix", func(text, rendered string, cursor terminal.Cursor) bool {
		return strings.Contains(text, "ASD_COMPLETION> "+command) && inline.MatchString(rendered) &&
			cursor.X == len("ASD_COMPLETION> Add-Con")
	})
	absent("accepted.txt")
	key("Right")
	completionFrame(t, h.ctx, c, "Right accepted command", func(text, rendered string, cursor terminal.Cursor) bool {
		return strings.Contains(text, "ASD_COMPLETION> "+command) &&
			cursor.X == len("ASD_COMPLETION> "+command)
	})
	absent("accepted.txt")
	key("Enter")
	newShellFile(t, h, "accepted.txt", marker)
	// Wait for the next empty prompt before competing with the next ReadLine.
	completionFrame(t, h.ctx, c, "empty prompt after history submission", func(text, rendered string, cursor terminal.Cursor) bool {
		return cursor.X == len("ASD_COMPLETION> ") && strings.HasSuffix(strings.TrimSpace(text), "ASD_COMPLETION>")
	})

	input("ASDCompletion")
	key("Tab")
	completionFrame(t, h.ctx, c, "both native completion candidates", func(text, rendered string, cursor terminal.Cursor) bool {
		return strings.Contains(text, "ASDCompletionAlpha") && strings.Contains(text, "ASDCompletionBeta")
	})
	key("Enter")
	completionFrame(t, h.ctx, c, "menu dismissed with one accepted candidate", func(text, rendered string, cursor terminal.Cursor) bool {
		hasAlpha := strings.Contains(text, "ASD_COMPLETION> ASDCompletionAlpha")
		hasBeta := strings.Contains(text, "ASD_COMPLETION> ASDCompletionBeta")
		return hasAlpha != hasBeta && !(strings.Contains(text, "ASDCompletionAlpha") && strings.Contains(text, "ASDCompletionBeta"))
	})
	absent("completed.txt")
	key("Enter")
	waitNative(t, h.ctx, "one completed command", func(context.Context) error {
		data, err := os.ReadFile(filepath.Join(h.dir, "completed.txt"))
		if err != nil {
			return err
		}
		if value := strings.TrimSpace(string(data)); value != "alpha" && value != "beta" {
			t.Fatalf("completion did not execute exactly once: %q", value)
		}
		return nil
	})

	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	c = open()
	bundleSubmit(t, h, c, "[IO.File]::WriteAllText('reopen.txt','OK')")
	bundleExactFile(t, h, "reopen.txt", "OK")
	newShellFile(t, h, "accepted.txt", marker)
	b, err := os.ReadFile(filepath.Join(h.dir, "completed.txt"))
	if err != nil || (strings.TrimSpace(string(b)) != "alpha" && strings.TrimSpace(string(b)) != "beta") {
		t.Fatalf("completion replayed or lost after reconnect: %q, %v", b, err)
	}
	t.Log("native History/InlineView/MenuComplete, gray suffix, Right/menu accept without submission, one execution and reconnect without replay")
}

func completionFrame(t *testing.T, parent context.Context, c terminal.Connection, label string, ready func(string, string, terminal.Cursor) bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()
	var last string
	for {
		s, err := c.Next(ctx)
		if err != nil {
			t.Fatalf("%s: %v; last synthetic frame %q", label, err, strings.TrimSpace(last))
		}
		rendered := s.Render(s.Width, s.Height)
		last = ansi.Strip(rendered)
		match := ready(last, rendered, s.Cursor)
		s.Release()
		if match {
			return
		}
	}
}
