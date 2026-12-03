package backend

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/manager"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
)

func commandHarness(t *testing.T, portable bool) *nativeHarness {
	h := newNativeHarness(t)
	if portable {
		bundle := os.Getenv("ASD_COMMAND_BUNDLE")
		if bundle == "" {
			t.Fatal("ASD_COMMAND_BUNDLE required for published backend coverage")
		}
		h.opts.Binary, h.opts.TerminalBundle = "", bundle
		var err error
		h.b, err = New(h.opts)
		if err != nil {
			t.Fatal(err)
		}
		t.Log("published Alpha 5 terminal bundle selected, hash checks enforced by Backend.New")
	}
	return h
}

func TestWindowsCommandFixedBatchAndLogicalSnapshot(t *testing.T) {
	for _, portable := range []bool{false, true} {
		for _, ext := range []string{".cmd", ".bat"} {
			t.Run(fmt.Sprintf("portable-%v/%s", portable, ext), func(t *testing.T) {
				h := commandHarness(t, portable)
				// No spaces in one directory catches assumptions that only paths
				// with spaces need shell quoting. All files are test-owned.
				bin := filepath.Join(h.dir, "工具&(!%PATH%)")
				if err := os.Mkdir(bin, 0700); err != nil {
					t.Fatal(err)
				}
				shim := filepath.Join(bin, "codex"+ext)
				if err := os.WriteFile(shim, []byte("@echo off\r\n\""+h.fixture+"\" %*\r\n"), 0600); err != nil {
					t.Fatal(err)
				}
				canary := filepath.Join(h.dir, "must-not-exist")
				args := []string{"--model", "with spaces", "中文", "", `tail\`, `quote"inside`, "%PATH%", "bang!", "literal&value", "(parentheses)", `x" & echo INJECTED > "` + canary + `" & rem "`}
				l, report := h.launch("fixed batch", args...)
				l.Executable = "codex"
				l.Env = append(l.Env, "PATH="+bin, "PATHEXT="+strings.ToUpper(ext))
				path := filepath.Join(h.dir, "metadata.db")
				st, err := store.Open(h.ctx, path, "test-command")
				if err != nil {
					t.Fatal(err)
				}
				defer st.Close()
				s, err := manager.New(h.b, st).Start(h.ctx, l)
				if s.BackendID != "" {
					h.owned[s.BackendID] = s
				}
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() {
					if t.Failed() {
						p, err := h.b.Preview(h.ctx, s, 32)
						t.Logf("failed synthetic pane: %+v %v", p, err)
					}
				})
				started := fixtureEvent(t, h.ctx, report, "started", "")
				if !reflect.DeepEqual(started.Args, args) || !strings.EqualFold(s.Command, shim) {
					t.Fatalf("logical command/argv changed: %s %q", s.Command, started.Args)
				}
				if _, err := os.Stat(canary); !os.IsNotExist(err) {
					t.Fatalf("metacharacters executed: %v", err)
				}
				db, err := sql.Open("sqlite", path)
				if err != nil {
					t.Fatal(err)
				}
				defer db.Close()
				var document string
				if err := db.QueryRow(`SELECT document FROM run_launches WHERE session_id=?`, s.ID).Scan(&document); err != nil {
					t.Fatal(err)
				}
				var saved session.Launch
				if err := json.Unmarshal([]byte(document), &saved); err != nil {
					t.Fatal(err)
				}
				if !strings.EqualFold(saved.Executable, shim) || !reflect.DeepEqual(saved.Args, args) || strings.Contains(document, batchCommandEnv) {
					t.Fatal("physical adapter leaked into saved launch", saved.Executable)
				}
				h.sendLine(s, "exit")
				fixtureEvent(t, h.ctx, report, "exiting", "")
				h.stop(s)
			})
		}
	}
}

func TestWindowsCommandCurrentCLIAndMissingPath(t *testing.T) {
	product := os.Getenv("ASD_PRODUCT_TEST_BINARY")
	if product == "" {
		t.Skip("native product required")
	}
	for _, portable := range []bool{false, true} {
		t.Run(fmt.Sprintf("portable-%v", portable), func(t *testing.T) {
			h := commandHarness(t, portable)
			bin := filepath.Join(h.dir, "shim path")
			if err := os.Mkdir(bin, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(bin, "codex.cmd"), []byte("@echo off\r\n\""+h.fixture+"\" %*\r\n"), 0600); err != nil {
				t.Fatal(err)
			}
			l, report := h.launch("CLI command", "--model", "with spaces", "")
			flags := []string{"--runtime-dir", h.opts.RuntimeDir, "--namespace", h.opts.Namespace, "--state-dir", filepath.Join(h.dir, "state")}
			if portable {
				flags = append(flags, "--terminal-bundle", h.opts.TerminalBundle)
			} else {
				flags = append(flags, "--backend", h.opts.Binary)
			}
			start := []string{"start", "--cwd", l.Dir}
			for _, e := range append(l.Env, "PATH="+bin, "PATHEXT=.CMD;.EXE") {
				start = append(start, "--env", e)
			}
			start = append(start, "--", "codex")
			start = append(start, l.Args...)
			cmd := exec.CommandContext(h.ctx, product, append(flags, start...)...)
			out, err := cmd.CombinedOutput()
			var s session.Session
			if err == nil {
				err = json.Unmarshal(out, &s)
			}
			if s.BackendID != "" {
				h.owned[s.BackendID] = s
			}
			if err != nil {
				t.Fatalf("fixed CLI: %v %s", err, out)
			}
			if got := fixtureEvent(t, h.ctx, report, "started", ""); !reflect.DeepEqual(got.Args, l.Args) {
				t.Fatal("CLI argv changed", got.Args)
			}
			h.sendLine(s, "exit")
			fixtureEvent(t, h.ctx, report, "exiting", "")
			h.stop(s)
			bad := exec.CommandContext(h.ctx, product, append(flags, "start", "--env", "PATH="+bin, "--", "missing-agent-no-install")...)
			out, err = bad.CombinedOutput()
			if err == nil || !strings.Contains(string(out), "current PATH/PATHEXT") || strings.Contains(string(out), "requires an explicit shell") {
				t.Fatalf("missing command diagnostic: %v %s", err, out)
			}
			items, err := h.b.List(h.ctx)
			if err != nil || len(items) != 0 {
				t.Fatal("failed creation left a session", items, err)
			}
		})
	}
}

func TestWindowsCommandDefaultShellAndDirectExecutable(t *testing.T) {
	for _, portable := range []bool{false, true} {
		t.Run(fmt.Sprintf("portable-%v", portable), func(t *testing.T) {
			h := commandHarness(t, portable)
			l, err := session.DefaultTerminalLaunch()
			if err != nil {
				t.Fatal(err)
			}
			l.Dir = h.dir
			s := h.start(l)
			h.sendLine(s, "Write-Output ('ASD_DEFAULT_' + 'SHELL_OK')")
			h.waitPreview(s, "ASD_DEFAULT_SHELL_OK")
			h.stop(s)
			l, report := h.launch("direct executable", "--model", "with spaces", "")
			image, err := os.ReadFile(h.fixture)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(h.dir, "codeagent.exe")
			if err := os.WriteFile(path, image, 0700); err != nil {
				t.Fatal(err)
			}
			l.Executable = "codeagent"
			l.Env = append(l.Env, "PATH="+h.dir, "PATHEXT=.EXE;.CMD")
			s = h.start(l)
			started := fixtureEvent(t, h.ctx, report, "started", "")
			if !reflect.DeepEqual(started.Args, l.Args) || !strings.EqualFold(s.Command, path) {
				t.Fatal("direct exe changed", started.Args, s.Command)
			}
			h.sendLine(s, "exit")
			fixtureEvent(t, h.ctx, report, "exiting", "")
			h.stop(s)
		})
	}
}

func TestWindowsCommandBareAgent(t *testing.T) {
	for _, portable := range []bool{false, true} {
		t.Run(fmt.Sprintf("portable-%v", portable), func(t *testing.T) {
			h := commandHarness(t, portable)
			shim := filepath.Join(h.dir, "codex.cmd")
			if err := os.WriteFile(shim, []byte("@echo off\r\n\""+h.fixture+"\" %*\r\n"), 0600); err != nil {
				t.Fatal(err)
			}
			l, report := h.launch("bare agent")
			l.Executable = "codex"
			l.Env = append(l.Env, "PATH="+h.dir, "PATHEXT=.EXE;.CMD")
			s := h.start(l)
			started := fixtureEvent(t, h.ctx, report, "started", "")
			if len(started.Args) != 0 || !strings.EqualFold(s.Command, shim) {
				t.Fatal("bare command changed", started.Args, s.Command)
			}
			h.sendLine(s, "exit")
			fixtureEvent(t, h.ctx, report, "exiting", "")
			h.stop(s)
		})
	}
}
