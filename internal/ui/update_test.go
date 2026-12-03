package ui

import (
	"charm.land/lipgloss/v2"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/release"
	"github.com/liuhui-code/agent-session-desk/internal/updater"
)

func TestManagementUpdateDownloadsOnceAndRequiresExplicitRestartConsent(t *testing.T) {
	downloads := 0
	staged := false
	h := newWorkspaceHarness(t, newStopFixture(), Options{Updates: UpdateActions{
		Check: func(context.Context) (release.Info, error) { return release.Info{Tag: "v0.1.0-alpha.5"}, nil },
		Inspect: func(context.Context) (updater.Review, error) {
			if staged {
				return updater.Review{Tag: "v0.1.0-alpha.5", Revision: strings.Repeat("a", 40), PlanID: strings.Repeat("b", 64)}, nil
			}
			return updater.Review{}, nil
		},
		Download: func(_ context.Context, tag string) error {
			if tag != "v0.1.0-alpha.5" {
				t.Error(tag)
			}
			downloads++
			staged = true
			return nil
		},
	}})
	h.until(func() bool { return h.m.workspace.conn != nil })
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.send(tea.KeyPressMsg{Code: 'U', Text: "U"})
	h.until(func() bool { return h.m.releaseUI.open && !h.m.releaseUI.busy })
	if !strings.Contains(h.m.View().Content, "Updates") {
		t.Fatal("no update panel")
	}
	h.send(tea.KeyPressMsg{Code: 'd', Text: "d"})
	h.send(tea.KeyPressMsg{Code: 'd', Text: "d", IsRepeat: true})
	h.until(func() bool { return !h.m.releaseUI.busy && h.m.releaseUI.review.PlanID != "" })
	if downloads != 1 {
		t.Fatal("duplicate download", downloads)
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	if h.m.closed || h.m.UpdateRequest().PlanID != "" {
		t.Fatal("default confirmation restarted")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter}) // Reopen after default Cancel.
	h.send(tea.KeyPressMsg{Code: tea.KeyTab})
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	if h.m.closed {
		t.Fatal("missing closed-workbenches declaration accepted")
	}
	h.send(tea.KeyPressMsg{Code: ' ', Text: " "})
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !h.m.closed || h.m.UpdateRequest().PlanID == "" {
		t.Fatal("confirmed restart not requested")
	}
}

func TestUpdatesWaitForAcceptedInputAndDoNotConsumeTerminalU(t *testing.T) {
	h := newWorkspaceHarness(t, newStopFixture(), Options{Updates: UpdateActions{Check: func(context.Context) (release.Info, error) { return release.Info{Tag: "test"}, nil }}})
	h.until(func() bool { return h.m.workspace.conn != nil })
	stream := h.m.workspace.conn.(*workspaceStream)
	h.send(tea.KeyPressMsg{Code: 'U', Text: "U"})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	if h.m.releaseUI.open {
		t.Fatal("terminal U opened application updates")
	}
	gate := make(chan struct{})
	stream.mu.Lock()
	stream.gate = gate
	stream.mu.Unlock()
	h.send(tea.KeyPressMsg{Code: 'x', Text: "accepted-input"})
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.send(tea.KeyPressMsg{Code: 'U', Text: "U"})
	if h.m.releaseUI.open {
		t.Fatal("update panel overtook input")
	}
	close(gate)
	h.until(func() bool { return h.m.releaseUI.open && !h.m.releaseUI.busy })
	stream.mu.Lock()
	defer stream.mu.Unlock()
	writes := strings.Join(stream.writes, ",")
	if strings.Count(writes, "text:U") != 1 || strings.Count(writes, "text:accepted-input") != 1 {
		t.Fatal(writes)
	}
}

func TestClosingUpdatePanelCancelsSingleWorkerAndIgnoresLateResult(t *testing.T) {
	started, exit := make(chan struct{}), make(chan struct{})
	h := newWorkspaceHarness(t, newStopFixture(), Options{Updates: UpdateActions{Check: func(ctx context.Context) (release.Info, error) {
		close(started)
		<-ctx.Done()
		<-exit
		return release.Info{Tag: "stale-tag"}, nil
	}}})
	h.until(func() bool { return h.m.workspace.conn != nil })
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.send(tea.KeyPressMsg{Code: 'U', Text: "U"})
	h.until(func() bool { return h.m.releaseUI.open }) // Pump the initial resize/input receipt.
	<-started
	h.send(tea.KeyPressMsg{Code: tea.KeyEscape})
	h.until(func() bool { return h.m.workspace.conn != nil })
	h.send(tea.KeyPressMsg{Code: 'U', Text: "U"})
	h.until(func() bool { return h.m.releaseUI.open })
	if !h.m.releaseUI.busy {
		t.Fatal("old worker was duplicated/replaced")
	}
	close(exit)
	h.until(func() bool { return !h.m.releaseUI.busy })
	if h.m.releaseUI.info.Tag != "" || h.m.UpdateRequest().PlanID != "" {
		t.Fatal("late result crossed view")
	}
	h.send(tea.PasteMsg{Content: "d\n\t "})
	if h.m.closed {
		t.Fatal("paste activated update")
	}
}

func TestUpdateConfirmationKeepsCandidateVisibleAndRefusesUnfinishedWrites(t *testing.T) {
	h := newWorkspaceHarness(t, newStopFixture())
	h.until(func() bool { return h.m.workspace.conn != nil })
	h.m.releaseUI = releaseState{open: true, confirm: true, selected: true, declared: true, review: updater.Review{Tag: "candidate", PlanID: "plan"}}
	h.m.preferences.busy = true
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	if h.m.closed {
		t.Fatal("quit lost pending preferences")
	}
	for _, size := range [][2]int{{120, 32}, {63, 18}, {30, 6}, {1, 1}} {
		h.send(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		v := h.m.View()
		if lipgloss.Width(v.Content) > size[0] || lipgloss.Height(v.Content) > size[1] {
			t.Fatal("update frame escaped bounds", size)
		}
	}
}

func TestUpdateCannotConfirmWhenImpactAndCandidateDoNotFit(t *testing.T) {
	h := newWorkspaceHarness(t, newStopFixture())
	h.until(func() bool { return h.m.workspace.conn != nil && h.m.workspace.pending == 0 })
	h.m.releaseUI = releaseState{open: true, confirm: true, selected: true, declared: true, review: updater.Review{Tag: "candidate", Revision: strings.Repeat("a", 40), PlanID: "plan"}}
	h.send(tea.WindowSizeMsg{Width: 30, Height: 6})
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	if h.m.closed {
		t.Fatal("hidden impact accepted update consent")
	}
}

func TestUpdateDoesNotDownloadWhenInstallationInspectionFails(t *testing.T) {
	h := newWorkspaceHarness(t, newStopFixture(), Options{Updates: UpdateActions{
		Check: func(context.Context) (release.Info, error) { return release.Info{Tag: "published"}, nil },
		Inspect: func(context.Context) (updater.Review, error) {
			return updater.Review{}, errors.New("incompatible installation")
		},
		Download: func(context.Context, string) error { t.Error("download after failed inspection"); return nil },
	}})
	h.until(func() bool { return h.m.workspace.conn != nil })
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.send(tea.KeyPressMsg{Code: 'U', Text: "U"})
	h.until(func() bool { return h.m.releaseUI.open && !h.m.releaseUI.busy })
	h.send(tea.KeyPressMsg{Code: 'd', Text: "d"})
	if h.m.releaseUI.busy {
		t.Fatal("failed installation accepted download")
	}
}

func TestDownloadCanContinueWhileUserReturnsToOriginalTerminal(t *testing.T) {
	finish := make(chan struct{})
	started := make(chan struct{})
	staged := false
	h := newWorkspaceHarness(t, newStopFixture(), Options{Updates: UpdateActions{
		Check: func(context.Context) (release.Info, error) { return release.Info{Tag: "release"}, nil },
		Inspect: func(context.Context) (updater.Review, error) {
			if staged {
				return updater.Review{Tag: "release", PlanID: "verified"}, nil
			}
			return updater.Review{}, nil
		},
		Download: func(ctx context.Context, _ string) error {
			close(started)
			select {
			case <-finish:
				staged = true
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	}})
	h.until(func() bool { return h.m.workspace.conn != nil })
	identity := h.m.workspace.tabs[0].session
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.send(tea.KeyPressMsg{Code: 'U', Text: "U"})
	h.until(func() bool { return h.m.releaseUI.open && !h.m.releaseUI.busy })
	h.send(tea.KeyPressMsg{Code: 'D', Text: "D"})
	<-started
	h.send(tea.KeyPressMsg{Code: tea.KeyEscape})
	h.until(func() bool { return h.m.workspace.conn != nil })
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.send(tea.KeyPressMsg{Code: 'x', Text: "draft-during-download"})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	close(finish)
	h.until(func() bool { return !h.m.releaseUI.busy })
	if !staged || h.m.releaseUI.open || h.m.closed || !sameRun(identity, h.m.workspace.tabs[0].session) {
		t.Fatal("download was cancelled or stole the original terminal")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.send(tea.KeyPressMsg{Code: 'U', Text: "U"})
	h.until(func() bool { return h.m.releaseUI.open && !h.m.releaseUI.busy })
	if h.m.releaseUI.review.PlanID == "" || h.m.UpdateRequest().PlanID != "" {
		t.Fatal("download did not remain staged for explicit review")
	}
}

func TestExplicitDownloadCancelDoesNotAdoptLateSuccessfulCandidate(t *testing.T) {
	finish, started := make(chan struct{}), make(chan struct{})
	staged := false
	h := newWorkspaceHarness(t, newStopFixture(), Options{Updates: UpdateActions{
		Check: func(context.Context) (release.Info, error) { return release.Info{Tag: "release"}, nil },
		Inspect: func(context.Context) (updater.Review, error) {
			if staged {
				return updater.Review{Tag: "late", PlanID: "late"}, nil
			}
			return updater.Review{}, nil
		},
		Download: func(ctx context.Context, _ string) error {
			close(started)
			<-ctx.Done()
			<-finish
			staged = true
			return nil
		},
	}})
	h.until(func() bool { return h.m.workspace.conn != nil })
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.send(tea.KeyPressMsg{Code: 'U', Text: "U"})
	h.until(func() bool { return h.m.releaseUI.open && !h.m.releaseUI.busy })
	h.send(tea.KeyPressMsg{Code: 'D', Text: "D"})
	<-started
	h.send(tea.KeyPressMsg{Code: 'C', Text: "C"})
	close(finish)
	h.until(func() bool { return !h.m.releaseUI.busy })
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	if h.m.releaseUI.review.PlanID != "" || h.m.releaseUI.confirm || h.m.UpdateRequest().PlanID != "" {
		t.Fatal("cancelled operation adopted a late candidate")
	}
}

func TestUpdateDownloadBudgetAllowsProgressBeyondTwoMinutes(t *testing.T) {
	m := &Model{ctx: context.Background()}
	m.releaseUI.actions = UpdateActions{Download: func(ctx context.Context, _ string) error {
		deadline, ok := ctx.Deadline()
		if !ok || time.Until(deadline) <= 2*time.Minute {
			t.Fatal("download UI still enforces the old two-minute limit")
		}
		return nil
	}}
	_ = m.updateOperation("download")()
}
func TestUpdateFailedDownloadInspectionDoesNotReuseCancelledContext(t *testing.T) {
	m := &Model{ctx: context.Background()}
	m.releaseUI.actions = UpdateActions{
		Download: func(ctx context.Context, _ string) error { m.releaseUI.cancel(); return ctx.Err() },
		Inspect:  func(ctx context.Context) (updater.Review, error) { return updater.Review{}, ctx.Err() },
	}
	r := m.updateOperation("download")().(releaseResult)
	if !errors.Is(r.err, context.Canceled) || r.inspectErr != nil {
		t.Fatal("post-download inspection masked the original failure", r.err, r.inspectErr)
	}
}

func TestUpdateInspectionFailureRetainsTransferDiagnosis(t *testing.T) {
	m := &Model{ctx: context.Background()}
	m.releaseUI = releaseState{open: true, busy: true, operation: "download", generation: 1, view: 1, actions: UpdateActions{Inspect: func(context.Context) (updater.Review, error) { return updater.Review{}, nil }}}
	_, handled := m.releaseEvent(releaseResult{generation: 1, view: 1, err: &updater.DownloadError{Stage: "program", Phase: "body", Host: "release-assets.githubusercontent.com", Kind: "no progress timeout", Attempt: 1, Status: 200}, inspectErr: errors.New("installation busy")})
	if !handled || m.releaseUI.ready || !strings.Contains(m.releaseUI.message, "program body") || !strings.Contains(m.releaseUI.message, "Installation recheck") {
		t.Fatal("original transfer diagnosis hidden", m.releaseUI.message)
	}
}
