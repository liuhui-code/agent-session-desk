//go:build windows

package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// Native controlled shim, not an installed Agent or a Windows Terminal GUI.
func TestWindowsCommandPublishedRejectionAndBatchTransportProbe(t *testing.T) {
	baseline := os.Getenv("ASD_COMMAND_BASELINE_BINARY")
	if baseline == "" {
		t.Skip("explicit published baseline and native fixtures required")
	}
	for _, args := range [][]string{nil, {"--model", "with spaces", "中文", "", `tail\`}, {`quote"inside`, "literal&value", "%PATH%", "bang!", "a;b"}} {
		t.Run(fmt.Sprintf("argv-%d", len(args)), func(t *testing.T) {
			h := newNativeHarness(t)
			bin := filepath.Join(h.dir, "工具 shim path")
			if err := os.Mkdir(bin, 0700); err != nil {
				t.Fatal(err)
			}
			shim := filepath.Join(bin, "codex.cmd")
			if err := os.WriteFile(shim, []byte("@echo off\r\n\""+h.fixture+"\" %*\r\n"), 0600); err != nil {
				t.Fatal(err)
			}
			system, err := windows.GetSystemDirectory()
			if err != nil {
				t.Fatal(err)
			}
			cmdexe := filepath.Join(system, "cmd.exe")
			line := syscall.EscapeArg(shim)
			for _, a := range args {
				line += " " + syscall.EscapeArg(a)
			}
			// No whitespace/quote in this placeholder: the PTY's CRT encoder
			// cannot re-quote the actual cmd body. The body is test-owned data.
			env := append(os.Environ(), "ASD_COMMAND_PROBE="+line, "ASD_FIXTURE_EXIT_AFTER_START=1")
			control := exec.Command(cmdexe, "/d", "/v:off", "/c", "%ASD_COMMAND_PROBE%")
			control.Env = env
			out, e := control.CombinedOutput()
			t.Logf("direct shell args=%q exit=%v output=%s", args, e, out)
			var direct nativeFixtureEvent
			if e != nil || json.Unmarshal(bytes.SplitN(out, []byte("\n"), 2)[0], &direct) != nil || direct.Event != "started" ||
				(!reflect.DeepEqual(direct.Args, args) && !(len(direct.Args) == 0 && len(args) == 0)) {
				t.Fatalf("normal terminal control failed: %v %s", e, out)
			}
			// Published asd must reproduce the precise pre-backend rejection.
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			bad := exec.CommandContext(ctx, baseline, "--backend", h.opts.Binary, "--runtime-dir", h.opts.RuntimeDir, "--namespace", h.opts.Namespace, "--state-dir", filepath.Join(h.dir, "state"), "start", "--", "codex")
			bad.Env = append(os.Environ(), "PATH="+bin, "PATHEXT=.EXE;.CMD")
			old, e := bad.CombinedOutput()
			if e == nil || !bytes.Contains(old, []byte("script entry requires an explicit shell")) {
				t.Fatalf("baseline did not reproduce: %v %s", e, old)
			}
			t.Logf("published Alpha 5 rejection: %s", old)
			l, report := h.launch("batch transport probe")
			l.Executable = cmdexe
			l.Args = []string{"/d", "/v:off", "/c", "%ASD_COMMAND_PROBE%"}
			l.Env = append(l.Env, "ASD_COMMAND_PROBE="+line)
			s := h.start(l)
			started := fixtureEvent(t, h.ctx, report, "started", "")
			if !reflect.DeepEqual(started.Args, args) && !(len(started.Args) == 0 && len(args) == 0) {
				t.Fatalf("batch args changed: got %q want %q", started.Args, args)
			}
			h.sendLine(s, "exit")
			fixtureEvent(t, h.ctx, report, "exiting", "")
			h.stop(s)
			if strings.Contains(string(out), "not recognized") {
				t.Fatal("normal control was not callable")
			}
		})
	}
}
