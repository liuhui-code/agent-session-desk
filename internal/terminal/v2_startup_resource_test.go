//go:build !windows

package terminal_test

import (
	"encoding/json"
	"os"
	"runtime"
	"strconv"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

// Start with already-live ordinary shells but NO view clients. Include newly
// created v2 threads/socket buffers in native RSS delta. OS-sampled macOS RSS,
// Go heap and quoted capacity remain separate. Does not accept Windows budgets.
func TestNativeWholeViewStartupResourceProbe(t *testing.T) {
	rounds, err := strconv.Atoi(os.Getenv("ASD_V2_STARTUP_ROUNDS"))
	if err != nil {
		t.Skip("set ASD_V2_STARTUP_ROUNDS=5 for native view-startup budget")
	}
	if rounds < 1 || rounds > 5 {
		t.Fatal("rounds must be 1..5")
	}
	for round := range rounds {
		t.Run(strconv.Itoa(round), func(t *testing.T) {
			binary := os.Getenv("ASD_V2_LINE_BACKEND")
			if binary == "" {
				t.Fatal("explicit fixed candidate required")
			}
			t.Setenv("ASD_WRITER_BACKEND", binary)
			fixtures := make([]writerFixture, 5)
			cores := make([]*terminal.PSMuxV2View, 5)
			budgets := make([]*wirev2.ViewBudget, 5)
			for i := range 5 {
				fixtures[i] = ownedWriterFixture(t)
				endpointShellMarker(t, fixtures[i], `ASD_STARTUP_SHELL=$$; printf '\033[HSTARTUP_IDLE'`, "STARTUP_IDLE")
			}
			var before runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&before)
			goroutinesBefore := runtime.NumGoroutine()
			baseline := int64(0)
			for _, f := range fixtures {
				rss, ok := ownedBackendRSS(f)
				if !ok {
					t.Fatal("baseline RSS missing")
				}
				baseline += rss
			}
			record := func(phase string) {
				rss, quote, high := int64(0), uint64(0), uint64(0)
				for _, f := range fixtures {
					value, ok := ownedBackendRSS(f)
					if !ok {
						t.Fatal("RSS missing", phase)
					}
					rss += value
					s := f.memoryStats(t)
					quote += s["transport-bytes"]
					high += s["transport-high"]
					if s["transport-high"] > s["transport-limit"] {
						t.Fatal("pool exceeded", phase)
					}
				}
				goQuote := uint64(0)
				for _, b := range budgets {
					if b != nil {
						goQuote += b.Used()
					}
				}
				var now runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&now)
				raw, _ := json.Marshal(map[string]any{"round": round, "phase": phase, "sessions": 5,
					"backend_rss_before": baseline, "backend_rss": rss, "backend_rss_delta": rss - baseline,
					"go_heap_before": before.HeapAlloc, "go_heap": now.HeapAlloc, "go_quote": goQuote,
					"go_goroutines_before": goroutinesBefore, "go_goroutines": runtime.NumGoroutine(),
					"native_quote": quote, "native_high_sum": high, "windows": false})
				t.Log(string(raw))
			}
			for i, f := range fixtures {
				c, v := openLineCore(t, f)
				cores[i] = c
				budgets[i] = v.ProjectionBudget()
				ackFirst(t, c, v)
				v.Release()
			}
			defer func() {
				for _, c := range cores {
					if c != nil {
						c.Close()
					}
				}
			}()
			record("five-normal-120x32")
			// One large dense view in the five-Session topology, as ADR §9.
			c := cores[0]
			c.Close()
			f := fixtures[0]
			f.options.Width, f.options.Height = 500, 200
			c, v := openLineCore(t, f)
			cores[0] = c
			budgets[0] = v.ProjectionBudget()
			ackFirst(t, c, v)
			v.Release()
			lineWrite(t, f, c, `stty -echo; printf '\033[2J\033[H'; r=0; while [ "$r" -lt 200 ]; do k=0; while [ "$k" -lt 100 ]; do printf '\033[38;5;%sm%05d' "$k" "$r"; k=$((k+1)); done; r=$((r+1)); done; printf '\033[HSTARTUP_DENSE'`, "STARTUP_DENSE")
			record("one-dense-500x200")
			for _, c := range cores {
				c.Close()
			}
			for _, b := range budgets {
				if b.Used() != 0 {
					t.Fatal("Go owners retained")
				}
			}
			record("all-views-closed-shells-still-live")
			for _, f := range fixtures {
				c, first := openLineCore(t, f)
				ackFirst(t, c, first)
				first.Release()
				lineWrite(t, f, c, `test "$$" = "$ASD_STARTUP_SHELL" && printf '\033[HSTARTUP_SHELL_KEPT'`, "STARTUP_SHELL_KEPT")
				c.Close()
			}
		})
	}
}
