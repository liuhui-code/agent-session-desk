package cli

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/liuhui-code/agent-session-desk/internal/backend"
	"github.com/liuhui-code/agent-session-desk/internal/config"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/ui"
)

func withQuickLaunch(settings ui.Options, opts backend.Options, stateDir, explicit string) ui.Options {
	metadata, _, pathErr := metadataPath(opts, stateDir)
	dir := filepath.Dir(metadata)
	if pathErr == nil {
		settings.ProfilesPath = filepath.Join(dir, "terminal-profiles.toml")
	}
	defaults := explicit
	if defaults == "" {
		defaults = filepath.Join(dir, "launch.toml")
	}
	settings.LoadProject = func(ctx context.Context) ([]session.Launch, error) { return config.LoadWorkspace(defaults, "default") }
	last := filepath.Join(dir, "last-launch.toml")
	prepare := func(ctx context.Context) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if pathErr != nil {
			return pathErr
		}
		if explicit == "" {
			l, err := session.DefaultTerminalLaunch()
			if err != nil {
				return err
			}
			return config.EnsureDefaultLaunch(defaults, l)
		}
		return nil
	}
	settings.LoadDefaultLaunch = func(ctx context.Context) (session.Launch, error) {
		if err := prepare(ctx); err != nil {
			return session.Launch{}, err
		}
		return config.LoadLaunch(defaults, "default")
	}
	settings.LoadQuickLaunch = func(ctx context.Context) (session.Launch, error) {
		if err := prepare(ctx); err != nil {
			return session.Launch{}, err
		}
		return config.LoadQuickLaunch(defaults, last)
	}
	settings.RememberLaunch = func(ctx context.Context, l session.Launch) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if pathErr != nil {
			return pathErr
		}
		return config.SaveLastLaunch(last, l)
	}
	return settings
}

func rememberCLIStart(ctx context.Context, opts backend.Options, stateDir string, l session.Launch) error {
	settings := withQuickLaunch(ui.Options{}, opts, stateDir, "")
	if err := settings.RememberLaunch(ctx, l); err != nil {
		return fmt.Errorf("terminal started; last launch settings could not be saved")
	}
	return nil
}
