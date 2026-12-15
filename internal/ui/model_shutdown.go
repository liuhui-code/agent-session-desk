package ui

// Close releases model work and the physical output boundary. The caller must
// invoke it after Program.Run returns, including external errors and signals.
// It never stops a Session. Internal quit actions use prepareQuit so the
// framework can finish its final paint and restore the terminal first.
func (m *Model) Close() {
	m.prepareQuit()
	m.closeHostOutput()
}

// prepareQuit revokes model work while Program.Run still owns the output.
func (m *Model) prepareQuit() {
	if d := m.profiles.dialog; d != nil && d.cancel != nil {
		d.cancel()
	}
	m.profiles.dialog = nil
	m.presentation = workspacePresentation{}
	m.closed = true
	if d := m.snippets.dialog; d != nil && d.cancel != nil {
		d.cancel()
	}
	m.snippets.dialog = nil
	if d := m.recoveryUI.center; d != nil && d.cancel != nil {
		d.cancel()
	}
	m.recoveryUI.center = nil
	m.attention.center, m.attention.centerIntent = nil, nil
	if m.workspace != nil {
		m.workspace.closeViews()
	}
	m.launchSeed = nil
	m.launch = nil
	m.groupDialog, m.groupIntent = nil, nil
	m.groupOrder = nil
	m.sessionOrder = nil
	if m.groupRemoval != nil && m.groupRemoval.cancel != nil {
		m.groupRemoval.cancel()
	}
	m.groupRemoval, m.groupRemovalIntent = nil, nil
	m.sessionStop, m.sessionStopIntent = nil, nil
	m.sessionDeletion, m.sessionDeletionIntent = nil, nil
	m.search = nil
	m.rename = nil
	m.renameTarget = nil
	m.densitySettings = nil
	m.cancelHistory()
	m.cancel()
	if m.previewCancel != nil {
		m.previewCancel()
	}
}
