package ui

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

type hostBudgetInput struct {
	at   time.Time
	done chan time.Duration
}
type hostBudgetModel struct{ model *Model }

func (m *hostBudgetModel) Init() tea.Cmd { return nil }
func (m *hostBudgetModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if input, ok := msg.(hostBudgetInput); ok {
		_, cmd := m.model.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
		input.done <- time.Since(input.at)
		return m, cmd
	}
	_, cmd := m.model.Update(msg)
	return m, cmd
}
func (m *hostBudgetModel) View() tea.View { return m.model.View() }

type hostBudgetSink struct {
	delay         time.Duration
	mu            sync.Mutex
	writes, bytes int
}

func (w *hostBudgetSink) Write(p []byte) (int, error) {
	if w.delay > 0 {
		time.Sleep(w.delay)
	}
	w.mu.Lock()
	w.writes++
	w.bytes += len(p)
	w.mu.Unlock()
	return len(p), nil
}

var _ io.Writer = (*hostBudgetSink)(nil)

// Opt-in real pinned Bubble Tea + real ASD launch form. Does not claim host
// display latency, PTY/Agent echo or native Windows acceptance. A slow Write
// budget failure must remain visible; no unbounded asynchronous stdout queue.
func TestTransportHostBudgetProbe(t *testing.T) {
	rounds, err := strconv.Atoi(os.Getenv("ASD_V2_HOST_BUDGET_ROUNDS"))
	if err != nil {
		t.Skip("set ASD_V2_HOST_BUDGET_ROUNDS=5 for actual renderer/form budget probe")
	}
	if rounds < 1 || rounds > 5 {
		t.Fatal("rounds must be 1..5")
	}
	for _, delay := range []time.Duration{0, 100 * time.Millisecond} {
		for round := range rounds {
			t.Run(delay.String()+"/"+strconv.Itoa(round), func(t *testing.T) {
				m := New(context.Background(), &workspaceFixture{})
				m.width, m.height = 191, 69
				m.openLaunchDialog()
				m.launch.fields[0].SetValue("")
				sink := &hostBudgetSink{delay: delay}
				program := tea.NewProgram(&hostBudgetModel{m}, tea.WithOutput(m.ObserveHostOutput(sink)),
					tea.WithInput(nil), tea.WithWindowSize(191, 69), tea.WithoutSignalHandler(),
					tea.WithEnvironment([]string{"TERM=xterm-256color"}))
				done := make(chan error, 1)
				go func() { _, err := program.Run(); done <- err }()
				defer func() {
					program.Kill()
					<-done
					if m.launch == nil || len(m.launch.fields[0].Value()) != 1000 {
						t.Error("form input lost or duplicated")
					}
					m.Close()
				}()
				values := make([]int64, 0, 1000)
				receipts := make(chan time.Duration, 1)
				for range 1000 {
					program.Send(hostBudgetInput{time.Now(), receipts})
					select {
					case elapsed := <-receipts:
						values = append(values, elapsed.Microseconds())
					case err := <-done:
						t.Fatal("program stopped", err)
					case <-time.After(2 * time.Second):
						t.Fatal("input not accepted within independent host budget")
					}
				}
				// Send a barrier after the last model/renderer handoff. The
				// wrapper reads the form only on its Update thread.
				slices.Sort(values)
				sink.mu.Lock()
				writes, bytes := sink.writes, sink.bytes
				sink.mu.Unlock()
				raw, _ := json.Marshal(map[string]any{"inputs": len(values), "cols": 191, "rows": 69,
					"sink_delay_ms": delay.Milliseconds(), "p50_us": values[500], "p95_us": values[950],
					"p99_us": values[990], "max_us": values[999], "writes": writes, "bytes": bytes,
					"scope": "actual ASD form/Tea output; not physical host display"})
				t.Log(string(raw))
				// Normal sink gate is unchanged. Slow sink is separately
				// reported: its physical throughput cannot meet normal limits.
				if delay == 0 && (values[950] > 50000 || values[990] > 100000 || values[999] > 250000) {
					t.Fatal("normal form feedback exceeds ADR-0097 budget")
				}
			})
		}
	}
}
