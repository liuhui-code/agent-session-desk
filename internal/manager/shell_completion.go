package manager

import (
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/shellintegration"
)

func prepareNativeShell(l session.Launch) (session.Launch, error) {
	if runtime.GOOS != "windows" {
		return l, nil
	}
	enabled := os.Getenv("ASD_SHELL_COMPLETION")
	for _, entry := range l.Env {
		key, value, ok := strings.Cut(entry, "=")
		if ok && strings.EqualFold(key, "ASD_SHELL_COMPLETION") {
			enabled = value
		}
	}
	if enabled == "0" {
		args, _, err := shellintegration.PrepareWithDirectory(l.Executable, l.Args, "")
		if err != nil {
			return l, err
		}
		l.Args = args
		return l, nil
	}
	// Eligibility is checked before reading or creating any cache directory.
	_, eligible, err := shellintegration.PrepareArgs(l.Executable, l.Args, "# probe")
	if err != nil {
		return l, err
	}
	if !eligible {
		return l, nil
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return l, fmt.Errorf("shell completion cache unavailable; set ASD_SHELL_COMPLETION=0 to use the ordinary shell")
	}
	args, _, err := shellintegration.PrepareWithDirectory(l.Executable, l.Args, cache)
	if err != nil {
		return l, fmt.Errorf("shell completion setup failed; set ASD_SHELL_COMPLETION=0 to use the ordinary shell: %w", err)
	}
	l.Args = args
	return l, nil
}
