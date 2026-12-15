package ui

import tea "charm.land/bubbletea/v2"

// A confirmation belongs to navigation, even if its repeats arrive after an
// asynchronous creation/open hands focus to a terminal. Only an explicit host
// repeat can be discarded: a fresh Enter must remain usable on VT hosts that
// do not report releases or repeats. Never guess a release from elapsed time.
func (m *Model) consumeConfirmationEnterRepeat(msg tea.Msg) bool {
	switch v := msg.(type) {
	case tea.KeyReleaseMsg:
		if v.Code == tea.KeyEnter {
			m.confirmationEnter = false
		}
	case tea.KeyPressMsg:
		if v.Code != tea.KeyEnter || v.Mod & ^(tea.ModCapsLock|tea.ModNumLock|tea.ModScrollLock) != 0 {
			m.confirmationEnter = false
			return false
		}
		if v.IsRepeat {
			return m.confirmationEnter
		}
		m.confirmationEnter = m.launch != nil || m.profiles.dialog != nil || (m.workspace != nil && !m.workspace.focused)
	}
	return false
}
