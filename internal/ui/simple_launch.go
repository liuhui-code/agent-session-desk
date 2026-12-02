package ui

import (
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"strings"
)

func (m *Model) nextTabName() (string, error) {
	n := session.TabNames{Last: m.lastTabNumber}
	for _, v := range m.sessions {
		n.Observe(v.Title)
	}
	return n.Next()
}

// Only defaults/configuration supply hidden launch details. An explicitly
// entered executable is literal, not a shell line, and inherits no stale args/env.
func simpleLaunch(ctx context.Context, load func(context.Context) (session.Launch, error), seed *session.Launch, group, dir, name, command string) (session.Launch, error) {
	var l session.Launch
	var err error
	command = strings.TrimSpace(command)
	if seed != nil && command == seed.Executable {
		l = *seed
	} else if load != nil {
		l, err = load(ctx)
	} else {
		l, err = session.DefaultTerminalLaunch()
	}
	if err != nil {
		return l, err
	}
	if command != "" && (seed == nil || command != seed.Executable) {
		l.Executable = command
		l.Args = nil
		l.Env = nil
	}
	if dir != "" {
		l.Dir = dir
	}
	l.GroupID = group
	l.Name = strings.TrimSpace(name)
	return l, l.Validate()
}
