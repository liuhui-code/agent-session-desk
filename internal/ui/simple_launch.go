package ui

import (
	"context"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"strings"
)

func (m *Model) nextTabName() (string, error) {
	used := make(map[string]bool, len(m.sessions))
	for _, v := range m.sessions {
		used[v.Title] = true
	}
	for n := 1; ; n++ {
		name := fmt.Sprintf("tab_%d", n)
		if !used[name] {
			return name, nil
		}
	}
}

// Defaults supply the ordinary terminal's directory/environment. The optional
// command is shell startup text, rather than the terminal's executable.
func simpleLaunch(ctx context.Context, load func(context.Context) (session.Launch, error), seed *session.Launch, group, dir, name, command string) (session.Launch, error) {
	var l session.Launch
	var err error
	if seed != nil && strings.TrimSpace(command) == seed.Executable {
		l = *seed
	} else if load != nil {
		l, err = load(ctx)
	} else {
		l, err = session.DefaultTerminalLaunch()
	}
	if err != nil {
		return l, err
	}
	if dir != "" {
		l.Dir = dir
	}
	if strings.TrimSpace(command) != "" && (seed == nil || strings.TrimSpace(command) != seed.Executable) {
		shell, shellErr := session.InitialCommandLaunch(command)
		err = shellErr
		if err != nil {
			return l, err
		}
		l.Executable, l.Args = shell.Executable, shell.Args
	}
	l.GroupID = group
	l.Name = strings.TrimSpace(name)
	return l, l.Validate()
}
