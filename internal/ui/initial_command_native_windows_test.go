//go:build windows

package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/backend"
	"github.com/liuhui-code/agent-session-desk/internal/manager"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestWindowsFirstCommandKeepsOriginalTerminalAfterSuccessAndErrors(t *testing.T) {
	bundle := os.Getenv("ASD_PROGRAM_TEST_BUNDLE")
	if bundle == "" {
		t.Skip("explicit isolated native runtime required")
	}
	for _, tc := range []struct {
		name, command string
		syntax        bool
	}{
		{"success", `$ASDPreset='中文 preset'; Set-Location $env:ASD_PRESET_DIR; 'INITIAL_SUCCESS_2718'`, false},
		{"missing", `asd_command_that_does_not_exist_2718`, false},
		{"throw", `throw 'INITIAL_FAILURE_2718'`, false},
		{"native-nonzero", `cmd.exe /d /c exit 37`, false},
		{"syntax", `'unterminated`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
			defer cancel()
			root := t.TempDir()
			id, _ := session.NewID()
			opts := backend.Options{TerminalBundle: bundle, RuntimeDir: filepath.Join(root, "runtime"), Namespace: "asd-first-" + id[:12]}
			b, err := backend.New(opts)
			if err != nil {
				t.Fatal(err)
			}
			kind, loc, err := backend.Location(opts)
			if err != nil {
				t.Fatal(err)
			}
			db, err := store.Open(ctx, filepath.Join(root, "metadata.sqlite3"), strings.ToLower(kind+":"+loc))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			mgr := manager.New(b, db)
			literal := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
			count, follow := filepath.Join(root, "initial-count.txt"), filepath.Join(root, "followup.txt")
			preset := filepath.Join(root, "preset 中文")
			if err = os.Mkdir(preset, 0700); err != nil {
				t.Fatal(err)
			}
			command := `[IO.File]::AppendAllText(` + literal(count) + `, '1'); ` + tc.command
			load := func(context.Context) (session.Launch, error) {
				return session.Launch{Executable: "configured-program-not-the-shell", Dir: root, Env: []string{"ASD_PRESET_DIR=" + preset}}, nil
			}
			// Exercise the actual dialog submit callback and Manager metadata commit.
			m := NewWithOptions(ctx, mgr, Options{LoadDefaultLaunch: load})
			defer m.Close()
			m.openLaunchDialog()
			m.launch.fields[1].SetValue(command)
			result := m.submitLaunchDialog()().(launchResult)
			if result.err != nil || result.session.ID == "" {
				t.Fatalf("startup failure prevented terminal creation: %v", result.err)
			}
			original := result.session
			defer func() {
				c, x := context.WithTimeout(context.Background(), 10*time.Second)
				defer x()
				if e := mgr.Stop(c, original); e != nil {
					t.Error("owned shell cleanup", e)
				}
			}()
			wait := func(label string, check func() bool) {
				t.Helper()
				deadline := time.Now().Add(12 * time.Second)
				for time.Now().Before(deadline) {
					if check() {
						return
					}
					time.Sleep(30 * time.Millisecond)
				}
				p, _ := b.Preview(ctx, original, 40)
				t.Fatalf("%s: %s", label, p.Text)
			}
			// A prompt is evidence of the shell reaching its input loop, not Agent readiness.
			wait("ordinary shell prompt", func() bool {
				p, e := b.Preview(ctx, original, 40)
				return e == nil && strings.Contains(p.Text, "PS ") && strings.Contains(p.Text, ">")
			})
			var generation uint64
			connect := func() terminal.Connection {
				t.Helper()
				c, e := b.OpenTerminal(ctx, original, 120, 32)
				if e != nil {
					t.Fatal(e)
				}
				generation++
				target := terminal.ViewTarget{SessionID: original.ID, RunID: original.RunID, Generation: generation}
				if e := bindWorkspaceTarget(c, target); e != nil {
					c.Close()
					t.Fatal(e)
				}
				// Mirror the workbench's explicit authority and frame ownership.
				first, e := c.Next(ctx)
				if e != nil {
					c.Close()
					t.Fatal(e)
				}
				e = applyWorkspaceScreen(c, first, target)
				first.Release()
				if e != nil {
					c.Close()
					t.Fatal(e)
				}
				go func() {
					for {
						screen, e := c.Next(ctx)
						if e != nil {
							return
						}
						e = applyWorkspaceScreen(c, screen, target)
						screen.Release()
						if e != nil {
							return
						}
					}
				}()
				return c
			}
			send := func(c terminal.Connection, text string) {
				t.Helper()
				if e := c.SendText(ctx, text); e != nil {
					t.Fatal(e)
				}
				if e := c.SendKey(ctx, "Enter"); e != nil {
					t.Fatal(e)
				}
			}
			c := connect()
			defer c.Close()
			// Startup variables and cwd must remain in this same PowerShell session.
			text := `[IO.File]::WriteAllText(` + literal(follow) + `, ('FOLLOWUP_3141|' + $ASDPreset + '|' + (Get-Location).Path + '|' + $PID + '|' + [Diagnostics.Process]::GetCurrentProcess().StartTime.ToUniversalTime().ToFileTimeUtc()))`
			send(c, text)
			wait("followup after startup result", func() bool {
				body, e := os.ReadFile(follow)
				return e == nil && strings.HasPrefix(string(body), "FOLLOWUP_3141|")
			})
			body, _ := os.ReadFile(follow)
			if tc.name == "success" && !strings.Contains(string(body), "中文 preset|"+preset+"|") {
				t.Fatalf("initial shell state lost: %s", body)
			}
			if e := c.Close(); e != nil {
				t.Fatal(e)
			}
			c = connect()
			defer c.Close()
			send(c, strings.Replace(text, "FOLLOWUP_3141|", "REOPEN_3141|", 1))
			wait("same original shell after view reopen", func() bool {
				body, e := os.ReadFile(follow)
				return e == nil && strings.HasPrefix(string(body), "REOPEN_3141|")
			})
			reopened, _ := os.ReadFile(follow)
			if strings.TrimPrefix(string(body), "FOLLOWUP_3141|") != strings.TrimPrefix(string(reopened), "REOPEN_3141|") {
				t.Fatal("shell cwd/state/PID/FILETIME changed on reconnect")
			}
			executions, e := os.ReadFile(count)
			if tc.syntax {
				if !os.IsNotExist(e) {
					t.Fatalf("syntax error executed a partial script: %q %v", executions, e)
				}
			} else if e != nil || string(executions) != "1" {
				t.Fatalf("first command did not run exactly once: %q %v", executions, e)
			}
			live, e := mgr.List(ctx)
			if e != nil || len(live) != 1 || !sameRun(live[0], original) || live[0].BackendID != original.BackendID || live[0].TerminalState != session.TerminalAvailable {
				t.Fatal("original terminal identity/liveness lost", live, e)
			}
			t.Log(fmt.Sprintf("%s: dialog created ordinary shell; startup outcome did not prevent followup; original Session/Run/pane and shell PID/FILETIME survive reconnect; no startup replay", tc.name))
		})
	}
}
