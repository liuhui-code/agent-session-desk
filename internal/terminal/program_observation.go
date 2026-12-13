package terminal

import "github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"

// ProgramObservation carries native scalar evidence without granting input rights.
type ProgramObservation = wirev2.ProgramObservation

// ProgramObservationCurrent only preserves a previously applied report while
// the negotiated original stream remains supervised. It never refreshes the
// report timestamp or grants input/approval authority.
func (c *PSMuxV2Connection) ProgramObservationCurrent() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.checkLocked() != nil || !c.applied || c.needsCapture {
		return false
	}
	c.core.mu.Lock()
	defer c.core.mu.Unlock()
	return c.core.programObservation && !c.core.closed
}
