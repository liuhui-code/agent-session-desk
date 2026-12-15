package pet

import (
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/ui"
)

func TestOnlyAnyaRunningUsesWritingCadence(t *testing.T) {
	for _, dpi := range []int{96, 144, 192, 384} {
		tokens := ui.PetDesignAtDPI(dpi)
		for _, style := range []Style{Cat, Anya} {
			for _, kind := range []Kind{Idle, Running, Approval, Question, Unknown, Sync} {
				for _, blink := range []bool{false, true} {
					m := Model{Kind: kind, blink: blink}
					want := tokens.AlertMS
					switch kind {
					case Unknown, Sync:
						want = 0
					case Idle:
						want = tokens.OpenMS
						if blink {
							want = tokens.BlinkMS
						}
					case Running:
						if style == Anya {
							want = tokens.RunningMS
						}
					}
					if animationInterval(m, style, tokens) != want {
						t.Fatal("cadence changed", style, kind, dpi)
					}
				}
			}
		}
		if tokens.RunningMS != ui.PetDesign().RunningMS || tokens.RunningMS <= 0 {
			t.Fatal("DPI changed time units")
		}
	}
}
