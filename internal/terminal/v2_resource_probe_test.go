//go:build !windows

package terminal_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type v2LatencySample struct{ P50, P95, P99, Max int64 }

func v2Quantiles(values []int64) v2LatencySample {
	slices.Sort(values)
	return v2LatencySample{values[len(values)/2], values[len(values)*95/100], values[len(values)*99/100], values[len(values)-1]}
}
func ownedBackendRSS(f writerFixture) (int64, bool) {
	if f.pid <= 0 {
		return 0, false
	}
	out, e := exec.Command("/bin/ps", "-o", "rss=", "-p", strconv.Itoa(f.pid)).Output()
	if e != nil {
		return 0, false
	}
	rss, e := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64)
	return rss * 1024, e == nil
}

// Native writes and image consumption only, not TUI Update/View, physical paint,
// Windows working set, or whole-A/B accounting. Five is five independent owned
// Session servers, matching the product topology; the extra slow client shares
// the first pane's Main/pool. No simulated Agent or user terminal content.
func TestNativeLineResourceAndFairnessProbe(t *testing.T) {
	rounds, e := strconv.Atoi(os.Getenv("ASD_V2_RESOURCE_ROUNDS"))
	if e != nil {
		t.Skip("explicit ASD_V2_RESOURCE_ROUNDS=5 enables bounded resource probe")
	}
	if rounds < 1 || rounds > 5 {
		t.Fatal("rounds must be 1..5")
	}
	for _, count := range []int{1, 5} {
		for repetition := 0; repetition < rounds; repetition++ {
			t.Run(strconv.Itoa(count)+"/"+strconv.Itoa(repetition), func(t *testing.T) {
				var before runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&before)
				fixtures := make([]writerFixture, count)
				cores := make([]*terminal.PSMuxV2View, count)
				firsts := make([]*wirev2.DecodedView, count)
				budgets := make([]*wirev2.ViewBudget, count)
				nativeBefore := int64(0)
				rssSamples := 0
				for i := range count {
					f, c, v := lineFixture(t, 500, 200)
					fixtures[i], cores[i], firsts[i] = f, c, v
					budgets[i] = v.ProjectionBudget()
					ackFirst(t, c, v)
					lineWrite(t, f, c, `stty -echo; printf '\033[2J\033[H'; i=0; while [ "$i" -lt 200 ]; do printf '\033[31m%0250d\033[34m%0250d' "$i" "$i"; i=$((i+1)); done; printf '\033[1;1HRESOURCE_BASE'`, "RESOURCE_BASE")
					next, err := c.Update(context.Background())
					if err != nil {
						t.Fatal(err)
					}
					if next.Header().Cols != 500 || next.Header().Rows != 200 {
						t.Fatal("effective viewport differs", next.Header().Cols, next.Header().Rows)
					}
					ackFirst(t, c, next)
					next.Release()
					if rss, ok := ownedBackendRSS(f); ok {
						nativeBefore += rss
						rssSamples++
					}
				}
				slow, slowFirst := openLineCore(t, fixtures[0])
				ackFirst(t, slow, slowFirst)
				slowBefore := slow.ViewTransferStats()
				sample := func() map[string]uint64 {
					m := map[string]uint64{"go_budget": 0, "native_pool": 0, "native_high": 0, "view_json_bytes": 0, "view_checkpoints": 0, "view_deltas": 0}
					for i := range count {
						m["go_budget"] += budgets[i].Used()
						n := fixtures[i].memoryStats(t)
						m["native_pool"] += n["transport-bytes"]
						m["native_high"] += n["transport-high"]
						stats := cores[i].ViewTransferStats()
						m["view_json_bytes"] += stats.JSONBytes
						m["view_checkpoints"] += stats.Checkpoints
						m["view_deltas"] += stats.Deltas
						if budgets[i].Used() > wirev2.MaxJSONBudget || n["transport-high"] > n["transport-limit"] {
							t.Fatal("shared budget exceeded")
						}
					}
					return m
				}
				checkpoints := []map[string]uint64{sample()}
				writes, updates := make([]int64, 0, 1000), make([]int64, 0, 100)
				ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
				defer cancel()
				started := time.Now()
				for n := 0; n < 1000; n++ {
					c := cores[n%count]
					at := time.Now()
					result, err := c.SubmitText(ctx, ":\r")
					writes = append(writes, time.Since(at).Microseconds())
					if err != nil || result.State != terminal.InputWritten || !result.CreditReturned {
						t.Fatal("write lost or replay uncertain", n, err)
					}
					if n%10 == 9 {
						at = time.Now()
						viewClient := cores[(n/10)%count]
						v, err := viewClient.Update(ctx)
						if err != nil {
							t.Fatal(err)
						}
						updates = append(updates, time.Since(at).Microseconds())
						ackFirst(t, viewClient, v)
						v.Release()
					}
					if (n+1)%250 == 0 {
						checkpoints = append(checkpoints, sample())
					}
				}
				if slow.ViewTransferStats() != slowBefore {
					t.Fatal("unread peer built/transferred unsolicited images")
				}
				// Exactly its own base advances when the slow consumer finally asks.
				latest, err := slow.Update(ctx)
				if err != nil {
					t.Fatal("slow peer cannot catch up", err)
				}
				latest.Release()
				slowFirst.Release()
				slow.Close()
				for i, c := range cores {
					lineWrite(t, fixtures[i], c, `printf '\033[1;1HRESOURCE_FINAL'`, "RESOURCE_FINAL")
				}
				elapsed := time.Since(started)
				nativeAfter := int64(0)
				rssAfterSamples := 0
				for _, f := range fixtures {
					if rss, ok := ownedBackendRSS(f); ok {
						nativeAfter += rss
						rssAfterSamples++
					}
				}
				var after runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&after)
				for i, c := range cores {
					firsts[i].Release()
					c.Close()
					if budgets[i].Used() != 0 {
						t.Fatal("closed owner retained quota", budgets[i].Used())
					}
				}
				nativeClosed := make([]map[string]uint64, count)
				for i, f := range fixtures {
					nativeClosed[i] = f.memoryStats(t)
				}
				report := map[string]any{"sessions": count, "repetition": repetition, "cols": 500, "rows": 200, "style_runs_per_initial_row": 2, "inputs": len(writes), "images": len(updates), "elapsed_seconds": elapsed.Seconds(), "native_write_us": v2Quantiles(writes), "capture_and_assemble_us": v2Quantiles(updates), "budgets": checkpoints, "native_rss_before": nativeBefore, "native_rss_after": nativeAfter, "rss_observed_before": rssSamples, "rss_observed_after": rssAfterSamples, "go_heap_before": before.HeapAlloc, "go_heap_after": after.HeapAlloc, "go_total_alloc_delta": after.TotalAlloc - before.TotalAlloc, "native_closed": nativeClosed, "tui_feedback_measured": false, "windows": false}
				data, _ := json.Marshal(report)
				t.Log(string(data))
			})
		}
	}
}
