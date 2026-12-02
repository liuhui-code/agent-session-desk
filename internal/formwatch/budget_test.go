package formwatch

import (
	"sort"
	"testing"
	"time"
	"unsafe"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestFormScanBudget(t *testing.T) {
	// 160x50, 48 rows x 40 style runs, then prompt and blank cursor row.
	s := screen(fixturePrompt)
	s.Width, s.Height = 160, 50
	s.Rows = nil
	for range 48 {
		var row terminal.Row
		for range 40 {
			row.Runs = append(row.Runs, terminal.Run{Text: "log ", Width: 4})
		}
		s.Rows = append(s.Rows, row)
	}
	s.Rows = append(s.Rows, screen(fixturePrompt).Rows[0])
	s.Cursor.Y = 49
	samples := make([]time.Duration, 1000)
	for i := range samples {
		start := time.Now()
		_, found, known := detect(s)
		samples[i] = time.Since(start)
		if !found || !known {
			t.Fatal("budget fixture not classified")
		}
	}
	sort.Slice(samples, func(i, j int) bool { return samples[i] < samples[j] })
	allocs := testing.AllocsPerRun(100, func() { detect(s) })
	t.Logf("160x50 1921 runs 1000 scans: p50=%s p95=%s p99=%s max=%s allocs=%.0f tracker32_inline_bytes=%d", samples[499], samples[949], samples[989], samples[999], allocs, MaxForms*unsafe.Sizeof(entry{}))
	// A generous local regression guard, not Windows feedback latency acceptance.
	if samples[989] > 10*time.Millisecond || allocs > 512 {
		t.Fatal("bounded scan regression")
	}
}
