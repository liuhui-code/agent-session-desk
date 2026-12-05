package wirev2_test

import (
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"testing"
)

func TestPrepaidMouseReleaseEncodesWhenAllRemainingViewBudgetIsOccupied(t *testing.T) {
	budget := new(wirev2.ViewBudget)
	release, err := wirev2.ReserveMouseRelease(budget)
	if err != nil {
		t.Fatal(err)
	}
	defer release.Release()
	left := uint64(wirev2.MaxJSONBudget) - budget.Used()
	// Reserve includes its own lease header, so find the remaining exact charge.
	var pressure *wirev2.ViewLease
	for overhead := uint64(0); overhead < 256; overhead++ {
		pressure = budget.Reserve(left - overhead)
		if pressure != nil {
			break
		}
	}
	if pressure == nil {
		t.Fatal("cannot occupy remaining quota")
	}
	defer pressure.Release()
	m := wirev2.MouseCommand{Action: wirev2.MouseRelease, Button: 0, Modifiers: 7, X: 499, Y: 199, Gesture: 3}
	if err = wirev2.EncodeMouseRelease(release, 5, [16]byte{1}, m, 1, 2); err != nil {
		t.Fatal(err)
	}
	if err = release.AssignSequence(4); err != nil {
		t.Fatal(err)
	}
	if len(release.Bytes()) > 4096 {
		t.Fatal("release exceeded reserved encoded capacity")
	}
	if err = wirev2.EncodeMouseRelease(release, 6, [16]byte{1}, m, 1, 2); err == nil {
		t.Fatal("prepaid release reused")
	}
}
