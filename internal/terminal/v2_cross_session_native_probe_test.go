//go:build !windows

package terminal_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// The product topology is one owned backend per Session. This exercises that
// topology, not arbitrary split panes under one AppState. The bounded pause is
// at the ORIGINAL native write, and both original write and flush still run.
func TestNativeSlowCallKeepsOtherSessionInputsResponsive(t *testing.T) {
	rounds, e := strconv.Atoi(os.Getenv("ASD_V2_CROSS_NATIVE_ROUNDS"))
	if e != nil {
		t.Skip("set ASD_V2_CROSS_NATIVE_ROUNDS=5 and ASD_V2_CROSS_NATIVE_BACKEND")
	}
	if rounds < 1 || rounds > 5 || os.Getenv("ASD_V2_CROSS_NATIVE_BACKEND") == "" {
		t.Fatal("explicit bounded fixture and rounds 1..5 required")
	}
	t.Setenv("ASD_WRITER_BACKEND", os.Getenv("ASD_V2_CROSS_NATIVE_BACKEND"))
	for round := range rounds {
		t.Run(strconv.Itoa(round), func(t *testing.T) {
			marker := filepath.Join(t.TempDir(), "native-entered")
			fixtures := make([]writerFixture, 5)
			clients := make([]*terminal.PSMuxV2View, 5)
			for i := range fixtures {
				fixtures[i] = ownedWriterFixtureEnv(t, []string{"ASD_TEST_NATIVE_WRITE_ENTERED=" + marker})
				endpointShellMarker(t, fixtures[i], `ASD_NATIVE_FAIR_PID=$$; printf '\033[2J\033[HFAIR_READY\n'`, "FAIR_READY")
				if i == 0 {
					modeReader(t, fixtures[i], `    import select
    got=sys.stdin.buffer.read(1)
    extra=bool(select.select([0],[],[],0.05)[0])
    print("FAIR_NATIVE_ONCE" if got==b"Z" and not extra else "FAIR_NATIVE_BAD",flush=True)`)
				}
				clients[i], _ = modeClient(t, fixtures[i])
			}
			defer func() {
				for _, c := range clients {
					c.Close()
				}
			}()
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			slow := make(chan modeInputAnswer, 1)
			go func() {
				r, err := clients[0].SubmitText(ctx, "Z")
				slow <- modeInputAnswer{r, err}
			}()
			until := time.Now().Add(time.Second)
			for {
				if _, err := os.Stat(marker); err == nil {
					break
				}
				if time.Now().After(until) {
					t.Fatal("original native call did not enter")
				}
				time.Sleep(time.Millisecond)
			}
			type answer struct {
				times []int64
				err   error
			}
			fast := make(chan answer, 4)
			started := time.Now()
			for _, c := range clients[1:] {
				go func(c *terminal.PSMuxV2View) {
					a := answer{times: make([]int64, 0, 1000)}
					for range 1000 {
						at := time.Now()
						r, err := c.SubmitText(ctx, ":\r")
						if err != nil || r.State != terminal.InputWritten || !r.CreditReturned {
							a.err = err
							break
						}
						a.times = append(a.times, time.Since(at).Microseconds())
					}
					fast <- a
				}(c)
			}
			for i := range 4 {
				a := <-fast
				if a.err != nil || len(a.times) != 1000 {
					t.Fatal("other Session did not complete 1000 single deliveries", i, a.err, len(a.times))
				}
				q := v2Quantiles(a.times)
				raw, _ := json.Marshal(map[string]any{"round": round, "fast_session": i + 1,
					"inputs": 1000, "written_us": q, "windows": false})
				t.Log(string(raw))
			}
			if _, err := os.Stat(marker + ".done"); err == nil {
				t.Fatal("native delay ended before fast Session measurements; not pressure evidence")
			}
			t.Logf("four sessions completed while original call paused: %d us", time.Since(started).Microseconds())
			written := <-slow
			if written.err != nil || written.result.State != terminal.InputWritten {
				t.Fatal("original native input did not finish", written.err)
			}
			waitPublicMarker(t, fixtures[0], "FAIR_NATIVE_ONCE")
			for i, c := range clients {
				c.Close()
				endpointShellMarker(t, fixtures[i], `test "$$" = "$ASD_NATIVE_FAIR_PID" && printf '\033[HFAIR_ORIGINAL_KEPT\n'`, "FAIR_ORIGINAL_KEPT")
			}
		})
	}
}
