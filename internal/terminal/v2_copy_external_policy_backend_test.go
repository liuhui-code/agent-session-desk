//go:build !windows

package terminal_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestNativeExternalCopyCommandDoesNotDisableLocalNavigation(t *testing.T) {
	f, receipt := copySpyFixture(t, false, copyPolicyConfig(t, "set -g mode-keys vi\nbind-key -T copy-mode-vi x send-keys -X copy-selection-no-clear\n"))
	f.command("set-option", "-t", f.options.Session, "copy-command", "asd-public-external-copy")
	c, first := nativeCopyInteractions(t, f)
	v := copyCommandView(t, c, first.Header(), wirev2.CopyCommand{Action: wirev2.CopyEnter})
	defer func() { v.Release() }()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	r, err := c.CopyStateCommand(ctx, wirev2.CopyCommand{Action: wirev2.CopyKey, Text: "Down"})
	if err != nil || r.State != terminal.CommandApplied || !r.CreditReturned {
		t.Fatal("external copy hook disabled local navigation", r, err)
	}
	next, err := c.Checkpoint(ctx)
	if err != nil {
		t.Fatal(err)
	}
	v.Release()
	v = next
	ackInputClient(t, c, v)
	if !v.Header().CopyMode || spyCount(t, receipt) != 1 {
		t.Fatal("navigation yanked or left copy")
	}
	apply := func(command wirev2.CopyCommand) {
		next := copyCommandView(t, c, v.Header(), command)
		v.Release()
		v = next
	}
	apply(wirev2.CopyCommand{Action: wirev2.CopyText, Text: "/copy x y"})
	if !v.Header().HasPrompt {
		t.Fatal("external hook disabled literal search")
	}
	apply(wirev2.CopyCommand{Action: wirev2.CopyKey, Text: "Enter"})
	apply(wirev2.CopyCommand{Action: wirev2.CopyMove, DX: -500, DY: -200})
	apply(wirev2.CopyCommand{Action: wirev2.CopySelectLine})
	for _, command := range []wirev2.CopyCommand{
		{Action: wirev2.CopyText, Text: "jy"},
		{Action: wirev2.CopyKey, Text: "Enter"},
		{Action: wirev2.CopyText, Text: "D"},
		{Action: wirev2.CopyText, Text: "x"},
	} {
		before, buffer := v.Header(), string(f.command("show-buffer", "-t", f.options.Session))
		r, err := c.CopyStateCommand(ctx, command)
		if err != nil || r.State != terminal.CommandRejected || r.Reason != "mode-refused" || !r.CreditReturned {
			t.Fatal("unsupported external yank not refused", r, err)
		}
		next, err := c.Checkpoint(ctx)
		if err != nil {
			t.Fatal(err)
		}
		v.Release()
		v = next
		ackInputClient(t, c, v)
		if !v.Header().CopyMode || !v.Header().HasSelection || v.Header().CopyCursor != before.CopyCursor || string(f.command("show-buffer", "-t", f.options.Session)) != buffer || spyCount(t, receipt) != 1 {
			t.Fatal("refusal partially moved, yanked or changed buffer")
		}
	}
	quiet, stop := context.WithTimeout(ctx, 50*time.Millisecond)
	_, err = c.NextEvent(quiet)
	stop()
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("refusal created a host event", err)
	}
	apply(wirev2.CopyCommand{Action: wirev2.CopyExit})
	endpointShellMarker(t, f, `test "$$" = "$ASD_COPY_SCOPE_PID" && printf '\033[HEXTERNAL_POLICY_ORIGINAL\n'`, "EXTERNAL_POLICY_ORIGINAL")
}

func TestNativeShiftCopyKeyCannotFallThroughToLiteralYank(t *testing.T) {
	f, receipt := copySpyFixture(t, false)
	c, first := nativeCopyInteractions(t, f)
	v := copyCommandView(t, c, first.Header(), wirev2.CopyCommand{Action: wirev2.CopyEnter})
	defer func() { v.Release() }()
	next := copyCommandView(t, c, v.Header(), wirev2.CopyCommand{Action: wirev2.CopySelectLine})
	v.Release()
	v = next
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	r, err := c.CopyStateCommand(ctx, wirev2.CopyCommand{Action: wirev2.CopyKey, Text: "S-y"})
	if err != nil || r.State != terminal.CommandApplied || !r.CopyMode {
		t.Fatal("Shift token typed a literal y and yanked", r, err)
	}
	next, err = c.Checkpoint(ctx)
	if err != nil {
		t.Fatal(err)
	}
	v.Release()
	v = next
	ackInputClient(t, c, v)
	if !v.Header().HasSelection || spyCount(t, receipt) != 1 {
		t.Fatal("Shift token changed selection/host")
	}
	quiet, stop := context.WithTimeout(ctx, 50*time.Millisecond)
	defer stop()
	_, err = c.NextEvent(quiet)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("Shift token generated a yank event", err)
	}
}

func TestNativeShiftCopyBindingUsesItsActualModifiedKey(t *testing.T) {
	f, receipt := copySpyFixture(t, false, copyPolicyConfig(t, "set -g mode-keys vi\nbind-key -T copy-mode-vi S-Down send-keys -X cursor-left\n"))
	f.command("set-option", "-t", f.options.Session, "copy-command", "asd-public-external-copy")
	c, first := nativeCopyInteractions(t, f)
	v := copyCommandView(t, c, first.Header(), wirev2.CopyCommand{Action: wirev2.CopyEnter})
	defer func() { v.Release() }()
	next := copyCommandView(t, c, v.Header(), wirev2.CopyCommand{Action: wirev2.CopyMove, DX: 8, DY: -2})
	v.Release()
	v = next
	before := v.Header().CopyCursor
	next = copyCommandView(t, c, v.Header(), wirev2.CopyCommand{Action: wirev2.CopyKey, Text: "S-Down"})
	v.Release()
	v = next
	if !v.Header().CopyMode || !v.Header().HasCopyCursor || v.Header().CopyCursor.Row != before.Row || v.Header().CopyCursor.Col+1 != before.Col || spyCount(t, receipt) != 1 {
		t.Fatal("modified key binding did not move only left", before, v.Header().CopyCursor)
	}
}

func copyPolicyConfig(t *testing.T, text string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "copy-policy.conf")
	if err := os.WriteFile(p, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	return "PSMUX_CONFIG_FILE=" + p
}

func TestNativeCopyBindingCloneNeedsCapacityBeforeEffects(t *testing.T) {
	binary := os.Getenv("ASD_V2_COPY_BINDING_PRESSURE_BACKEND")
	if binary == "" {
		t.Skip("set isolated configured-binding quota fixture")
	}
	t.Setenv("ASD_V2_COPY_INTERACTION_BACKEND", binary)
	f, receipt := copySpyFixture(t, false, copyPolicyConfig(t, "set -g mode-keys vi\nbind-key -T copy-mode-vi x send-keys -X cursor-left\n"))
	c, first := nativeCopyInteractions(t, f)
	v := copyCommandView(t, c, first.Header(), wirev2.CopyCommand{Action: wirev2.CopyEnter})
	defer func() { v.Release() }()
	next := copyCommandView(t, c, v.Header(), wirev2.CopyCommand{Action: wirev2.CopyMove, DX: 8, DY: -2})
	v.Release()
	v = next
	before := v.Header().CopyCursor
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	r, err := c.CopyStateCommand(ctx, wirev2.CopyCommand{Action: wirev2.CopyText, Text: "x"})
	if err != nil || r.State != terminal.CommandRejected || r.Reason != "native-capacity" || !r.CreditReturned {
		t.Fatal("configured action cloned/executed without quota", r, err)
	}
	next, err = c.Checkpoint(ctx)
	if err != nil {
		t.Fatal(err)
	}
	v.Release()
	v = next
	ackInputClient(t, c, v)
	if !v.Header().CopyMode || v.Header().CopyCursor != before || spyCount(t, receipt) != 1 {
		t.Fatal("quota refusal changed selection or host")
	}
}

func TestNativeExternalCopyPolicyABARevokesOriginalGesture(t *testing.T) {
	for _, aba := range []bool{true, false} {
		name := "same-value"
		if aba {
			name = "changed-and-restored"
		}
		t.Run(name, func(t *testing.T) {
			f, receipt := copySpyFixture(t, false)
			copyHistory(t, f)
			f.command("set-option", "-t", f.options.Session, "set-clipboard", "off")
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			socket, err := f.dial(ctx)
			if err != nil {
				t.Fatal(err)
			}
			c, first, err := terminal.OpenPSMuxV2CopyPointer(ctx, socket, f.options, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.CopyState|wirev2.CopyInteraction|wirev2.CopyPointer)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			defer first.Release()
			ackInputClient(t, c, first)
			if enabled, err := c.SubscribeProgramClipboard(ctx); err != nil || enabled {
				t.Fatal("off subscription", err)
			}
			v := copyCommandView(t, c, first.Header(), wirev2.CopyCommand{Action: wirev2.CopyEnter})
			defer func() { v.Release() }()
			refresh := func() {
				next, err := c.Checkpoint(ctx)
				if err != nil {
					t.Fatal(err)
				}
				v.Release()
				v = next
				ackInputClient(t, c, v)
			}
			for _, command := range []wirev2.CopyCommand{{Action: wirev2.CopyPointerDown, X: 0, Y: 1}, {Action: wirev2.CopyPointerDrag, X: 7, Y: 1}} {
				r, err := c.CopyPointerCommand(ctx, command)
				if err != nil || r.State != terminal.CommandApplied {
					t.Fatal("original gesture", r, err)
				}
				refresh()
			}
			if aba {
				f.command("set-option", "-t", f.options.Session, "copy-command", "asd-public-external-copy")
			}
			f.command("set-option", "-t", f.options.Session, "copy-command", "")
			refresh() // a new view must not reauthorize the original gesture
			r, err := c.CopyPointerCommand(ctx, wirev2.CopyCommand{Action: wirev2.CopyPointerUp, X: 7, Y: 1})
			if aba {
				if err != nil || r.State != terminal.CommandRejected || r.Reason != "mode-stale" {
					t.Fatal("policy ABA revived old gesture", r, err)
				}
			} else if err != nil || r.State != terminal.CommandApplied {
				t.Fatal("same-value save revoked unchanged policy", r, err)
			}
			refresh()
			if spyCount(t, receipt) != 1 {
				t.Fatal("policy changed host clipboard")
			}
		})
	}
}

func TestNativeCopyBindingCannotHideInlineHookChain(t *testing.T) {
	for _, tc := range []struct{ name, hook, command string }{
		{"yank", "pane-set-clipboard", "copy-selection-no-clear"},
		{"cancel", "pane-mode-changed", "cancel"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The real engine stores an explicitly empty hook. It is harmless
			// if reached, but still represents an unreviewed callback chain.
			config := "set -g mode-keys vi\nset-hook -g " + tc.hook + " ''\nbind-key -T copy-mode-vi x send-keys -X " + tc.command + "\n"
			f, receipt := copySpyFixture(t, false, copyPolicyConfig(t, config))
			c, first := nativeCopyInteractions(t, f)
			v := copyCommandView(t, c, first.Header(), wirev2.CopyCommand{Action: wirev2.CopyEnter})
			defer func() { v.Release() }()
			next := copyCommandView(t, c, v.Header(), wirev2.CopyCommand{Action: wirev2.CopySelectLine})
			v.Release()
			v = next
			buffer := string(f.command("show-buffer", "-t", f.options.Session))
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			r, err := c.CopyStateCommand(ctx, wirev2.CopyCommand{Action: wirev2.CopyText, Text: "x"})
			if err != nil || r.State != terminal.CommandRejected || r.Reason != "mode-refused" {
				t.Fatal("bounded binding executed hidden hook chain", r, err)
			}
			next, err = c.Checkpoint(ctx)
			if err != nil {
				t.Fatal(err)
			}
			v.Release()
			v = next
			ackInputClient(t, c, v)
			if !v.Header().CopyMode || !v.Header().HasSelection || string(f.command("show-buffer", "-t", f.options.Session)) != buffer || spyCount(t, receipt) != 1 {
				t.Fatal("hook refusal changed mode/buffer/host")
			}
		})
	}
}
