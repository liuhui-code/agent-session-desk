package ui

import (
	"context"
	"errors"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/profiles"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

type profileUIState struct {
	path      string
	dialog    *profileDialog
	group     session.Group
	uncertain bool
}
type profileDialog struct {
	input                          textinput.Model
	library                        profiles.Library
	rows                           []int
	cursor                         int
	group                          session.Group
	editor                         *profileEditor
	loading, busy, ready, deleting bool
	notice                         string
	cancel                         context.CancelFunc
}
type profileEditor struct {
	id         string
	fields     []textinput.Model
	focus      int
	existing   bool
	validation bool
	paste      *profileClipboardRequest
}
type profilesLoaded struct {
	dialog  *profileDialog
	library profiles.Library
	err     error
}
type profilesSaved struct {
	dialog   *profileDialog
	library  profiles.Library
	selected string
	err      error
}
type profileOpened struct {
	dialog           *profileDialog
	epoch            uint64
	session          session.Session
	dir              string
	notice           string
	err, rememberErr error
}

func (m *Model) beginProfiles() tea.Cmd {
	m.profiles.group = m.selectedGroup()
	return m.navigateWorkspace(workspaceProfiles)
}
func (m *Model) openProfiles() tea.Cmd {
	if _, ok := m.service.(launchService); !ok {
		return nil
	}
	d := &profileDialog{group: m.profiles.group, input: textinput.New()}
	d.input.CharLimit = searchQueryLimit
	d.input.Placeholder = "Search presets…"
	d.input.Prompt = m.tokens.search.prompt
	d.input.SetVirtualCursor(false)
	d.input.SetStyles(m.styles.formInput)
	d.input.KeyMap.Paste.SetEnabled(false)
	m.profiles.dialog = d
	m.workspace.focused = false
	m.sizeProfiles()
	if m.profiles.path == "" {
		d.notice = "Preset configuration unavailable"
		return d.input.Focus()
	}
	return tea.Batch(d.input.Focus(), m.loadProfiles())
}

func (m *Model) profilesEvent(msg tea.Msg) (tea.Cmd, bool) {
	switch v := msg.(type) {
	case profileClipboardResult:
		return m.finishProfileClipboardPaste(v), true
	case profilesLoaded:
		d := m.profiles.dialog
		if d != v.dialog {
			return nil, true
		}
		d.loading = false
		if v.err != nil {
			d.notice = "Presets unavailable; check configuration"
			if errors.Is(v.err, profiles.ErrVersion) {
				d.notice = "Unsupported Profiles version; original file preserved"
			}
			return nil, true
		}
		d.library = v.library
		d.ready = true
		m.filterProfiles("")
		return nil, true
	case profilesSaved:
		d := m.profiles.dialog
		if d != v.dialog {
			return nil, true
		}
		d.busy = false
		if v.err != nil {
			d.notice = v.err.Error()
			d.deleting = false
			return nil, true
		}
		d.library = v.library
		d.editor = nil
		d.deleting = false
		d.input.SetValue("")
		d.notice = "Preset saved"
		if v.selected == "" {
			d.notice = "Preset removed"
		}
		m.filterProfiles(v.selected)
		m.sizeProfiles()
		return d.input.Focus(), true
	case profileOpened:
		d := m.profiles.dialog
		if d != v.dialog {
			return nil, true
		}
		d.busy = false
		if !m.deletionReceiptCurrent(v.epoch, v.session) {
			m.profiles.dialog = nil
			m.status = "Session state changed; inspect sessions before opening"
			return m.loadSessions(), true
		}
		if v.err != nil {
			m.profiles.uncertain = v.session.ID != ""
			d.notice = "Terminal creation failed; no retry sent"
			if v.notice != "" {
				d.notice = v.notice
			}
			if m.profiles.uncertain {
				d.notice = "Launch outcome unknown; inspect sessions before reopening the UI"
			}
			return nil, true
		}
		m.profiles.dialog = nil
		m.listGeneration++
		if m.listCancel != nil {
			m.listCancel()
		}
		m.status = ""
		if v.rememberErr != nil {
			m.status = "Terminal created; last launch settings could not be saved"
		}
		return tea.Batch(m.acceptLaunchedSession(v.session), m.rememberDirectory(v.dir)), true
	}
	d := m.profiles.dialog
	if d == nil {
		return nil, false
	}
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = max(0, v.Width), max(0, v.Height)
		if d.editor != nil && !m.profileFits() {
			d.editor.cancelClipboardPaste()
		}
		m.sizeProfiles()
		return nil, true
	case tea.KeyReleaseMsg, tea.MouseReleaseMsg, tea.MouseMotionMsg:
		return nil, true
	case tea.MouseClickMsg:
		if !d.busy && !d.loading {
			return m.profileClick(v), true
		}
		return nil, true
	case tea.MouseWheelMsg:
		if m.profileFits() && d.editor == nil && !d.busy && !d.loading && !d.deleting {
			if v.Button == tea.MouseWheelUp {
				d.cursor = max(0, d.cursor-1)
			} else {
				d.cursor = min(max(0, len(d.rows)-1), d.cursor+1)
			}
		}
		return nil, true
	case tea.KeyPressMsg:
		if d.busy {
			return nil, true
		}
		if !m.profileFits() {
			if v.String() == "esc" || v.String() == "ctrl+c" {
				if d.editor != nil {
					return m.profileEditorKey(v), true
				}
				d.deleting = false
				return m.closeProfiles(), true
			}
			return nil, true
		}
		if d.deleting {
			switch v.String() {
			case "y", "Y":
				return m.deleteProfile(), true
			case "esc", "ctrl+c", "enter":
				d.deleting = false
				d.notice = ""
			}
			return nil, true
		}
		if d.editor != nil {
			return m.profileEditorKey(v), true
		}
		switch v.String() {
		case "esc", "ctrl+c":
			return m.closeProfiles(), true
		case "up":
			d.cursor = max(0, d.cursor-1)
			return nil, true
		case "down":
			d.cursor = min(max(0, len(d.rows)-1), d.cursor+1)
			return nil, true
		case "ctrl+n":
			if d.ready {
				return m.editProfile(false), true
			}
			return nil, true
		case "ctrl+e":
			if d.ready {
				return m.editProfile(true), true
			}
			return nil, true
		case "delete":
			if _, ok := m.selectedProfile(); ok && d.ready {
				d.deleting = true
				d.notice = "Remove only this preset? y Remove · Esc Cancel"
			}
			return nil, true
		case "enter":
			return m.launchProfile(), true
		}
		if d.loading || !d.ready {
			return nil, true
		}
		if len(d.input.Value())+len(v.Text) > searchQueryLimit*4 {
			d.notice = "Search exceeds byte limit"
			return nil, true
		}
		var cmd tea.Cmd
		d.input, cmd = d.input.Update(v)
		m.filterProfiles("")
		return cmd, true
	case tea.PasteMsg:
		if !m.profileFits() || d.busy || d.loading || d.deleting || !d.ready {
			return nil, true
		}
		if d.editor != nil {
			return m.profileEditorPaste(v), true
		}
		if strings.ContainsAny(v.Content, "\r\n\t") || len(d.input.Value())+len(v.Content) > searchQueryLimit*4 {
			d.notice = "Search requires one short line"
			return nil, true
		}
		var cmd tea.Cmd
		d.input, cmd = d.input.Update(v)
		m.filterProfiles("")
		return cmd, true
	}
	return nil, false
}

func (m *Model) profileUnavailable() bool {
	d := m.profiles.dialog
	if d == nil || !d.ready || d.loading || d.busy || d.editor != nil || d.deleting {
		return true
	}
	if m.profiles.uncertain {
		d.notice = "Inspect the previous launch before reopening the UI"
		return true
	}
	visible := false
	for _, hit := range m.profilesFrame().hits {
		visible = visible || hit.action == "select" && hit.index == d.cursor
	}
	if m.width < m.tokens.profiles.minWidth || m.height < m.tokens.profiles.minHeight || !visible {
		d.notice = "Enlarge terminal to open a preset"
		return true
	}
	return false
}
func (m *Model) closeProfiles() tea.Cmd {
	d := m.profiles.dialog
	if d != nil && d.cancel != nil {
		d.cancel()
	}
	m.profiles.dialog = nil
	return m.connectWorkspace()
}
func (m *Model) filterProfiles(id string) {
	d := m.profiles.dialog
	d.rows = nil
	d.cursor = 0
	q := strings.ToLower(strings.TrimSpace(d.input.Value()))
	for i, p := range d.library.Profiles {
		if strings.Contains(strings.ToLower(p.Name), q) {
			d.rows = append(d.rows, i)
			if p.ID == id {
				d.cursor = len(d.rows) - 1
			}
		}
	}
}
func (m *Model) selectedProfile() (profiles.Profile, bool) {
	d := m.profiles.dialog
	if d == nil || d.cursor < 0 || d.cursor >= len(d.rows) {
		return profiles.Profile{}, false
	}
	return d.library.Profiles[d.rows[d.cursor]], true
}
func (m *Model) loadProfiles() tea.Cmd {
	d := m.profiles.dialog
	d.loading = true
	ctx, cancel := context.WithTimeout(m.ctx, 5*time.Second)
	d.cancel = cancel
	path := m.profiles.path
	return func() tea.Msg {
		defer cancel()
		if ctx.Err() != nil {
			return profilesLoaded{dialog: d, err: ctx.Err()}
		}
		lib, err := profiles.Load(path)
		return profilesLoaded{d, lib, err}
	}
}
