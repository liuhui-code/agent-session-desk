//go:build windows

package pet

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/ui"
)

func TestWindowsAnyaRunningPaintsAllWritingPhases(t *testing.T) {
	if os.Getenv("ASD_NATIVE_PET_INTERACTIVE") != "1" {
		t.Skip("explicit interactive desktop required")
	}
	tokens := ui.PetDesign()
	duration := time.Duration(tokens.RunningMS*9) * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), duration+20*time.Second)
	defer cancel()
	report := filepath.Join(t.TempDir(), "writing.json")
	c := NewCompanion(func(Activation) {})
	c.Publish(session.AttentionSnapshot{ObservedAt: time.Now(), Freshness: session.ObservationFresh, Activity: session.SessionActivity{Total: 1}})
	if err := Run(ctx, Options{Live: c, Style: Anya, Duration: duration, Report: report}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(report)
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Paints                            int   `json:"paints"`
		Mask                              uint8 `json:"working_phase_mask"`
		State                             Kind  `json:"state"`
		Style                             Style `json:"style"`
		ForegroundBefore, ForegroundAfter uintptr
	}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	if result.State != Running || result.Style != Anya || result.Paints < 5 || result.Mask != 15 {
		t.Fatalf("writing timer did not paint a complete loop: %+v", result)
	}
	if result.ForegroundBefore != result.ForegroundAfter {
		t.Fatal("pet creation stole foreground")
	}
	t.Logf("original native pet: paints=%d phase-mask=%04b foreground-preserved=true", result.Paints, result.Mask)
}
