package pet

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/ui"
)

type formStreamService struct {
	waitingFrame, clearedFrame []byte
	expectedKind               Kind
	source                     session.Session
	screen                     chan bool
	writes                     atomic.Int32
}

func (s *formStreamService) List(context.Context) ([]session.Session, error) {
	return []session.Session{s.source}, nil
}
func (s *formStreamService) History(context.Context, int) ([]session.HistoryRecord, error) {
	return nil, nil
}
func (s *formStreamService) Preview(context.Context, session.Session, int) (session.Preview, error) {
	return session.Preview{}, nil
}
func (s *formStreamService) Attach(context.Context, session.Session) (*exec.Cmd, error) {
	return nil, fmt.Errorf("not used")
}
func (s *formStreamService) OpenTerminal(ctx context.Context, target session.Session, w, h int) (terminal.Connection, error) {
	if target.ID != s.source.ID || target.RunID != s.source.RunID || target.BackendID != s.source.BackendID {
		return nil, fmt.Errorf("wrong Run")
	}
	client, server := net.Pipe()
	go func() {
		defer server.Close()
		r := bufio.NewReader(server)
		_, _ = r.ReadString('\n')
		_, _ = fmt.Fprint(server, "OK\n")
		for range 4 {
			_, _ = r.ReadString('\n')
		}
		send := func(wait bool) error {
			if len(s.waitingFrame) > 0 {
				frame := s.clearedFrame
				if wait {
					frame = s.waitingFrame
				}
				_, err := fmt.Fprintf(server, "%s\n", frame)
				return err
			}
			rows := "[]"
			cursor := 0
			if wait {
				rows = `[{"runs":[{"text":"Allow the simulated operation? [y/N]","width":36}]}]`
				cursor = 1
			}
			_, err := fmt.Fprintf(server, `{"session_name":"synthetic-form","layout":{"type":"leaf","id":7,"active":true,"rows":%d,"cols":%d,"cursor_row":%d,"cursor_col":0,"rows_v2":%s}}`+"\n", h, w, cursor, rows)
			return err
		}
		if send(true) != nil {
			return
		}
		// Read the existing optional refresh commands concurrently; only this test
		// peer writes frames. Input would be counted independently, never answered.
		go func() {
			for {
				line, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if len(line) >= 9 && line[:9] == "send-keys" {
					s.writes.Add(1)
				}
			}
		}()
		for {
			select {
			case wait := <-s.screen:
				if send(wait) != nil {
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	return terminal.OpenPSMux(ctx, client, terminal.PSMuxOptions{Key: "synthetic", Session: target.BackendID, Pane: 7, Width: w, Height: h})
}

func TestUnreportedLiveFormActualPollToCompanionAndClear(t *testing.T) {
	testFormPollToCompanion(t, "", "")
}

func TestRecordedRealCodexFramesReachPetAndClearWithoutAnyAnswer(t *testing.T) {
	for _, kind := range []struct{ form, cleared string }{{"approval", "after"}, {"question", "question-answered"}} {
		t.Run(kind.form, func(t *testing.T) { testFormPollToCompanion(t, kind.form, kind.cleared) })
	}
}

func testFormPollToCompanion(t *testing.T, form, cleared string) {
	testFormServiceToCompanion(t, form, cleared, nil)
}

func testFormServiceToCompanion(t *testing.T, form, cleared string, svc *formStreamService) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if svc == nil {
		svc = &formStreamService{}
	}
	svc.source = session.Session{ID: "11111111111111111111111111111111", RunID: "22222222222222222222222222222222", BackendID: "synthetic-form", TerminalState: session.TerminalAvailable}
	svc.screen = make(chan bool, 1)
	if form != "" {
		load := func(name string) []byte {
			b, err := os.ReadFile("../formwatch/testdata/codex-0.173.0-" + name + ".json")
			if err != nil {
				t.Fatal(err)
			}
			var frame map[string]json.RawMessage
			if err = json.Unmarshal(b, &frame); err != nil {
				t.Fatal(err)
			}
			frame["session_name"], _ = json.Marshal(svc.source.BackendID)
			b, err = json.Marshal(frame)
			if err != nil {
				t.Fatal(err)
			}
			return b
		}
		svc.waitingFrame, svc.clearedFrame = load(form), load(cleared)
	}
	c := NewCompanion(nil)
	m := ui.NewWithOptions(ctx, svc, ui.Options{AttentionObserver: c.Publish})
	defer m.Close()
	messages := make(chan tea.Msg, 64)
	var run func(tea.Cmd)
	run = func(cmd tea.Cmd) {
		if cmd == nil {
			return
		}
		go func() {
			v := cmd()
			select {
			case messages <- v:
			case <-ctx.Done():
			}
		}()
	}
	_, cmd := m.Update(tea.WindowSizeMsg{Width: 120, Height: 32})
	run(cmd)
	run(m.Init())
	waiting, clearing := false, false
	for {
		select {
		case msg := <-messages:
			if batch, ok := msg.(tea.BatchMsg); ok {
				for _, cmd := range batch {
					run(cmd)
				}
				continue
			}
			_, cmd := m.Update(msg)
			run(cmd)
			v := c.snapshot()
			projection := projectObservation(v, time.Now())
			if !waiting && projection.Count == 1 {
				if svc.expectedKind != "" && projection.Kind != svc.expectedKind {
					t.Fatal("wrong form kind", projection.Kind)
				}
				if projection.Label() != "WAIT?" || !v.Items[0].Inferred || v.Items[0].Source.RunID != svc.source.RunID {
					t.Fatal("wrong projection/Run")
				}
				waiting = true
				svc.screen <- false
			}
			if waiting && projection.Count == 0 {
				clearing = true
			}
			if clearing {
				if (projection.Label() != "FREE" && projection.Label() != "RUN") || svc.writes.Load() != 0 {
					t.Fatal("bad clear or automatic answer")
				}
				return
			}
		case <-ctx.Done():
			t.Fatalf("live pipeline deadline: waiting=%v clearing=%v", waiting, clearing)
		}
	}
}
