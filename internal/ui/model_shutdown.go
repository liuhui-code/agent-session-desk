package ui

// Close releases model work and the physical output boundary. The caller must
// invoke it after Program.Run returns, including external errors and signals.
// It never stops a Session. Internal quit actions use prepareQuit so the
// framework can finish its final paint and restore the terminal first.
func (m *Model) Close() {
	m.prepareQuit()
	m.closeHostOutput()
}
