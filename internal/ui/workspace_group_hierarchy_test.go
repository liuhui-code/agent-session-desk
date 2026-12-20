package ui

import (
	"context"
	"strings"
	"testing"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func TestWorkspaceGroupTitleClearlyPrecedesItsSessions(t *testing.T) {
	for _, theme := range []string{"dark", "light"} {
		t.Run(theme, func(t *testing.T) {
			m := NewWithOptions(context.Background(), &workspaceFixture{}, Options{Theme: theme})
			t.Cleanup(m.Close)
			m.colorProfile = colorprofile.TrueColor
			m.restyleUI()
			m.sidebarMode, m.sidebarDensity, m.cursor = "grouped", "compact", 0
			m.workspace.focused = true
			m.groups = []session.Group{
				{ID: session.DefaultGroupID, Name: "My Sessions"},
				{ID: "project", Name: "Project", ParentID: session.DefaultGroupID},
			}
			m.sessions = []session.Session{
				{ID: "first", RunID: "one", Title: "First run", Command: "powershell", TerminalState: session.TerminalAvailable},
				{ID: "second", RunID: "two", GroupID: "project", Title: "Second run", TerminalState: session.TerminalAvailable},
			}
			column := func(row, label string) int {
				t.Helper()
				plain := ansi.Strip(row)
				index := strings.Index(plain, label)
				if index < 0 {
					t.Fatalf("missing %q in %q", label, plain)
				}
				return ansi.StringWidth(plain[:index])
			}
			for _, width := range []int{28, 45} {
				lines := strings.Split(m.renderWorkspaceSidebar(width, 20), "\n")
				positions := m.sidebarNavigationWindow(width, 20).rows
				rootY, firstY, projectY, secondY := positions[0].top, positions[1].top, positions[2].top, positions[3].top
				root := column(strings.ToUpper(ansi.Strip(lines[rootY])), "WORKSPACE")
				first := column(lines[firstY], "First run")
				project := column(lines[projectY], "Project")
				second := column(lines[secondY], "Second run")
				if first-root != 3 || second-project != 3 {
					t.Errorf("%d columns: parent and child columns %d/%d and %d/%d, want a three-cell difference", width, root, first, project, second)
				}
				if !strings.Contains(ansi.Strip(lines[rootY]), "WORKSPACE") ||
					testForegroundAt(lines[rootY], root) == testForegroundAt(lines[firstY], first) {
					t.Errorf("%d columns: default group lacks a distinct uppercase heading", width)
				}
				if column(lines[firstY+1], "PowerShell") != first {
					t.Error("session name and program metadata are misaligned")
				}
			}
			m.sidebarMode = "flat"
			line := strings.Split(m.renderWorkspaceSidebar(28, 20), "\n")[0]
			if column(line, "First run") != 2 {
				t.Fatal("flat navigation acquired grouped indentation")
			}
		})
	}
}

func TestNarrowGroupedSessionSavesRoomForNameAndAttention(t *testing.T) {
	m := New(context.Background(), &workspaceFixture{})
	t.Cleanup(m.Close)
	m.sessions = []session.Session{
		{ID: "first", RunID: "one", Title: "中文长会话", TerminalState: session.TerminalAvailable},
	}
	m.attention.items = []session.AttentionItem{
		{AttentionEvent: session.AttentionEvent{Kind: "question", State: "pending"}, Source: m.sessions[0]},
	}
	for _, tc := range []struct {
		width  int
		suffix string
	}{{6, "!"}, {10, " WAIT"}, {18, " WAIT"}} {
		line := ansi.Strip(m.workspaceSidebarCard(0, tc.width, 1, session.MaxGroupDepth)[0])
		if ansi.StringWidth(line) != tc.width || !strings.Contains(line, "中") || !strings.HasSuffix(strings.TrimSpace(line), tc.suffix) {
			t.Errorf("%d columns: deep indent hid the name or attention: %q", tc.width, line)
		}
	}
}

func TestNarrowGroupedSessionKeepsItsNameBesideTerminalState(t *testing.T) {
	m := New(context.Background(), &workspaceFixture{})
	t.Cleanup(m.Close)
	m.sessions = []session.Session{{ID: "first", RunID: "one", Title: "中文长会话"}}
	for _, tc := range []struct {
		state session.TerminalState
		label string
	}{{session.TerminalUnknown, "Unknown"}, {session.TerminalExited, "Exited"}} {
		m.sessions[0].TerminalState = tc.state
		for _, width := range []int{16, 18, 22} {
			line := ansi.Strip(m.workspaceSidebarCard(0, width, 1, session.MaxGroupDepth)[0])
			if ansi.StringWidth(line) != width || !strings.Contains(line, "中") || !strings.HasSuffix(strings.TrimSpace(line), tc.label) {
				t.Errorf("%d columns: deep indent hid the name or terminal state: %q", width, line)
			}
		}
	}
}
