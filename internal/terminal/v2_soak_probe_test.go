//go:build !windows

package terminal_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

// Opt-in, finite public output. Perl is only a deterministic fixture producer;
// it is not a product dependency. No input, terminal body or content hash saved.
func TestNativeLineContinuousOutputSoak(t *testing.T) {
	seconds, e := strconv.Atoi(os.Getenv("ASD_V2_SOAK_SECONDS"))
	if e != nil {
		t.Skip("explicit bounded ASD_V2_SOAK_SECONDS required")
	}
	if seconds < 10 || seconds > 1800 {
		t.Fatal("soak duration must be 10..1800s")
	}
	if _, e = os.Stat("/usr/bin/perl"); e != nil {
		t.Fatal("controlled fixture producer unavailable")
	}
	f, c, first := lineFixture(t, 500, 200)
	ackFirst(t, c, first)
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(seconds)*time.Second+time.Minute)
	defer cancel()
	// Cwd, shell token and marker belong exclusively to this temporary fixture.
	lineWrite(t, f, c, `stty -echo; ASD_SOAK_PID=$$; printf '\033[2J\033[HSOAK_READY'`, "SOAK_READY")
	perl := fmt.Sprintf(`$|=1; print "\e[2J\e[H"; for($r=0;$r<200;$r++){printf "\e[31m%%0250d\e[34m%%0250d",$r,$r;} $end=Time::HiRes::time()+%d; for($i=0;Time::HiRes::time()<$end;$i++){printf "\e[1;1HASD_SOAK_%%012d",$i;select(undef,undef,undef,0.01);} print "\e[1;1HASD_SOAK_DONE";`, seconds)
	command := "/usr/bin/perl -MTime::HiRes -e '" + perl + "'"
	result, e := c.SubmitText(ctx, command+"\n")
	if e != nil || result.State != terminal.InputWritten {
		t.Fatal("fixture not started", e)
	}
	started := time.Now()
	nextSample := started
	images := uint64(0)
	lastCounter := uint64(0)
	samples := 0
	for {
		view, err := c.Update(ctx)
		if err != nil {
			t.Fatal("continuous output failed", err)
		}
		h := view.Header()
		if h.Scope != first.Header().Scope || h.Cols != 500 || h.Rows != 200 {
			view.Release()
			t.Fatal("identity/geometry changed")
		}
		done := false
		if len(view.Rows()) > 0 {
			var line strings.Builder
			for _, r := range view.Rows()[0].Runs {
				line.WriteString(r.Text)
			}
			text := line.String()
			done = strings.HasPrefix(text, "ASD_SOAK_DONE")
			if strings.HasPrefix(text, "ASD_SOAK_") && len(text) >= 21 {
				n, err := strconv.ParseUint(text[9:21], 10, 64)
				if err == nil {
					lastCounter = n
				}
			}
		}
		ackFirst(t, c, view)
		view.Release()
		images++
		if !time.Now().Before(nextSample) || done {
			var goMemory runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&goMemory)
			native := f.memoryStats(t)
			rss, observed := ownedBackendRSS(f)
			if first.ProjectionBudget().Used() > wirev2.MaxJSONBudget || native["transport-high"] > native["transport-limit"] {
				t.Fatal("resource quota exceeded")
			}
			report := map[string]any{"seconds": time.Since(started).Seconds(), "images": images, "producer_last_counter": lastCounter, "go_budget": first.ProjectionBudget().Used(), "go_heap_live": goMemory.HeapAlloc, "go_total_alloc": goMemory.TotalAlloc, "goroutines": runtime.NumGoroutine(), "native_pool": native, "native_rss": rss, "rss_observed": observed, "wire": c.ViewTransferStats(), "done": done, "windows": false}
			data, _ := json.Marshal(report)
			t.Log(string(data))
			samples++
			nextSample = time.Now().Add(time.Minute)
		}
		if done {
			break
		}
		if time.Since(started) > time.Duration(seconds)*time.Second+20*time.Second {
			t.Fatal("finite producer did not complete")
		}
	}
	lineWrite(t, f, c, `test "$$" = "$ASD_SOAK_PID" && printf '\033[1;1HSOAK_ORIGINAL_AFTER'`, "SOAK_ORIGINAL_AFTER")
	budget := first.ProjectionBudget()
	first.Release()
	c.Close()
	if budget.Used() != 0 {
		t.Fatal("closed soak retained owner", budget.Used())
	}
	t.Logf("completed continuous output seconds=%d images=%d producer_iterations=%d samples=%d original_shell=true", seconds, images, lastCounter+1, samples)
}
