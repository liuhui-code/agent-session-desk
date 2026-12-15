package pet

import "github.com/liuhui-code/agent-session-desk/internal/ui"

func (m Model) RunningFrame() int {
	if m.Kind != Running {
		return 0
	}
	return int(m.runPhase % 4)
}

func animationInterval(m Model, style Style, t ui.PetTokens) int {
	if m.Kind == Unknown || m.Kind == Sync {
		return 0
	}
	if m.Kind == Idle {
		if m.blink {
			return t.BlinkMS
		}
		return t.OpenMS
	}
	if m.Kind == Running && style == Anya {
		return t.RunningMS
	}
	return t.AlertMS
}
