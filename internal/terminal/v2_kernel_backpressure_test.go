//go:build !windows

package terminal_test

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

// Real TCP no-reader, not a sleep after Write returns. One original shell,
// one native backend/Main, two independently credited bindings. No host paint
// or Windows ConPTY claim; the five-Session probe remains a separate topology.
func TestNativeKernelBackpressureKeepsSiblingClientResponsive(t *testing.T) {
	rounds, err := strconv.Atoi(os.Getenv("ASD_V2_SLOW_SOCKET_ROUNDS"))
	if err != nil {
		t.Skip("set ASD_V2_SLOW_SOCKET_ROUNDS=5 for repeated real TCP pressure")
	}
	if rounds < 1 || rounds > 5 {
		t.Fatal("rounds must be 1..5")
	}
	for round := range rounds {
		t.Run(strconv.Itoa(round), func(t *testing.T) {
			f, core, first := lineFixture(t, 500, 200)
			defer core.Close()
			ackFirst(t, core, first)
			budget := first.ProjectionBudget()
			first.Release()
			// 20,000 styled runs in a complete 500x200 bounded checkpoint.
			lineWrite(t, f, core, `stty -echo; printf '\033[2J\033[H'; r=0; while [ "$r" -lt 200 ]; do c=0; while [ "$c" -lt 100 ]; do printf '\033[38;5;%sm%05d' "$c" "$r"; c=$((c+1)); done; r=$((r+1)); done; printf '\033[HNO_READER_BASE'`, "NO_READER_BASE")
			v, err := core.Update(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if v.Header().Cols != 500 || v.Header().Rows != 200 {
				t.Fatal("geometry")
			}
			ackFirst(t, core, v)
			v.Release()
			socket, reader := endpointSocket(t, f)
			tcp, ok := socket.(*net.TCPConn)
			if !ok {
				t.Fatal("probe requires actual kernel TCP")
			}
			if err := tcp.SetReadBuffer(1024); err != nil {
				t.Fatal(err)
			}
			socket.SetDeadline(time.Now().Add(15 * time.Second))
			binding, err := wirev2.NewBinding(wirev2.BindRequest{
				RequestID: 1, Features: wirev2.BaseFeatures, Session: f.options.Session,
				PaneID: uint64(f.options.Pane), Cols: 500, Rows: 200,
			}, wirev2.BaseFeatures)
			if err != nil {
				t.Fatal(err)
			}
			payload, err := binding.Begin()
			if err != nil {
				t.Fatal(err)
			}
			sendEndpointMessage(t, socket, 1, payload)
			_ = reader // Intentionally do not read bound or first screen.
			deadline := time.Now().Add(3 * time.Second)
			var activeSince time.Time
			var stats map[string]uint64
			for {
				stats = f.memoryStats(t)
				if stats["v2-write-active"] > 0 {
					if activeSince.IsZero() {
						activeSince = time.Now()
					}
					if time.Since(activeSince) >= 100*time.Millisecond {
						break
					}
				} else {
					activeSince = time.Time{}
				}
				if time.Now().After(deadline) {
					t.Fatal("no sustained original socket Write: pressure not established", stats)
				}
				time.Sleep(10 * time.Millisecond)
			}
			started := time.Now()
			times := make([]int64, 0, 1000)
			ctx, stop := context.WithTimeout(context.Background(), 4*time.Second)
			for range 1000 {
				at := time.Now()
				result, err := core.SubmitText(ctx, ":\r")
				if err != nil || result.State != terminal.InputWritten || !result.CreditReturned {
					stop()
					t.Fatal("sibling input failed under actual socket backpressure", result, err)
				}
				times = append(times, time.Since(at).Microseconds())
			}
			stop()
			beforeClose := f.memoryStats(t)
			if beforeClose["v2-write-active"] == 0 {
				t.Fatal("slow Write had already retired; not a fairness observation", beforeClose)
			}
			socket.Close()
			deadline = time.Now().Add(time.Second)
			for {
				stats = f.memoryStats(t)
				if stats["v2-write-active"] == 0 {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("original slow Write not released", stats)
				}
				time.Sleep(10 * time.Millisecond)
			}
			if stats["v2-write-max-us"] < 100000 {
				t.Fatal("kernel pressure duration absent", stats)
			}
			if stats["transport-high"] > stats["transport-limit"] {
				t.Fatal("native pool exceeded")
			}
			lineWrite(t, f, core, `printf '\033[HNO_READER_AFTER'`, "NO_READER_AFTER")
			core.Close()
			if budget.Used() != 0 {
				t.Fatal("Go owners retained", budget.Used())
			}
			raw, _ := json.Marshal(map[string]any{"round": round, "inputs": 1000,
				"input_write_us": v2Quantiles(times), "elapsed_ms": time.Since(started).Milliseconds(),
				"native_pressure": stats, "go_after_close": budget.Used(),
				"scope": "same native pane/backend; actual unread TCP; no TUI/Windows"})
			t.Log(string(raw))
		})
	}
}
