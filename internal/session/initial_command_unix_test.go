//go:build !windows

package session

import (
	"os/exec"
	"strings"
	"testing"
)

func TestInitialCommandShellKeepsDirectoryAndContinuesAfterErrors(t *testing.T) {
	for _, command := range []string{"asd_missing_command_2718", "false", "'unterminated", "export ASD_PRESET=kept; cd /"} {
		t.Run(command, func(t *testing.T) {
			l, err := InitialCommandLaunch(command)
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(l.Executable, l.Args...)
			cmd.Dir = t.TempDir()
			cmd.Stdin = strings.NewReader("printf 'FOLLOWUP_3141:%s:%s\\n' \"$ASD_PRESET\" \"$PWD\"\nexit\n")
			out, err := cmd.CombinedOutput()
			if err != nil || !strings.Contains(string(out), "FOLLOWUP_3141:") {
				t.Fatalf("shell did not survive startup: %v %s", err, out)
			}
			if strings.HasPrefix(command, "export") && !strings.Contains(string(out), "FOLLOWUP_3141:kept:/") {
				t.Fatalf("preset context lost: %s", out)
			}
		})
	}
}
