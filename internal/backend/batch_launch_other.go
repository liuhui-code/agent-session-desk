//go:build !windows

package backend

import "github.com/liuhui-code/agent-session-desk/internal/session"

func physicalLaunch(_ string, l session.Launch) (session.Launch, error) { return l, nil }
