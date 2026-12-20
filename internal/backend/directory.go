package backend

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

// CurrentDirectory reads the original pane's reported directory on demand.
// It does not use the manager's cwd, launch a shell, or modify terminal input.
func (b *Backend) CurrentDirectory(ctx context.Context, target session.Session) (string, error) {
	before, err := b.validateTarget(ctx, target)
	if err != nil {
		return "", err
	}
	if before.Command != target.Command {
		return "", fmt.Errorf("original pane unavailable")
	}
	program, err := b.directoryPane(ctx, target.BackendID, before.PaneID)
	if err != nil {
		return "", err
	}
	format := "#{pane_current_path}"
	// PowerShell tracks its provider location separately from the Windows
	// process cwd. pane_path is the parser's OSC report without native fallback.
	if b.kind == "psmux" && (directoryPowerShell(program) || directoryProgramUnknown(program) && directoryPowerShell(before.Command)) {
		format = "#{pane_path}"
	}
	out, err := b.run(ctx, 4096, b.paneArgs(target.BackendID, before.PaneID, "display-message", "-p", format)...)
	if err != nil {
		return "", err
	}
	directory := strings.TrimSuffix(strings.TrimSuffix(out.text, "\n"), "\r")
	if out.truncated || !utf8.ValidString(directory) || strings.IndexFunc(directory, unicode.IsControl) >= 0 ||
		strings.HasPrefix(directory, "//") || strings.HasPrefix(directory, `\\`) || !filepath.IsAbs(directory) {
		return "", fmt.Errorf("pane directory unknown; use an absolute Markdown path")
	}
	after, err := b.validateTarget(ctx, target)
	if err != nil || after != before {
		return "", fmt.Errorf("original pane changed during directory lookup")
	}
	current, err := b.directoryPane(ctx, target.BackendID, before.PaneID)
	if err != nil || current != program {
		return "", fmt.Errorf("original pane changed during directory lookup")
	}
	return directory, nil
}

func (b *Backend) directoryPane(ctx context.Context, name, pane string) (string, error) {
	if b.kind != "psmux" {
		state, _ := b.observePane(ctx, name, pane)
		if state != session.TerminalAvailable {
			return "", fmt.Errorf("original pane unavailable")
		}
		return "", nil
	}
	out, err := b.run(ctx, maxControlBytes, b.paneArgs(name, pane, "display-message", "-p", "#{pane_id}|#{pane_dead}|#{pane_current_command}")...)
	if err != nil {
		return "", err
	}
	parts := strings.SplitN(strings.TrimRight(out.text, "\r\n"), "|", 3)
	if out.truncated || len(parts) != 3 || parts[0] != pane || parts[1] != "0" ||
		!utf8.ValidString(parts[2]) || strings.IndexFunc(parts[2], unicode.IsControl) >= 0 {
		return "", fmt.Errorf("original pane unavailable")
	}
	return parts[2], nil
}

func directoryPowerShell(program string) bool {
	name := directoryProgramName(program)
	return name == "powershell" || name == "pwsh"
}

func directoryProgramUnknown(program string) bool {
	switch directoryProgramName(program) {
	case "", "shell", "conhost", "openconsole":
		return true
	default:
		return false
	}
}

func directoryProgramName(program string) string {
	name := strings.Trim(strings.TrimSpace(program), `"`)
	return strings.TrimSuffix(strings.ToLower(name[strings.LastIndexAny(name, `/\`)+1:]), ".exe")
}
