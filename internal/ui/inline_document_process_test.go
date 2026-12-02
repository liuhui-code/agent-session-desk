package ui

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/document"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// A public controlled CLI writes real stdout; it is not a brand Agent and the
// frame peer below is synthetic, not an actual Windows terminal emulator.
func TestAgentInlineOutputHelper(t *testing.T) {
	switch os.Getenv("ASD_SYNTHETIC_INLINE_OUTPUT") {
	case "alone":
		fmt.Println("docs/plan.md")
	case "prose":
		fmt.Println("已完成实现/测试；文档：docs/plan.md，请查看。")
	case "markdown":
		fmt.Println("请阅读[计划](docs/plan.md)，再继续。")
	case "quoted":
		fmt.Println("请阅读 `docs/with space.md`，再继续。")
	default:
		return
	}
	os.Exit(0)
}

type inlineOutputService struct {
	fakeService
	text, base string
	source     session.Session
	inputs     atomic.Int32
}

func (s *inlineOutputService) ResolveMarkdown(ctx context.Context, target session.Session, ref string) (string, error) {
	if target.ID != s.source.ID || target.RunID != s.source.RunID || target.BackendID != s.source.BackendID {
		return "", fmt.Errorf("wrong original target")
	}
	return document.Resolve(ref, s.base)
}
func (s *inlineOutputService) OpenTerminal(ctx context.Context, target session.Session, w, h int) (terminal.Connection, error) {
	client, server := net.Pipe()
	go func() {
		defer server.Close()
		r := bufio.NewReader(server)
		_, _ = r.ReadString('\n')
		_, _ = fmt.Fprintln(server, "OK")
		for range 4 {
			_, _ = r.ReadString('\n')
		}
		layout := map[string]any{"type": "leaf", "id": 7, "rows": h, "cols": w, "active": true, "wants_mouse": true, "cursor_row": 0, "cursor_col": 0, "rows_v2": []terminal.Row{{Runs: []terminal.Run{{Text: s.text, Width: ansi.StringWidth(s.text)}}}}}
		frame, _ := json.Marshal(map[string]any{"session_name": target.BackendID, "layout": layout})
		if _, err := fmt.Fprintln(server, string(frame)); err != nil {
			return
		}
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			if strings.HasPrefix(line, "send-keys ") || strings.HasPrefix(line, "send-paste ") {
				s.inputs.Add(1)
			}
		}
	}()
	return terminal.OpenPSMux(ctx, client, terminal.PSMuxOptions{Key: "synthetic", Session: target.BackendID, Pane: 7, Width: w, Height: h})
}

func TestRealCLIOutputInlineAndStandaloneResolveAndOpenOnce(t *testing.T) {
	for _, style := range []string{"alone", "prose", "markdown", "quoted"} {
		t.Run(style, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestAgentInlineOutputHelper$")
			cmd.Env = append(os.Environ(), "ASD_SYNTHETIC_INLINE_OUTPUT="+style)
			data, err := cmd.Output()
			if err != nil {
				t.Fatal(err)
			}
			text := strings.TrimSuffix(string(data), "\n")
			dir := t.TempDir()
			if err := os.Mkdir(filepath.Join(dir, "docs"), 0700); err != nil {
				t.Fatal(err)
			}
			file := "plan.md"
			hit := "plan"
			if style == "markdown" {
				hit = "计划"
			}
			if style == "quoted" {
				file = "with space.md"
				hit = "with"
			}
			path := filepath.Join(dir, "docs", file)
			if err := os.WriteFile(path, []byte("# Synthetic document"), 0600); err != nil {
				t.Fatal(err)
			}
			canonical, err := filepath.EvalSymlinks(path)
			if err != nil {
				t.Fatal(err)
			}
			source := sampleSessions()[0]
			source.BackendID = "synthetic-docs"
			s := &inlineOutputService{text: text, base: dir, source: source}
			s.fakeService.list = func(context.Context) ([]session.Session, error) { return []session.Session{source}, nil }
			var opened atomic.Int32
			h := newWorkspaceHarness(t, s, Options{OpenDocument: func(ctx context.Context, got string) error {
				if got != canonical {
					return fmt.Errorf("wrong file")
				}
				opened.Add(1)
				return nil
			}})
			h.until(func() bool { return h.m.workspace.conn != nil && len(h.m.workspace.screen.Rows) > 0 })
			g := h.m.workspaceGeometry()
			offset := strings.Index(text, hit)
			col := ansi.StringWidth(text[:offset])
			h.send(tea.MouseClickMsg{X: g.x + col, Y: g.y, Button: tea.MouseLeft, Mod: tea.ModCtrl})
			h.until(func() bool { return opened.Load() == 1 && h.m.workspace.document == nil })
			h.send(tea.MouseReleaseMsg{X: g.x + col, Y: g.y, Button: tea.MouseLeft, Mod: tea.ModCtrl})
			if opened.Load() != 1 || s.inputs.Load() != 0 {
				t.Fatal("duplicate editor request or terminal input")
			}
		})
	}
}
