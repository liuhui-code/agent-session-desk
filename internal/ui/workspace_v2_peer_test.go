package ui

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type uiV2Input struct{ run, operation, text string }
type uiV2Service struct {
	subscribeGate       <-chan struct{}
	subscribeStarted    chan<- struct{}
	inputGate           <-chan struct{}
	inputStarted        chan<- struct{}
	wheel               bool
	wheelModifiers      []uint8
	copy                bool
	copyPointer         bool
	subscribeOnly, yank bool
	clipboard           bool
	receipts            []string
	mouse               bool
	initialText         string
	*workspaceFixture
	t       *testing.T
	mu      sync.Mutex
	seen    []uiV2Input
	budgets map[string]*wirev2.ViewBudget
	peers   map[string]net.Conn
	next    byte
}

func writeUIV2(w io.Writer, kind wirev2.Kind, id uint64, data []byte) error {
	f, e := wirev2.NewFragments(wirev2.Message{Kind: kind, ID: id, Data: data})
	if e != nil {
		return e
	}
	for {
		record, ok := f.Next()
		if !ok {
			return nil
		}
		if e = wirev2.WriteRecord(w, record); e != nil {
			return e
		}
	}
}
func uiV2Screen(scope wirev2.ViewScope, seq uint64) []byte {
	return []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint","binding":"%x","backend_epoch":"%x","pane_epoch":"%x","session_name":"owned","pane_id":0,"view_epoch":1,"seq":%d,"base_seq":0,"cols":1,"rows":1,"cursor_row":0,"cursor_col":0,"hide_cursor":false,"cursor_shape":255,"alternate_screen":false,"wants_mouse":false,"copy_mode":false,"scroll_offset":0,"rows_v2":[{"runs":[{"text":"x","fg":"default","bg":"default","flags":0,"width":1}]}]}`, scope.Binding, scope.BackendEpoch, scope.PaneEpoch, seq))
}
func uiV2FeatureScreen(scope wirev2.ViewScope, seq uint64, features wirev2.Features) []byte {
	data := uiV2Screen(scope, seq)
	if features&wirev2.CopyPointer != 0 {
		data = []byte(strings.Replace(string(data), `"cols":1`, `"cols":4`, 1))
	}
	if features&wirev2.ProgramMouse != 0 {
		data = []byte(strings.ReplaceAll(strings.ReplaceAll(string(data), `"wants_mouse":false`, `"wants_mouse":true`), `"cols":1`, `"cols":4`))
	}
	if features&wirev2.CopyInteraction != 0 {
		data = []byte(strings.Replace(string(data), `"copy_mode":false`, `"copy_mode":true`, 1))
	}
	return data
}
func (s *uiV2Service) serve(peer net.Conn, scope wirev2.ViewScope, features wirev2.Features, run string) error {
	defer peer.Close()
	r := bufio.NewReader(peer)
	if line, e := r.ReadString('\n'); e != nil || line != "AUTH synthetic\n" {
		return fmt.Errorf("fixture auth")
	}
	if _, e := io.WriteString(peer, "OK\n"); e != nil {
		return e
	}
	if line, e := r.ReadString('\n'); e != nil || line != wirev2.TransportStart {
		return fmt.Errorf("fixture selector")
	}
	if _, e := io.WriteString(peer, wirev2.TransportAck); e != nil {
		return e
	}
	d := new(wirev2.Decoder)
	m, e := d.NextControl(r)
	if e != nil {
		return e
	}
	bind, e := wirev2.DecodeBindRequest(m.Data)
	if e != nil {
		return e
	}
	cols := uint16(1)
	if features&(wirev2.ProgramMouse|wirev2.CopyPointer) != 0 {
		cols = 4
	}
	view := uiV2FeatureScreen(scope, 1, features)
	if s.initialText != "" {
		// This test-only payload contains ASCII terminal output.
		cols = uint16(len(s.initialText))
		body, _ := json.Marshal(s.initialText)
		view = []byte(strings.Replace(string(view), `"cols":1`, fmt.Sprintf(`"cols":%d`, cols), 1))
		view = []byte(strings.Replace(string(view), `"text":"x","fg":"default","bg":"default","flags":0,"width":1`,
			fmt.Sprintf(`"text":%s,"fg":"default","bg":"default","flags":0,"width":%d`, body, cols), 1))
	}
	bound, e := wirev2.EncodeBound(wirev2.Bound{RequestID: bind.RequestID, Features: features, Scope: scope, Cols: cols, Rows: 1})
	if e != nil {
		return e
	}
	if e = writeUIV2(peer, wirev2.Control, 1, bound); e != nil {
		return e
	}
	if e = writeUIV2(peer, wirev2.View, 2, view); e != nil {
		return e
	}
	message, seq, total := uint64(3), uint64(1), uint64(0)
	epoch := uint64(1)
	mutated := false
	inCopy := s.copy
	scrollOffset := uint64(0)
	send := func(kind wirev2.Kind, p []byte) error { e := writeUIV2(peer, kind, message, p); message++; return e }
	for {
		m, e = d.Next(r)
		if e != nil {
			if errors.Is(e, io.EOF) || errors.Is(e, io.ErrUnexpectedEOF) || errors.Is(e, net.ErrClosed) {
				return nil
			}
			return e
		}
		var q struct {
			Delivery   uint64 `json:"delivery_seq"`
			Type       string
			ID         uint64 `json:"request_id"`
			Seq        uint64 `json:"input_seq"`
			CopyAction string `json:"copy_action"`
			Operation  string
			Payload    string `json:"payload_b64"`
			Mouse      struct {
				Action    string `json:"action"`
				Modifiers uint8  `json:"modifiers"`
			} `json:"mouse"`
			Nonce uint64
		}
		if e = json.Unmarshal(m.Data, &q); e != nil {
			return e
		}
		if m.Kind == wirev2.Input {
			s.mu.Lock()
			gate, started := s.inputGate, s.inputStarted
			s.mu.Unlock()
			if gate != nil && run == "first-run" && q.CopyAction == "pointer-down" {
				select {
				case started <- struct{}{}:
				default:
				}
				<-gate
			}
			text, e := base64.StdEncoding.DecodeString(q.Payload)
			if e != nil {
				return e
			}
			s.mu.Lock()
			value := string(text)
			if q.Operation == "mouse" {
				value = q.Mouse.Action
			}
			operation := q.Operation
			if operation == "copy" {
				operation += ":" + q.CopyAction
			}
			s.seen = append(s.seen, uiV2Input{run, operation, value})
			s.mu.Unlock()
			if q.Operation == "wheel" {
				s.mu.Lock()
				s.wheelModifiers = append(s.wheelModifiers, q.Mouse.Modifiers)
				s.mu.Unlock()
				mutated = true
				native := !inCopy
				queued := 0
				if native {
					queued = 1
					if e = send(wirev2.Control, []byte(fmt.Sprintf(`{"schema":1,"type":"received","request_id":%d,"input_seq":%d,"binding":"%x","queued_items":0,"reason":""}`, q.ID, q.Seq, scope.Binding))); e != nil {
						return e
					}
				} else {
					if q.Mouse.Action == "wheel-up" {
						scrollOffset += 3
					} else {
						scrollOffset = 0
					}
				}
				if e = send(wirev2.Control, []byte(fmt.Sprintf(`{"schema":1,"type":"wheel_result","request_id":%d,"input_seq":%d,"binding":"%x","cols":%d,"rows":1,"copy_mode":%t,"scroll_offset":%d,"native_written":%t,"queued_items":%d}`, q.ID, q.Seq, scope.Binding, cols, inCopy, scrollOffset, native, queued))); e != nil {
					return e
				}
			} else if q.Operation == "copy" {
				mutated = true
				yankID := 0
				if s.yank && q.CopyAction == "key" && value == "Enter" {
					yankID, inCopy = 7, false
					payload := []byte(fmt.Sprintf(`{"schema":1,"type":"clipboard","binding":"%x","backend_epoch":"%x","pane_epoch":"%x","event_id":7,"delivery_seq":1,"source":"user_yank","audience":"origin_binding","request_id":%d,"selector":"c","text_b64":"%s"}`, scope.Binding, scope.BackendEpoch, scope.PaneEpoch, q.ID, base64.StdEncoding.EncodeToString([]byte("public user yank 中文"))))
					for n := 0; n < 2; n++ {
						if e = send(wirev2.Event, payload); e != nil {
							return e
						}
					}
				}
				if q.CopyAction == "exit" {
					inCopy = false
				}
				result := []byte(fmt.Sprintf(`{"schema":1,"type":"copy_state_result","request_id":%d,"input_seq":%d,"binding":"%x","cols":%d,"rows":1,"copy_mode":%t,"scroll_offset":0,"yank_event_id":%d}`, q.ID, q.Seq, scope.Binding, cols, inCopy, yankID))
				if q.CopyAction == "exit" {
					result = []byte(strings.Replace(string(result), `,"yank_event_id":0`, "", 1))
				}
				if e = send(wirev2.Control, result); e != nil {
					return e
				}
			} else {
				for _, kind := range []string{"received", "input_written"} {
					items := 0
					if kind == "input_written" {
						items = 1
					}
					if e = send(wirev2.Control, []byte(fmt.Sprintf(`{"schema":1,"type":"%s","request_id":%d,"input_seq":%d,"binding":"%x","queued_items":%d,"reason":""}`, kind, q.ID, q.Seq, scope.Binding, items))); e != nil {
						return e
					}
				}
			}
			total += uint64(len(m.Data))
			if e = send(wirev2.Control, []byte(fmt.Sprintf(`{"schema":1,"type":"input_credit","binding":"%x","through_input_seq":%d,"released_bytes":%d}`, scope.Binding, q.Seq, total))); e != nil {
				return e
			}
		} else if q.Type == "checkpoint" {
			seq++
			if mutated {
				epoch++
				mutated = false
			}
			if e = send(wirev2.Control, []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint_result","request_id":%d,"view_epoch":%d,"seq":%d,"binding":"%x"}`, q.ID, epoch, seq, scope.Binding))); e != nil {
				return e
			}
			frame := strings.Replace(string(uiV2FeatureScreen(scope, seq, features)), `"view_epoch":1`, fmt.Sprintf(`"view_epoch":%d`, epoch), 1)
			frame = strings.Replace(frame, `"scroll_offset":0`, fmt.Sprintf(`"scroll_offset":%d`, scrollOffset), 1)
			if !inCopy {
				frame = strings.Replace(frame, `"copy_mode":true`, `"copy_mode":false`, 1)
			}
			if e = send(wirev2.View, []byte(frame)); e != nil {
				return e
			}
		} else if q.Type == "ping" {
			if e = send(wirev2.Control, []byte(fmt.Sprintf(`{"schema":1,"type":"pong","request_id":%d,"binding":"%x","nonce":%d}`, q.ID, scope.Binding, q.Nonce))); e != nil {
				return e
			}
		} else if q.Type == "event_subscribe" {
			if s.subscribeStarted != nil {
				select {
				case s.subscribeStarted <- struct{}{}:
				default:
				}
			}
			if s.subscribeGate != nil {
				<-s.subscribeGate
			}
			if e = send(wirev2.Control, []byte(fmt.Sprintf(`{"schema":1,"type":"event_subscription","request_id":%d,"binding":"%x","enabled":%t}`, q.ID, scope.Binding, s.clipboard || s.subscribeOnly || s.yank))); e != nil {
				return e
			}
			s.mu.Lock()
			s.receipts = append(s.receipts, "subscribed")
			s.mu.Unlock()
			if s.clipboard {
				payload := []byte(fmt.Sprintf(`{"schema":1,"type":"clipboard","binding":"%x","backend_epoch":"%x","pane_epoch":"%x","event_id":7,"delivery_seq":1,"source":"program_osc52","audience":"pane_subscribers","request_id":0,"selector":"c","text_b64":"%s"}`, scope.Binding, scope.BackendEpoch, scope.PaneEpoch, base64.StdEncoding.EncodeToString([]byte("public reliable 中文"))))
				for n := 0; n < 2; n++ {
					if e = send(wirev2.Event, payload); e != nil {
						return e
					}
				}
			}
		} else if q.Type == "event_received" || q.Type == "event_consumed" {
			if q.Delivery != 1 {
				return errors.New("fixture event receipt order")
			}
			s.mu.Lock()
			s.receipts = append(s.receipts, q.Type)
			s.mu.Unlock()
		} else if q.Type != "view_ack" {
			return fmt.Errorf("unexpected fixture control")
		}
	}
}
func (s *uiV2Service) OpenTerminal(ctx context.Context, target session.Session, w, h int) (terminal.Connection, error) {
	s.mu.Lock()
	s.next++
	scope := wirev2.ViewScope{Binding: [16]byte{s.next}, BackendEpoch: [16]byte{2}, PaneEpoch: [16]byte{3}, Session: "owned"}
	s.mu.Unlock()
	conn, peer := net.Pipe()
	features := wirev2.BaseFeatures | wirev2.InputReceipt
	if s.mouse {
		features |= wirev2.ProgramMouse
	}
	if s.copy {
		features |= wirev2.CopyState | wirev2.CopyInteraction
	}
	if s.wheel {
		features |= wirev2.CopyState | wirev2.ProgramMouse | wirev2.Wheel
	}
	if s.copyPointer {
		features |= wirev2.CopyState | wirev2.CopyInteraction | wirev2.CopyPointer
	}
	done := make(chan error, 1)
	go func() { done <- s.serve(peer, scope, features, string(target.RunID)) }()
	open := terminal.OpenPSMuxV2Input
	cols := 1
	if s.initialText != "" {
		cols = len(s.initialText)
	}
	if s.mouse {
		open = terminal.OpenPSMuxV2Mouse
		cols = 4
	}
	if s.copy {
		open = terminal.OpenPSMuxV2CopyInteraction
	}
	if s.copyPointer {
		open, cols = terminal.OpenPSMuxV2CopyPointer, 4
	}
	if s.wheel {
		open = terminal.OpenPSMuxV2Wheel
		cols = 4
	}
	core, first, e := open(ctx, conn, terminal.PSMuxOptions{Key: "synthetic", Session: "owned", Pane: 0, Width: cols, Height: 1}, features)
	if e != nil {
		conn.Close()
		return nil, e
	}
	s.mu.Lock()
	s.budgets[target.RunID] = first.ProjectionBudget()
	if s.peers != nil {
		s.peers[target.RunID] = peer
	}
	s.mu.Unlock()
	c, e := terminal.NewPSMuxV2Connection(core, first, string(target.ID), string(target.RunID))
	s.t.Cleanup(func() {
		if c != nil {
			c.Close()
		}
		core.Close()
		select {
		case e := <-done:
			if e != nil && !errors.Is(e, io.EOF) && !errors.Is(e, io.ErrUnexpectedEOF) && !errors.Is(e, io.ErrClosedPipe) && !errors.Is(e, net.ErrClosed) {
				s.t.Error("synthetic peer failed", e)
			}
		case <-time.After(time.Second):
			s.t.Error("owned synthetic peer did not exit")
		}
	})
	return c, e
}
func TestWorkspaceV2ConnectionUsesActualWireAndRevokesDeletedRun(t *testing.T) {
	service := &uiV2Service{workspaceFixture: &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}, t: t, budgets: make(map[string]*wirev2.ViewBudget)}
	h := newWorkspaceHarness(t, service)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	old := h.m.workspace.conn
	h.send(tea.PasteMsg{Content: "public\r\n"})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	if h.m.workspace.err != nil || h.m.workspace.conn == nil {
		t.Fatal("wire input did not complete on a live view", h.m.workspace.err)
	}
	service.mu.Lock()
	seen := append([]uiV2Input(nil), service.seen...)
	budget := service.budgets["first-run"]
	service.mu.Unlock()
	if len(seen) != 1 || seen[0] != (uiV2Input{"first-run", "paste", "public\r\n"}) {
		t.Fatal("UI paste did not traverse original wire exactly once", seen)
	}
	h.m.forgetDeletedSessions([]string{"first"})
	if old.SendText(context.Background(), "old input") == nil {
		t.Fatal("deleted Run retained an input path")
	}
	h.run(h.m.activateWorkspaceNow(0))
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	h.send(tea.PasteMsg{Content: "second"})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	if h.m.workspace.err != nil || h.m.workspace.conn == nil {
		t.Fatal("wire input did not complete on a live view", h.m.workspace.err)
	}
	service.mu.Lock()
	seen = append([]uiV2Input(nil), service.seen...)
	service.mu.Unlock()
	if len(seen) != 2 || seen[1] != (uiV2Input{"second-run", "paste", "second"}) {
		t.Fatal("remaining Run or single-delivery contract lost", seen)
	}
	h.until(func() bool { return budget.Used() == 0 })
}

func TestWorkspaceProgramMouseUsesActualV2WireInOriginalRun(t *testing.T) {
	service := &uiV2Service{mouse: true, workspaceFixture: &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}, t: t, budgets: make(map[string]*wirev2.ViewBudget)}
	h := newWorkspaceHarness(t, service)
	h.until(func() bool {
		return h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.screen.WantsMouse
	})
	g := h.m.workspaceGeometry()
	h.send(tea.MouseClickMsg{X: g.x + 1, Y: g.y, Button: tea.MouseLeft})
	h.send(tea.MouseMotionMsg{X: g.x + 2, Y: g.y, Button: tea.MouseLeft})
	h.send(tea.MouseReleaseMsg{X: g.x + 3, Y: g.y, Button: tea.MouseLeft})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	if h.m.workspace.err != nil {
		t.Fatal(h.m.workspace.err)
	}
	service.mu.Lock()
	seen := append([]uiV2Input(nil), service.seen...)
	service.mu.Unlock()
	wants := []uiV2Input{{"first-run", "mouse", "press"}, {"first-run", "mouse", "drag"}, {"first-run", "mouse", "release"}}
	if len(seen) != len(wants) {
		t.Fatal("wrong real wire mouse count", seen)
	}
	for i := range wants {
		if seen[i] != wants[i] {
			t.Fatal("mouse sequence or Run changed", seen)
		}
	}
}

type unavailableV2Mouse struct {
	terminal.Connection
	called bool
}

func (c *unavailableV2Mouse) ProgramMouseAvailable() bool { return false }
func (c *unavailableV2Mouse) Mouse(context.Context, string, string, uint8, int, int) error {
	c.called = true
	return nil
}
func TestWorkspaceDoesNotClaimMouseCapabilityFromInterfaceAlone(t *testing.T) {
	h, _ := newProgramMouseHarness(t)
	c := &unavailableV2Mouse{Connection: h.m.workspace.conn}
	h.m.workspace.conn = c
	g := h.m.workspaceGeometry()
	cmd, handled := h.m.startProgramPointer(tea.MouseClickMsg{X: g.x + 1, Y: g.y, Button: tea.MouseLeft})
	if handled || cmd != nil || h.m.workspace.programPointer != nil || c.called {
		t.Fatal("unselected v2 capability consumed a program gesture")
	}
}
