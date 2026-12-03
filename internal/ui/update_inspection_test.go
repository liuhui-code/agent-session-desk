package ui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"errors"
	"github.com/charmbracelet/x/ansi"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/release"
	"github.com/liuhui-code/agent-session-desk/internal/updater"
)

func TestUpdateSlowTimeoutAndHealthyRecheckAreSeparateResults(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := &Model{ctx: context.Background()}
		calls := 0
		m.releaseUI = releaseState{open: true, actions: UpdateActions{
			Download: func(ctx context.Context, _ string) error { <-ctx.Done(); return ctx.Err() },
			Inspect: func(ctx context.Context) (updater.Review, error) {
				calls++
				if ctx.Err() != nil {
					t.Fatal("expired download context reached recheck")
				}
				deadline, ok := ctx.Deadline()
				if !ok || time.Until(deadline) > 5*time.Second {
					t.Fatal("unbounded inspection")
				}
				return updater.Review{}, nil
			},
		}}
		r := m.updateOperation("download")().(releaseResult)
		if !errors.Is(r.err, context.DeadlineExceeded) || r.inspectErr != nil || calls != 1 {
			t.Fatal(r.err, r.inspectErr, calls)
		}
		m.releaseEvent(r)
		if !strings.Contains(m.releaseUI.message, "Download failed:") || !strings.Contains(m.releaseUI.message, "Installation recheck: available") {
			t.Fatal("two outcomes not explicit", m.releaseUI.message)
		}
		if !m.releaseUI.ready || m.closed || m.UpdateRequest().PlanID != "" {
			t.Fatal("recheck changed or restarted installation")
		}
	})
}
func TestUpdateCheckTimeoutIsUnknownInsteadOfBrokenInstallation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := &Model{ctx: context.Background()}
		m.releaseUI = releaseState{open: true, actions: UpdateActions{
			Check:   func(context.Context) (release.Info, error) { return release.Info{Tag: "v0.1.0-alpha.6"}, nil },
			Inspect: func(ctx context.Context) (updater.Review, error) { <-ctx.Done(); return updater.Review{}, ctx.Err() },
		}}
		r := m.updateOperation("check")().(releaseResult)
		m.releaseEvent(r)
		text := m.releaseUI.message
		if !strings.Contains(text, "Release query completed") || !strings.Contains(text, "Installation check: timed out; state unknown") || strings.Contains(text, "repair") {
			t.Fatal("timeout claimed damaged installation", text)
		}
		if m.releaseUI.ready || m.releaseUI.review.PlanID != "" || m.closed {
			t.Fatal("unknown state granted update authority")
		}
	})
}

func TestUpdateBusyPreflightAndRecheckDoNotClaimDeadlineOrRepair(t *testing.T) {
	m := &Model{ctx: context.Background()}
	m.releaseUI = releaseState{open: true, actions: UpdateActions{
		Download: func(context.Context, string) error { return &updater.PreDownloadInspectionError{Err: updater.ErrBusy} },
		Inspect:  func(context.Context) (updater.Review, error) { return updater.Review{}, updater.ErrBusy },
	}}
	r := m.updateOperation("download")().(releaseResult)
	m.releaseEvent(r)
	text := m.releaseUI.message
	if !strings.Contains(text, "Pre-download installation check: busy") || !strings.Contains(text, "download not started") || !strings.Contains(text, "Installation recheck: busy") || strings.Contains(text, "deadline") || strings.Contains(text, "repair") {
		t.Fatal(text)
	}
	if m.releaseUI.ready || m.closed {
		t.Fatal("busy review granted update authority")
	}
}
func TestUpdatesURDKeepQueryDownloadAndInspectionOutcomesVisible(t *testing.T) {
	var events []string
	staged := false
	h := newWorkspaceHarness(t, newStopFixture(), Options{Updates: UpdateActions{
		Check: func(context.Context) (release.Info, error) {
			events = append(events, "query")
			return release.Info{Tag: "v0.1.0-alpha.6"}, nil
		},
		Inspect: func(context.Context) (updater.Review, error) {
			events = append(events, "inspect")
			if staged {
				return updater.Review{Tag: "v0.1.0-alpha.6", PlanID: "verified"}, nil
			}
			return updater.Review{}, nil
		},
		Download: func(context.Context, string) error { events = append(events, "download"); staged = true; return nil },
	}})
	h.until(func() bool { return h.m.workspace.conn != nil })
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.send(tea.KeyPressMsg{Code: 'U', Text: "U"})
	h.until(func() bool { return h.m.releaseUI.open && !h.m.releaseUI.busy })
	h.send(tea.KeyPressMsg{Code: 'R', Text: "R"})
	h.until(func() bool { return !h.m.releaseUI.busy })
	h.send(tea.KeyPressMsg{Code: 'D', Text: "D"})
	h.until(func() bool { return !h.m.releaseUI.busy })
	if !reflect.DeepEqual(events, []string{"query", "inspect", "query", "inspect", "download", "inspect"}) {
		t.Fatal("wrong U/R/D action boundary", events)
	}
	if !strings.Contains(h.m.releaseUI.message, "Download completed\nInstallation recheck: verified staged candidate") || h.m.closed || h.m.UpdateRequest().PlanID != "" {
		t.Fatal("two successful outcomes not visible or auto-applied", h.m.releaseUI.message)
	}
	h.send(tea.WindowSizeMsg{Width: 120, Height: 32})
	text := ansi.Strip(h.m.View().Content)
	if !strings.Contains(text, "Download completed") || !strings.Contains(text, "Installation recheck:") {
		t.Fatal("outcomes missing from rendered update view", text)
	}
}
