//go:build !windows

package backend

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// Force only the psmux adapter choice in this owned Unix-PTY test. The actual
// binary, auth, metadata, capability, pane, writer and shell run normally.
// This is not Windows process/DLL/bundle or desktop evidence.
func TestPSMuxCandidateBackendOnOwnedUnixPTY(t *testing.T) {
	testPSMuxBackendOnOwnedUnixPTY(t, false)
}

func TestPSMuxOrdinaryOpenOnOwnedUnixPTY(t *testing.T) {
	if !selectedV2Transport {
		t.Skip("ordinary v2 promotion profile is not selected")
	}
	testPSMuxBackendOnOwnedUnixPTY(t, true)
}

func testPSMuxBackendOnOwnedUnixPTY(t *testing.T, ordinary bool) {
	t.Helper()
	binary := os.Getenv("ASD_V2_CANDIDATE_BACKEND")
	if binary == "" {
		t.Skip("set isolated test-capability psmux candidate")
	}
	root := t.TempDir()
	for key, value := range map[string]string{"HOME": root, "USERPROFILE": root, "XDG_CONFIG_HOME": filepath.Join(root, "config-home"), "XDG_STATE_HOME": filepath.Join(root, "state"), "ENV": "", "BASH_ENV": "", "SHELL": "/bin/sh"} {
		t.Setenv(key, value)
	}
	b, e := New(Options{Binary: binary, RuntimeDir: filepath.Join(root, "runtime"), Namespace: "asd-v2-owned"})
	if e != nil {
		t.Fatal(e)
	}
	b.kind = "psmux" // OS choice only; do not relabel this execution as Windows.
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	target, e := b.Start(ctx, session.Launch{Name: "owned", Executable: "/bin/sh", Args: []string{"-i"}, Dir: root})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		stop, done := context.WithTimeout(context.Background(), 5*time.Second)
		defer done()
		if e := b.Stop(stop, target); e != nil {
			t.Error("owned session cleanup", e)
		}
	})
	// The pinned Windows-oriented Rust source retains a literal backslash on
	// Unix. Mirror only this fixture's endpoint files to Go's native filepath
	// spelling; do not alter the product's Windows path or claim it was tested.
	for _, suffix := range []string{".key", ".port"} {
		data, e := os.ReadFile(b.dataDir + "\\" + b.namespace + "__" + target.BackendID + suffix)
		if e != nil {
			t.Fatal("owned endpoint fixture", e)
		}
		if e = os.WriteFile(filepath.Join(b.dataDir, b.namespace+"__"+target.BackendID+suffix), data, 0600); e != nil {
			t.Fatal(e)
		}
	}
	var conn terminal.Connection
	if ordinary {
		conn, e = b.OpenTerminal(ctx, target, 80, 20)
	} else {
		conn, e = b.OpenTerminalV2Candidate(ctx, target, 80, 20)
	}
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close()
	authority, ok := conn.(terminal.ViewTargetConnection)
	if !ok {
		t.Fatal("candidate has no local identity guard")
	}
	local := terminal.ViewTarget{SessionID: target.ID, RunID: target.RunID, Generation: 1}
	if e = authority.BindViewTarget(local); e != nil {
		t.Fatal(e)
	}
	screen, e := conn.Next(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer screen.Release()
	if e = authority.ApplyViewTarget(screen, local); e != nil {
		t.Fatal(e)
	}
	if e = conn.SendText(ctx, `ASD_V2_OWNED_PID=$$; ASD_V2_OWNED_COUNT=1; printf '\033[2J\033[HOWNED_CANDIDATE_ONCE_%s\n' "$ASD_V2_OWNED_COUNT"`+"\r"); e != nil {
		t.Fatal(e)
	}
	wait := func(marker string) {
		t.Helper()
		deadline := time.Now().Add(4 * time.Second)
		for {
			text, e := b.Preview(ctx, target, 20)
			if e != nil {
				t.Fatal(e)
			}
			if strings.Contains(text.Text, marker) {
				return
			}
			if time.Now().After(deadline) {
				t.Fatal("owned shell marker not observed")
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	wait("OWNED_CANDIDATE_ONCE_1")
	if e = conn.Refresh(ctx); e != nil {
		t.Fatal(e)
	}
	latest, e := conn.Next(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer latest.Release()
	if e = authority.ApplyViewTarget(latest, local); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(latest.Render(80, 20), "OWNED_CANDIDATE_ONCE_1") {
		t.Fatal("fresh typed Screen lost native shell output")
	}

	if os.Getenv("ASD_WHEEL_EXPECT") == "1" {
		for _, up := range []bool{true, false} {
			if e = conn.Scroll(ctx, 2, 1, up); e != nil {
				t.Fatal("candidate did not select semantic wheel", e)
			}
			next, e := conn.Next(ctx)
			if e != nil {
				t.Fatal(e)
			}
			if e = authority.ApplyViewTarget(next, local); e != nil {
				next.Release()
				t.Fatal(e)
			}
			latest.Release()
			latest = next
			if latest.CopyMode != up {
				t.Fatal("actual backend wheel state absent")
			}
		}
	}
	if os.Getenv("ASD_COPY_INTERACTION_EXPECT") == "1" {
		source := conn.(terminal.HostClipboardSource)
		read, stop := context.WithTimeout(ctx, 3*time.Second)
		intent, e := source.NextHostClipboard(read)
		stop()
		if intent != nil || !errors.Is(e, context.DeadlineExceeded) {
			t.Fatal("empty host subscription contract", e)
		}
		observe := func() {
			next, e := conn.Next(ctx)
			if e != nil {
				t.Fatal(e)
			}
			if e = authority.ApplyViewTarget(next, local); e != nil {
				next.Release()
				t.Fatal(e)
			}
			latest.Release()
			latest = next
		}
		if e = conn.(terminal.CopyModeConnection).EnterCopyMode(ctx); e != nil {
			t.Fatal(e)
		}
		observe()
		if !latest.CopyMode {
			t.Fatal("candidate copy mode absent")
		}
		if e = conn.SendText(ctx, "/"); e != nil {
			t.Fatal("candidate did not select scoped copy input", e)
		}
		observe()
		if latest.CopyPrompt == nil {
			t.Fatal("candidate native search prompt absent")
		}
		if e = conn.Paste(ctx, "OWNED_CANDIDATE"); e != nil {
			t.Fatal(e)
		}
		observe()
		if e = conn.SendKeyEvent(ctx, terminal.KeyEvent{Identity: terminal.IdentityEnter, Text: "\r"}); e != nil {
			t.Fatal(e)
		}
		observe()
		if latest.CopyPrompt != nil {
			t.Fatal("candidate search Enter did not close prompt")
		}
		if e = conn.SendText(ctx, "q"); e != nil {
			t.Fatal(e)
		}
		observe()
		if latest.CopyMode {
			t.Fatal("candidate copy exit absent")
		}
		t.Log("actual backend candidate selected scoped copy keyboard; search/paste/Enter/exit kept original target; no host effect")
		if os.Getenv("ASD_COPY_POINTER_EXPECT") == "1" {
			if !conn.(terminal.CopyPointerAvailability).CopyPointerAvailable() {
				t.Fatal("candidate omitted offered pointer capability")
			}
			if e = conn.(terminal.CopyModeConnection).EnterCopyMode(ctx); e != nil {
				t.Fatal(e)
			}
			observe()
			for _, action := range []string{"down", "up"} {
				if e = conn.(terminal.PointerConnection).Pointer(ctx, action, 1, 1); e != nil {
					t.Fatal("candidate click", action, e)
				}
				observe()
			}
			if !latest.CopyMode {
				t.Fatal("empty click synthesized yank or exit")
			}
			if e = conn.SendText(ctx, "q"); e != nil {
				t.Fatal(e)
			}
			observe()
			t.Log("actual Backend candidate selected prepaid copy pointer; empty click produced no host event; production selector remains legacy")
		}
	}
	authority.RevokeViewTarget()
	conn.Close()
	if conn.SendText(ctx, "must not send") == nil {
		t.Fatal("revoked view accepted input")
	}
	normal, e := b.OpenTerminal(ctx, target, 80, 20)
	if e != nil {
		t.Fatal(e)
	}
	defer normal.Close()
	if _, v2 := normal.(*terminal.PSMuxV2Connection); v2 != selectedV2Transport {
		t.Fatal("ordinary selector differs from the selected acceptance policy", v2)
	}
	if authority, ok := normal.(terminal.ViewTargetConnection); ok {
		if e = authority.BindViewTarget(local); e != nil {
			t.Fatal(e)
		}
		screen, e := normal.Next(ctx)
		if e != nil {
			t.Fatal(e)
		}
		e = authority.ApplyViewTarget(screen, local)
		screen.Release()
		if e != nil {
			t.Fatal(e)
		}
	}
	if e = normal.SendText(ctx, `test "$$" = "$ASD_V2_OWNED_PID" && ASD_V2_OWNED_COUNT=$((ASD_V2_OWNED_COUNT+1)); printf '\033[HOWNED_ORIGINAL_SHELL_%s\n' "$ASD_V2_OWNED_COUNT"`+"\r"); e != nil {
		t.Fatal(e)
	}
	wait("OWNED_ORIGINAL_SHELL_2")
}
