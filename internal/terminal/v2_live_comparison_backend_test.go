//go:build !windows

package terminal_test

import (
	"context"
	"fmt"
	"net"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type liveComparisonWire struct {
	net.Conn
	bytes *atomic.Uint64
}

func (c *liveComparisonWire) Read(p []byte) (int, error) {
	n, e := c.Conn.Read(p)
	c.bytes.Add(uint64(n))
	return n, e
}
func comparisonCore(t *testing.T, f writerFixture) (*terminal.PSMuxV2View, *wirev2.DecodedView, *atomic.Uint64) {
	t.Helper()
	counter := new(atomic.Uint64)
	metered := f
	metered.dial = func(ctx context.Context) (net.Conn, error) {
		c, e := f.dial(ctx)
		if e != nil {
			return nil, e
		}
		return &liveComparisonWire{c, counter}, nil
	}
	c, v := openLineCore(t, metered)
	ackFirst(t, c, v)
	return c, v, counter
}
func comparisonCounter(v *wirev2.DecodedView) (uint64, bool) {
	var line strings.Builder
	for _, r := range v.Rows()[0].Runs {
		line.WriteString(r.Text)
	}
	if strings.HasPrefix(line.String(), "WIRE_SAMPLE_DONE") {
		return 0, true
	}
	const prefix = "WIRE_SAMPLE_"
	text := line.String()
	if !strings.HasPrefix(text, prefix) || len(text) < len(prefix)+12 {
		return 0, false
	}
	n, _ := strconv.ParseUint(text[len(prefix):len(prefix)+12], 10, 64)
	return n, false
}

func TestNativeLineLiveOutputMatchesForcedCheckpointWithBoundedWire(t *testing.T) {
	for repetition := 0; repetition < 5; repetition++ {
		t.Run(fmt.Sprint(repetition), func(t *testing.T) {
			f, seed, first := lineFixture(t, 500, 200)
			ackFirst(t, seed, first)
			if _, e := os.Stat("/usr/bin/perl"); e != nil {
				t.Fatal("controlled producer unavailable")
			}
			lineWrite(t, f, seed, `ASD_COMPARE_PID=$$; stty -echo; printf '\033[2J\033[H'; i=0; while [ "$i" -lt 200 ]; do printf '\033[31m%0250d\033[34m%0250d' "$i" "$i"; i=$((i+1)); done; printf '\033[1;1HGRID_READY'`, "GRID_READY")
			delta, dFirst, dWire := comparisonCore(t, f)
			defer delta.Close()
			defer dFirst.Release()
			full, fFirst, fWire := comparisonCore(t, f)
			defer full.Close()
			defer fFirst.Release()
			if dFirst.Header().Cols != 500 || dFirst.Header().Rows != 200 {
				t.Fatal("wrong effective viewport")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			dBytes, fBytes := dWire.Load(), fWire.Load()
			dBefore, fBefore := delta.ViewTransferStats(), full.ViewTransferStats()
			started := time.Now()
			r, e := seed.SubmitText(ctx, `/usr/bin/perl -MTime::HiRes -e '$|=1;$end=Time::HiRes::time()+2;for($i=0;Time::HiRes::time()<$end;$i++){printf "\e[1;1HWIRE_SAMPLE_%012d",$i;select(undef,undef,undef,0.01);}print "\e[1;1HWIRE_SAMPLE_DONE"; scalar <STDIN>;'`+"\n")
			if e != nil || r.State != terminal.InputWritten {
				t.Fatal(e)
			}
			type receipt struct {
				view            *wirev2.DecodedView
				frames, counter uint64
				err             error
			}
			collect := func(c *terminal.PSMuxV2View, force bool) chan receipt {
				done := make(chan receipt, 1)
				go func() {
					var result receipt
					for {
						var v *wirev2.DecodedView
						var err error
						if force {
							v, err = c.Checkpoint(ctx)
						} else {
							v, err = c.Update(ctx)
						}
						if err != nil {
							result.err = err
							done <- result
							return
						}
						h := v.Header()
						if err = c.Acknowledge(ctx, h.Epoch, h.Seq); err != nil {
							v.Release()
							result.err = err
							done <- result
							return
						}
						counter, finished := comparisonCounter(v)
						if counter > result.counter {
							result.counter = counter
						}
						result.frames++
						if finished {
							result.view = v
							done <- result
							return
						}
						v.Release()
					}
				}()
				return done
			}
			dDone, fDone := collect(delta, false), collect(full, true)
			dResult, fResult := <-dDone, <-fDone
			if dResult.err != nil || fResult.err != nil {
				t.Fatal(dResult.err, fResult.err)
			}
			defer dResult.view.Release()
			defer fResult.view.Release()
			if !reflect.DeepEqual(dResult.view.Rows(), fResult.view.Rows()) || dResult.frames < 10 || fResult.frames < 10 || dResult.counter < 10 || fResult.counter < 10 {
				row, left, right := -1, 0, 0
				for i, one := range dResult.view.Rows() {
					if !reflect.DeepEqual(one, fResult.view.Rows()[i]) {
						row = i
						for _, run := range one.Runs {
							left += len(run.Text)
						}
						for _, run := range fResult.view.Rows()[i].Runs {
							right += len(run.Text)
						}
						break
					}
				}
				t.Fatalf("final comparison: equal=%t first_changed_row=%d row_text_bytes=%d/%d frames=%d/%d source_counters=%d/%d",
					reflect.DeepEqual(dResult.view.Rows(), fResult.view.Rows()), row, left, right, dResult.frames, fResult.frames, dResult.counter, fResult.counter)
			}
			dAfter, fAfter := delta.ViewTransferStats(), full.ViewTransferStats()
			dTotal, fTotal := dAfter.JSONBytes-dBefore.JSONBytes, fAfter.JSONBytes-fBefore.JSONBytes
			if dAfter.Deltas <= dBefore.Deltas || fAfter.Deltas != fBefore.Deltas || dTotal*fResult.frames*5 >= fTotal*dResult.frames {
				t.Fatal("single-row normalized JSON did not save 80%", dAfter, fAfter)
			}
			t.Logf("500x200 concurrent source nominal_hz=100 seconds=%.3f delta_frames=%d full_frames=%d delta_json_bytes=%d full_json_bytes=%d delta_wire_bytes=%d full_wire_bytes=%d delta_observed_source_counter=%d full_observed_source_counter=%d final_rows_equal=true", time.Since(started).Seconds(), dResult.frames, fResult.frames, dTotal, fTotal, dWire.Load()-dBytes, fWire.Load()-fBytes, dResult.counter, fResult.counter)
			release, e := seed.SubmitText(ctx, "\n")
			if e != nil || release.State != terminal.InputWritten {
				t.Fatal("controlled producer release", e)
			}
			lineWrite(t, f, seed, `test "$$" = "$ASD_COMPARE_PID" && printf '\033[HCOMPARE_SHELL_KEPT'`, "COMPARE_SHELL_KEPT")
		})
	}
}

// A completion token is a source predicate, not a terminal revision/freeze.
// Two valid captures can both contain it while the shell changes nearby cells.
func TestNativeLiveComparisonEndMarkerDoesNotFreezeShellSource(t *testing.T) {
	f, c, first := lineFixture(t, 80, 20)
	defer c.Close()
	ackFirst(t, c, first)
	first.Release()
	lineWrite(t, f, c, `stty -echo; printf '\033[2J\033[HWIRE_SAMPLE_DONE'`, "WIRE_SAMPLE_DONE")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	before, err := c.Checkpoint(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer before.Release()
	ackFirst(t, c, before)
	lineWrite(t, f, c, `printf '\033[HWIRE_SAMPLE_DONE_NEXT'`, "WIRE_SAMPLE_DONE_NEXT")
	after, err := c.Checkpoint(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer after.Release()
	ackFirst(t, c, after)
	_, oldDone := comparisonCounter(before)
	_, newDone := comparisonCounter(after)
	if !oldDone || !newDone || reflect.DeepEqual(before.Rows(), after.Rows()) {
		t.Fatal("end marker incorrectly treated as an immutable source barrier")
	}
}
