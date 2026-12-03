package backend

import (
	"errors"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"golang.org/x/sys/windows"
)

const batchCommandEnv = "ASD_INTERNAL_BATCH"

// The logical Launch remains the Agent's executable/argv. Only the physical
// psmux launch uses cmd, because CreateProcess cannot directly execute a batch
// file. Do not persist the generated environment or select cmd through PATH.
func physicalLaunch(kind string, l session.Launch) (session.Launch, error) {
	if kind != "psmux" {
		return l, nil
	}
	ext := strings.ToLower(filepath.Ext(l.Executable))
	if ext != ".cmd" && ext != ".bat" {
		return l, nil
	}
	for _, env := range l.Env {
		key, _, _ := strings.Cut(env, "=")
		if strings.EqualFold(key, batchCommandEnv) {
			return l, errors.New("environment key ASD_INTERNAL_BATCH is reserved for batch startup")
		}
	}
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return l, errors.New("cannot locate the Windows system command interpreter")
	}
	cmd := filepath.Join(system, "cmd.exe")
	if strings.ContainsAny(l.Executable, "\r\n\"") {
		return l, errors.New("batch startup requires a single-line Windows script path")
	}
	// Unlike CRT, cmd interprets &, ( and ) even without whitespace. A
	// resolved Windows file name cannot contain a quote; always quote it.
	parts := []string{`"` + l.Executable + `"`}
	for _, arg := range l.Args {
		if strings.ContainsAny(arg, "\r\n") {
			return l, errors.New("batch startup requires single-line arguments")
		}
		parts = append(parts, syscall.EscapeArg(arg))
	}
	body := strings.Join(parts, " ")
	// cmd's expansion limit is 8191 UTF-16 characters, independent of the
	// larger CreateProcess/environment limits. Include the interpreter prefix.
	if len(utf16.Encode([]rune(syscall.EscapeArg(cmd)+" /d /v:off /c "+body))) > 8191 {
		return l, errors.New("batch startup exceeds the Windows cmd 8191-character limit")
	}
	physical := l
	physical.Executable = cmd
	// A whitespace-free placeholder survives portable-pty's CRT quoting.
	// Expansion is one pass; parameter percent signs are not expanded again.
	physical.Args = []string{"/d", "/v:off", "/c", "%" + batchCommandEnv + "%"}
	physical.Env = append(append([]string(nil), l.Env...), batchCommandEnv+"="+body)
	return physical, nil
}
