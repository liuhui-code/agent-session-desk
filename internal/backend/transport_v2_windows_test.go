//go:build windows

package backend

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

// Isolated acceptance profile through ordinary OpenTerminal. Production
// promotion and Windows Terminal/IME/desktop acceptance remain separate.
func TestWindowsTransportV2CandidateOrdinaryShellIdleAndOriginalRun(t *testing.T) {
	if os.Getenv("ASD_V2_WINDOWS_CANDIDATE") != "1" {
		t.Skip("explicit isolated v2 Windows candidate required")
	}
	if !selectedV2Transport {
		t.Fatal("ordinary v2 acceptance profile required; compile with transportv2runtime")
	}
	if len(os.Getenv("ASD_PSMUX_TEST_SHA256")) != 64 {
		t.Fatal("exact candidate SHA256 required")
	}
	duration, e := time.ParseDuration(os.Getenv("ASD_V2_WINDOWS_IDLE"))
	if e != nil || duration < time.Second || duration > 8*time.Hour {
		t.Fatal("explicit idle duration 1s..8h required")
	}
	shell := os.Getenv("ASD_SHELL_TEST_BINARY")
	if !filepath.IsAbs(shell) {
		t.Fatal("absolute isolated PowerShell executable required")
	}
	h := newNativeHarness(t)
	ctx, cancel := context.WithTimeout(context.Background(), duration+2*time.Minute)
	defer cancel()
	h.ctx = ctx
	profile := filepath.Join(h.dir, "owned-profile")
	if e = os.MkdirAll(profile, 0700); e != nil {
		t.Fatal(e)
	}
	s := h.start(session.Launch{Name: "Owned v2 idle shell", Executable: shell, Args: []string{"-NoLogo", "-NoProfile"}, Dir: h.dir, Env: []string{"USERPROFILE=" + profile, "HOME=" + profile, "APPDATA=" + profile, "LOCALAPPDATA=" + profile}})
	dial, options, e := h.b.terminalEndpoint(ctx, s, 191, 69)
	if e != nil {
		t.Fatal(e)
	}
	offer, e := terminal.ProbePSMuxTransport(ctx, dial, options)
	if e != nil || offer.Protocol != terminal.PSMuxV2 || offer.Features != wirev2.Features(16383) {
		t.Fatal("complete fixed transport candidate capabilities required", offer, e)
	}
	t.Logf("fixed offered_features=%d pinned_bundle=%t", offer.Features, h.b.bundle != "")
	live, e := h.b.OpenTerminal(ctx, s, 191, 69)
	if e != nil {
		t.Fatal(e)
	}
	defer live.Close()
	target := terminal.ViewTarget{SessionID: string(s.ID), RunID: string(s.RunID), Generation: 1}
	authority, ok := live.(terminal.ViewTargetConnection)
	if !ok {
		t.Fatal("missing view authority")
	}
	if e = authority.BindViewTarget(target); e != nil {
		t.Fatal(e)
	}
	first, e := live.Next(ctx)
	if e != nil {
		t.Fatal(e)
	}
	originalFrame, ok := first.FrameIdentity()
	if !ok {
		t.Fatal("missing wire identity")
	}
	if e = authority.ApplyViewTarget(first, target); e != nil {
		t.Fatal(e)
	}
	first.Release()
	readCtx, stopRead := context.WithCancel(ctx)
	defer stopRead()
	var frames atomic.Uint64
	reader := make(chan error, 1)
	go func() {
		for {
			screen, err := live.Next(readCtx)
			if err != nil {
				reader <- err
				return
			}
			frame, valid := screen.FrameIdentity()
			if !valid || frame.Binding != originalFrame.Binding {
				screen.Release()
				reader <- fmt.Errorf("binding changed")
				return
			}
			err = authority.ApplyViewTarget(screen, target)
			screen.Release()
			if err != nil {
				reader <- err
				return
			}
			frames.Add(1)
		}
	}()
	command := func(value string) {
		t.Helper()
		if e = live.SendText(ctx, value); e != nil {
			t.Fatal(e)
		}
		if e = live.SendKey(ctx, "Enter"); e != nil {
			t.Fatal(e)
		}
	}
	command(`$global:ASD_OWNED_PID=$PID; [string]$PID | Set-Content -Encoding ascii -LiteralPath 'owned-before.txt'`)
	before := filepath.Join(h.dir, "owned-before.txt")
	waitNative(t, ctx, "owned shell PID", func(context.Context) error { _, err := os.Stat(before); return err })
	pid, e := os.ReadFile(before)
	if e != nil || len(pid) > 128 {
		t.Fatal("invalid owned PID receipt")
	}
	timer := time.NewTimer(duration)
	defer timer.Stop()
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	idle := true
	for idle {
		select {
		case err := <-reader:
			t.Fatal("idle connection failed", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-tick.C:
			t.Logf("ordinary shell idle progress frames=%d binding_unchanged=true", frames.Load())
		case <-timer.C:
			idle = false
		}
	}
	command(`if ($PID -ne $global:ASD_OWNED_PID) { throw 'owned shell changed' }; [string]$PID | Set-Content -Encoding ascii -LiteralPath 'owned-after.txt'`)
	assertNativeShellFile(t, h, "owned-after.txt", strings.TrimSpace(string(pid)))
	rows, e := h.fresh().List(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = findNativeSession(rows, s); e != nil {
		t.Fatal("original Session/Run disappeared", e)
	}
	if e = live.Resize(ctx, 120, 32); e != nil {
		t.Fatal(e)
	}
	command(`'resized' | Set-Content -Encoding ascii -LiteralPath 'owned-resized.txt'`)
	assertNativeShellFile(t, h, "owned-resized.txt", "resized")
	stopRead()
	live.Close()
	select {
	case <-reader:
	case <-time.After(5 * time.Second):
		t.Fatal("candidate reader not retired")
	}
	t.Logf("native candidate idle=%s frames=%d original_shell_PID_and_Session_Run_preserved=true desktop=false", duration, frames.Load())
}
