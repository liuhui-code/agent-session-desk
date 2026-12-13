package ui

import (
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"testing"
)

func TestFirstCommandCreatesOrdinaryTerminalInsteadOfResolvingCommand(t *testing.T) {
	load := func(context.Context) (session.Launch, error) {
		return session.Launch{Executable: "configured-agent", Args: []string{"old-agent-flag"}, Dir: "/preset", Env: []string{"PRESET=kept"}}, nil
	}
	got, err := simpleLaunch(context.Background(), load, nil, "group", "", "preset", "asd_command_that_does_not_exist_2718")
	shell, _ := session.DefaultTerminalLaunch()
	if err != nil || got.Executable != shell.Executable {
		t.Fatalf("first command replaced ordinary terminal: executable=%q err=%v", got.Executable, err)
	}
	if got.Dir != "/preset" || got.GroupID != "group" || len(got.Env) != 1 || got.Env[0] != "PRESET=kept" {
		t.Fatalf("ordinary terminal context lost: %#v", got)
	}
}
