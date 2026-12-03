package backend

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/formwatch"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func TestWindowsPsmuxNativeLiveFormObservation(t *testing.T) {
	checkNativeFormObservation(t, newNativeHarness(t))
}

func TestWindowsCommandLiveFormObservationBothBackends(t *testing.T) {
	for _, portable := range []bool{false, true} {
		t.Run(fmt.Sprintf("portable-%v", portable), func(t *testing.T) { checkNativeFormObservation(t, commandHarness(t, portable)) })
	}
}

// Controlled PowerShell screen, not a real Windows Codex or a desktop pet.
// No client-attach/resize is used to acquire the form or make it disappear.
func checkNativeFormObservation(t *testing.T, h *nativeHarness) {
	path := filepath.Join(h.dir, "controlled-form.ps1")
	script := `[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false)
$e=[char]27
[Console]::Write($e+'[2J'+$e+'[H'+$e+'[?25l'+"  Would you like to run the following command?` + "`r`n`r`n" + `"+$e+'[4;1H'+"› 1. Yes, proceed (y)` + "`r`n" + `  2. No, and tell Codex what to do differently (esc)` + "`r`n`r`n" + `  Press enter to confirm or esc to cancel")
$null=[Console]::ReadLine()
[Console]::Write($e+'[2J'+$e+'[H'+$e+'[?25h'+'ASD_FORM_CLEARED')
$null=[Console]::ReadLine()
`
	if err := os.WriteFile(path, append([]byte{0xef, 0xbb, 0xbf}, []byte(script)...), 0600); err != nil {
		t.Fatal(err)
	}
	s := h.start(session.Launch{Name: "controlled form observation", Executable: "powershell.exe", Args: []string{"-NoLogo", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", path}, Dir: h.dir})
	var last session.Preview
	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("test-owned controlled grid: truncated=%v text=%q", last.Truncated, last.Text)
		}
	})
	waitNative(t, h.ctx, "read original live form", func(_ context.Context) error {
		p, err := h.b.ObserveLiveForm(h.ctx, s)
		if err != nil {
			return err
		}
		last = p
		if p.Truncated || !formwatch.ScanVisible(p.Text).Found {
			return fmt.Errorf("controlled visible form not yet observed")
		}
		return nil
	})
	h.sendLine(s, "cancel-controlled-fixture")
	waitNative(t, h.ctx, "read cleared original live grid", func(_ context.Context) error {
		p, err := h.b.ObserveLiveForm(h.ctx, s)
		if err != nil {
			return err
		}
		if !strings.Contains(p.Text, "ASD_FORM_CLEARED") || formwatch.ScanVisible(p.Text).Found {
			return fmt.Errorf("clear not observed")
		}
		return nil
	})
	h.stop(s)
}
