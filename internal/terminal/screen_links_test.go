package terminal_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func markdownScreen(t *testing.T, runs []terminal.Run) terminal.Screen {
	t.Helper()
	data, err := json.Marshal(map[string]any{"session_name": "asd_test", "layout": map[string]any{
		"type": "leaf", "id": 7, "active": true, "cols": 100, "rows": 3,
		"rows_v2": []terminal.Row{{Runs: runs}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	client, server := net.Pipe()
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	go func() {
		r := bufio.NewReader(server)
		_, _ = r.ReadString('\n')
		_, _ = fmt.Fprintln(server, "OK")
		for range 4 {
			_, _ = r.ReadString('\n')
		}
		_, _ = fmt.Fprintln(server, string(data))
		<-ctx.Done()
	}()
	c, err := terminal.OpenPSMux(ctx, client, terminal.PSMuxOptions{Key: "fixture", Session: "asd_test", Pane: 7, Width: 100, Height: 3})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	s, err := c.Next(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestPSMuxBoundsExplicitTargetsWithoutReinterpretingLabels(t *testing.T) {
	for _, tc := range []struct {
		name, link string
		valid      bool
	}{
		{"file", "file:///C:/synthetic/plan.md", true},
		{"at-limit", strings.Repeat("a", terminal.MaxLinkBytes), true},
		{"too-long", strings.Repeat("a", terminal.MaxLinkBytes+1), false},
		{"control", "file:///C:/plan.md\x1b]8;;evil", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := markdownScreen(t, []terminal.Run{{Text: "visible.md", Width: 10, Link: &tc.link}})
			link := s.Rows[0].Runs[0].Link
			if link == nil || (tc.valid && *link != tc.link) || (!tc.valid && *link != "") {
				t.Fatal("explicit identity/limit lost", link)
			}
			if strings.Contains(s.Render(100, 3), "\x1b]8;") {
				t.Fatal("link escaped into host output")
			}
		})
	}
	link := strings.Repeat("x", terminal.MaxLinkBytes)
	var runs []terminal.Run
	for range terminal.MaxLinksBytes/terminal.MaxLinkBytes + 1 {
		runs = append(runs, terminal.Run{Text: "x", Width: 1, Link: &link})
	}
	s := markdownScreen(t, runs)
	retained := 0
	for _, r := range s.Rows[0].Runs {
		if r.Link == nil {
			t.Fatal("budget rejection lost explicit identity")
		}
		retained += len(*r.Link)
	}
	if retained != terminal.MaxLinksBytes || *s.Rows[0].Runs[len(runs)-1].Link != "" {
		t.Fatal("retained frame link budget", retained)
	}
}
