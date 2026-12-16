package ui

import (
	"fmt"
	"path/filepath"
	"reflect"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/pathsuggest"
	"github.com/liuhui-code/agent-session-desk/internal/profiles"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func (m *Model) saveProfiles(next profiles.Library, id string) tea.Cmd {
	d := m.profiles.dialog
	d.busy = true
	d.notice = "Saving preset…"
	if d.deleting {
		d.notice = "Removing preset…"
	}
	before, path, ctx := d.library, m.profiles.path, m.ctx
	return func() tea.Msg {
		current, err := profiles.Load(path)
		if err == nil && !reflect.DeepEqual(current, before) {
			err = fmt.Errorf("Presets changed on disk; reopen before saving")
		}
		if err == nil {
			err = ctx.Err()
		}
		if err == nil {
			err = profiles.Save(path, next)
		}
		return profilesSaved{d, next, id, err}
	}
}
func (m *Model) deleteProfile() tea.Cmd {
	p, ok := m.selectedProfile()
	if !ok {
		return nil
	}
	d := m.profiles.dialog
	next := profiles.Library{Version: 1}
	for _, item := range d.library.Profiles {
		if item.ID != p.ID {
			next.Profiles = append(next.Profiles, item)
		}
	}
	return m.saveProfiles(next, "")
}

// The preset's command is startup code in a new ordinary shell, never input
// written into an existing terminal. Direct programs/argv remain author config.
func buildProfileLaunch(p profiles.Profile, base session.Launch, group session.Group, configDir string) (session.Launch, error) {
	l, err := session.InitialCommandLaunch(p.Command)
	if err != nil {
		return l, err
	}
	l.Name = p.Name
	l.GroupID = group.ID
	l.Env = append([]string(nil), base.Env...)
	if base.Dir != "" {
		l.Dir = base.Dir
	}
	if group.DefaultDir != "" {
		l.Dir = group.DefaultDir
	}
	if p.Dir != "" {
		l.Dir, err = pathsuggest.ExpandHome(p.Dir)
		if err != nil {
			return l, err
		}
		if !filepath.IsAbs(l.Dir) {
			l.Dir = filepath.Join(configDir, l.Dir)
		}
	}
	return l, l.Validate()
}
func (m *Model) launchProfile() tea.Cmd {
	if m.profileUnavailable() {
		return nil
	}
	p, ok := m.selectedProfile()
	if !ok {
		return nil
	}
	d := m.profiles.dialog
	d.busy = true
	d.notice = "Opening new terminal…"
	path, load, save, ctx, service, epoch := m.profiles.path, m.loadDefaultLaunch, m.rememberLaunch, m.ctx, m.service.(launchService), m.deletionEpoch
	return func() tea.Msg {
		result := profileOpened{dialog: d, epoch: epoch, notice: "Preset launch settings unavailable; check command and directory"}
		lib, err := profiles.Load(path)
		current := false
		if err == nil {
			for _, item := range lib.Profiles {
				if item == p {
					current = true
					break
				}
			}
		}
		if !current {
			result.err = fmt.Errorf("Preset changed; reopen before launching")
			result.notice = result.err.Error()
			return result
		}
		var base session.Launch
		if load != nil {
			base, err = load(ctx)
		}
		var l session.Launch
		if err == nil {
			l, err = buildProfileLaunch(p, base, d.group, filepath.Dir(path))
		}
		if err == nil {
			l, err = session.ResolveLaunch(l)
		}
		if err == nil {
			err = ctx.Err()
		}
		if err != nil {
			result.err = fmt.Errorf("Preset launch settings unavailable")
			return result
		}
		result.dir = l.Dir
		result.notice = ""
		result.session, result.err = service.Start(ctx, l)
		result.rememberErr = rememberSuccessfulLaunch(ctx, save, l, result.session, result.err)
		return result
	}
}
