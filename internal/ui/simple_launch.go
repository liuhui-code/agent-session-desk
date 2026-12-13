package ui

import (
	"context"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/pathsuggest"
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

// Only defaults/configuration supply hidden launch details. An explicitly
// entered command becomes direct argv, not a shell line, and inherits no stale args/env.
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
		l.Args = nil
		l.Env = nil
	}
	if dir != "" {
		l.Dir = dir
	}
	if command != "" && (seed == nil || command != seed.Executable) {
		lookupDir, expandErr := pathsuggest.ExpandHome(l.Dir)
		if expandErr != nil {
			return l, expandErr
		}
		l.Executable, l.Args, err = session.ParseLaunchCommand(command, lookupDir)
		if err != nil {
			return l, err
		}
	}
	l.GroupID = group
	l.Name = strings.TrimSpace(name)
	return l, l.Validate()
}
