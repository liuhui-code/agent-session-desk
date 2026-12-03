package backend

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"

	"golang.org/x/sys/windows"
)

func TestWindowsCommandQuoteIsolationProbe(t *testing.T) {
	h := newNativeHarness(t)
	system, err := windows.GetSystemDirectory()
	if err != nil {
		t.Fatal(err)
	}
	for _, dirName := range []string{"shim path", "shim&(bracket)", "shim%PATH%!"} {
		bin := filepath.Join(h.dir, dirName)
		if err := os.Mkdir(bin, 0700); err != nil {
			t.Fatal(err)
		}
		shim := filepath.Join(bin, "codex.cmd")
		if err := os.WriteFile(shim, []byte("@echo off\r\n\""+h.fixture+"\" %*\r\n"), 0600); err != nil {
			t.Fatal(err)
		}
		for _, strong := range []bool{false, true} {
			canary := filepath.Join(h.dir, fmt.Sprintf("canary-%d-%v", len(dirName), strong))
			args := []string{"--model", "with spaces", "", "中文", `%PATH%`, `quote"inside`}
			if strong {
				args = append(args, `x" & echo INJECTED > "`+canary+`" & rem "`)
			}
			for _, forcePathQuote := range []bool{false, true} {
				line := syscall.EscapeArg(shim)
				if forcePathQuote {
					line = `"` + shim + `"`
				}
				for _, a := range args {
					line += " " + syscall.EscapeArg(a)
				}
				cmd := exec.CommandContext(h.ctx, filepath.Join(system, "cmd.exe"), "/d", "/v:off", "/c", "%ASD_QUOTE_PROBE%")
				cmd.Env = append(os.Environ(), "ASD_QUOTE_PROBE="+line, "ASD_FIXTURE_EXIT_AFTER_START=1")
				out, err := cmd.CombinedOutput()
				t.Logf("path=%q strong=%v force-path-quote=%v exit=%v output=%s", dirName, strong, forcePathQuote, err, strings.TrimSpace(string(out)))
				if dirName == "shim&(bracket)" && !forcePathQuote {
					if err == nil || !bytes.Contains(out, []byte("was unexpected at this time")) {
						t.Errorf("unquoted path regression no longer reproduces: %v %s", err, out)
					}
				} else {
					var event nativeFixtureEvent
					if err != nil || json.Unmarshal(bytes.SplitN(out, []byte("\n"), 2)[0], &event) != nil || event.Event != "started" || !reflect.DeepEqual(event.Args, args) {
						t.Errorf("direct argv changed: %v %s", err, out)
					}
				}
				if _, e := os.Stat(canary); !os.IsNotExist(e) {
					t.Errorf("canary interpreted for %s strong=%v quote=%v: %v", dirName, strong, forcePathQuote, e)
				}
			}
		}
	}
}
