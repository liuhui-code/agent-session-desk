package ui

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/profiles"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func (m *Model) editProfile(existing bool) tea.Cmd {
	d := m.profiles.dialog
	p := profiles.Profile{}
	if existing {
		var ok bool
		p, ok = m.selectedProfile()
		if !ok {
			return nil
		}
	} else {
		if len(d.library.Profiles) >= profiles.MaxProfiles {
			d.notice = "Preset limit reached"
			return nil
		}
		id, err := session.NewID()
		if err != nil {
			d.notice = "Could not allocate preset identity"
			return nil
		}
		p.ID = id
	}
	e := &profileEditor{id: p.ID}
	for _, placeholder := range []string{"Preset name", "Blank: current group/default directory", "Optional: codex, npm run dev, git status"} {
		f := textinput.New()
		f.CharLimit = launchFieldLimit
		f.Placeholder = placeholder
		f.Prompt = m.tokens.search.prompt
		f.SetVirtualCursor(false)
		f.SetStyles(m.styles.formInput)
		f.KeyMap.Paste.SetEnabled(false)
		e.fields = append(e.fields, f)
	}
	for i, value := range []string{p.Name, p.Dir, p.Command} {
		e.fields[i].SetValue(value)
	}
	d.input.Blur()
	d.editor = e
	d.notice = ""
	m.sizeProfiles()
	return e.fields[0].Focus()
}
func (m *Model) focusProfileField(index int) tea.Cmd {
	e := m.profiles.dialog.editor
	for i := range e.fields {
		e.fields[i].Blur()
	}
	e.focus = index
	if index < len(e.fields) {
		return e.fields[index].Focus()
	}
	return nil
}
func (m *Model) profileEditorKey(msg tea.KeyPressMsg) tea.Cmd {
	d := m.profiles.dialog
	e := d.editor
	switch msg.String() {
	case "esc", "ctrl+c":
		d.editor = nil
		d.notice = ""
		m.sizeProfiles()
		return d.input.Focus()
	case "ctrl+s":
		return m.saveProfileEditor()
	case "tab", "shift+tab":
		step := 1
		if msg.String() == "shift+tab" {
			step = -1
		}
		return m.focusProfileField((e.focus + step + len(e.fields) + 1) % (len(e.fields) + 1))
	case "enter":
		if e.focus == len(e.fields) {
			return m.saveProfileEditor()
		}
		return m.focusProfileField(e.focus + 1)
	}
	if e.focus >= len(e.fields) {
		return nil
	}
	if len(e.fields[e.focus].Value())+len(msg.Text) > launchFieldLimit {
		d.notice = "Field exceeds byte limit"
		return nil
	}
	var cmd tea.Cmd
	e.fields[e.focus], cmd = e.fields[e.focus].Update(msg)
	return cmd
}
func (m *Model) profileEditorPaste(msg tea.PasteMsg) tea.Cmd {
	d := m.profiles.dialog
	e := d.editor
	if e.focus >= len(e.fields) {
		return nil
	}
	if strings.ContainsAny(msg.Content, "\r\n\t") || len(e.fields[e.focus].Value())+len(msg.Content) > launchFieldLimit {
		d.notice = "Preset fields require one line within the byte limit"
		return nil
	}
	var cmd tea.Cmd
	e.fields[e.focus], cmd = e.fields[e.focus].Update(msg)
	return cmd
}
func (m *Model) saveProfileEditor() tea.Cmd {
	d := m.profiles.dialog
	e := d.editor
	p := profiles.Profile{ID: e.id, Name: strings.TrimSpace(e.fields[0].Value()), Dir: e.fields[1].Value(), Command: e.fields[2].Value()}
	next := profiles.Library{Version: 1, Profiles: append([]profiles.Profile(nil), d.library.Profiles...)}
	found := false
	for i := range next.Profiles {
		if next.Profiles[i].ID == p.ID {
			next.Profiles[i] = p
			found = true
			break
		}
	}
	if !found {
		next.Profiles = append(next.Profiles, p)
	}
	if err := profiles.Validate(next); err != nil {
		d.notice = err.Error()
		return nil
	}
	return m.saveProfiles(next, p.ID)
}
