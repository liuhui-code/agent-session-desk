//go:build !windows

package terminal_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func copySpyFixture(t *testing.T, binding bool, extraEnv ...string) (writerFixture, string) {
	t.Helper()
	binary := os.Getenv("ASD_V2_COPY_INTERACTION_BACKEND")
	if binary == "" {
		t.Skip("set isolated clipboard-spy copy interaction build")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	receipt := filepath.Join(t.TempDir(), "owned-clipboard-count.txt")
	if e := os.WriteFile(receipt, []byte("0\n"), 0600); e != nil {
		t.Fatal(e)
	}
	extra := []string{"ASD_COPY_CLIPBOARD_RECEIPT=" + receipt}
	extra = append(extra, extraEnv...)
	if binding {
		path := filepath.Join(t.TempDir(), "owned-copy.conf")
		if e := os.WriteFile(path, []byte("set -g mode-keys vi\nbind-key -T copy-mode-vi x send-keys -X copy-selection-and-cancel\n"), 0600); e != nil {
			t.Fatal(e)
		}
		extra = append(extra, "PSMUX_CONFIG_FILE="+path)
	}
	f := ownedWriterFixtureEnv(t, extra)
	endpointShellMarker(t, f, `ASD_COPY_SCOPE_PID=$$; ASD_COPY_SCOPE_TOKEN=kept; printf '\033[2J\033[HLEGACY_SPY_CONTROL\n'`, "LEGACY_SPY_CONTROL")
	f.command("copy-mode", "-t", f.options.Session)
	f.command("send-keys", "-t", f.options.Session, "-X", "select-line")
	f.command("send-keys", "-t", f.options.Session, "-X", "copy-selection-and-cancel")
	deadline := time.Now().Add(time.Second)
	for spyCount(t, receipt) != 1 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if spyCount(t, receipt) != 1 {
		t.Fatal("spy was not proven by actual legacy copy control")
	}
	t.Logf("legacy control pane_in_mode=%s", strings.TrimSpace(string(f.command("display-message", "-t", f.options.Session, "-p", "#{pane_in_mode}"))))
	return f, receipt
}
func spyCount(t *testing.T, path string) int {
	t.Helper()
	data, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	n, e := strconv.Atoi(strings.TrimSpace(string(data)))
	if e != nil {
		t.Fatal("invalid metadata-only clipboard count")
	}
	return n
}
func nativeCopyInteractions(t *testing.T, f writerFixture) (*terminal.PSMuxV2View, *wirev2.DecodedView) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	socket, e := f.dial(ctx)
	if e != nil {
		t.Fatal(e)
	}
	c, v, e := terminal.OpenPSMuxV2CopyInteraction(ctx, socket, f.options, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.CopyState|wirev2.Viewport|wirev2.ProgramMouse|wirev2.CopyInteraction)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { c.Close(); v.Release() })
	enableEventClient(t, c, v)
	return c, v
}
func TestNativeCopyKeysPromptsAndYankKeepOneOriginalOrigin(t *testing.T) {
	for _, binding := range []bool{false, true} {
		t.Run(strconv.FormatBool(binding), func(t *testing.T) {
			f, receipt := copySpyFixture(t, binding)
			t.Cleanup(func() {
				if t.Failed() {
					data := string(f.command("capture-pane", "-p", "-t", f.options.Session))
					start := strings.Index(data, "PUBLIC_COPY_READY")
					prefix := -1
					for _, line := range strings.Split(data, "\n") {
						if n := strings.Index(line, "PUBLIC_COPY_READY"); n >= 0 {
							prefix = n
							break
						}
					}
					lengths := []int{}
					for _, line := range strings.Split(data, "\n") {
						lengths = append(lengths, utf8.RuneCountInString(line))
					}
					t.Logf("owned marker metadata bytes=%d index=%d prefix=%d source-command-echo=%t legacy=%t new=%t var=%t row_runes=%v mode=%s", len(data), start, prefix, strings.Contains(data, "printf"), strings.Contains(data, "LEGACY_SPY_CONTROL"), strings.Contains(data, "PUBLIC_SCOPE"), strings.Contains(data, "ASD_COPY_SCOPE_PID"), lengths, strings.TrimSpace(string(f.command("display-message", "-t", f.options.Session, "-p", "#{pane_in_mode}"))))
				}
			})
			endpointShellMarker(t, f, `printf '\033[2J\033[HPUBLIC_SCOPE \033]8;;file:///tmp/asd-public.md\007\347\225\214e\314\201\360\237\231\202\033]8;;\007\nPUBLIC_COPY_READY\n'`, "PUBLIC_COPY_READY")
			c, view := nativeCopyInteractions(t, f)
			if !view.Retain() {
				t.Fatal("initial view owner ended")
			}
			ctxSize, stopSize := context.WithTimeout(context.Background(), 3*time.Second)
			sized, e := c.ResizeViewport(ctxSize, 191, 69)
			if e != nil || sized.State != terminal.ViewportApplied {
				stopSize()
				t.Fatal("scoped resize", e)
			}
			nextSize, e := c.Checkpoint(ctxSize)
			stopSize()
			if e != nil {
				t.Fatal(e)
			}
			view.Release()
			view = nextSize
			ackInputClient(t, c, view)
			apply := func(command wirev2.CopyCommand) {
				next := copyCommandView(t, c, view.Header(), command)
				view.Release()
				view = next
			}
			defer func() { view.Release() }()
			apply(wirev2.CopyCommand{Action: wirev2.CopyEnter})
			apply(wirev2.CopyCommand{Action: wirev2.CopyText, Text: "/"})
			if !view.Header().HasPrompt {
				t.Fatal("native search prompt did not open")
			}
			apply(wirev2.CopyCommand{Action: wirev2.CopyText, Text: "PUBLIC_SCOPE 界"})
			if !view.Header().HasPrompt {
				t.Fatal("native prompt text was not retained")
			}
			apply(wirev2.CopyCommand{Action: wirev2.CopyKey, Text: "Enter"})
			if view.Header().HasPrompt || !view.Header().CopyMode {
				t.Fatal("native search Enter did not return to copy")
			}
			apply(wirev2.CopyCommand{Action: wirev2.CopyMove, DX: -500, DY: -200})
			apply(wirev2.CopyCommand{Action: wirev2.CopySelectLine})
			if !view.Header().HasSelection {
				t.Fatal("native line selection absent")
			}
			key := "Enter"
			action := wirev2.CopyKey
			if binding {
				key = "x"
				action = wirev2.CopyText
			}
			r, e := c.CopyStateCommand(context.Background(), wirev2.CopyCommand{Action: action, Text: key})
			if e != nil || r.State != terminal.CommandApplied {
				t.Fatal("native yank was not applied", e)
			}
			if spyCount(t, receipt) != 1 {
				t.Fatal("ASD copy leaked to backend native clipboard outlet")
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			event, e := c.NextEvent(ctx)
			if e != nil {
				t.Fatal("original yank event absent", e)
			}
			defer event.Release()
			h := event.Header()
			if h.Source != "user_yank" || h.Audience != "origin_binding" || h.RequestID != r.RequestID || !strings.HasPrefix(event.Text(), "PUBLIC_SCOPE ") || !strings.HasSuffix(event.Text(), "\n") {
				t.Fatal("lost exact original selection or requester")
			}
			if e = c.ConsumeEvent(ctx, event, terminal.EventRejected); e != nil {
				t.Fatal(e)
			}
			// Legacy dump may still contain the earlier control's one-shot root field;
			// it must not contain this new v2 operation's clipboard payload.
			var root struct {
				Clipboard string `json:"clipboard_osc52"`
			}
			if e = json.Unmarshal(f.command("dump-state", "-t", f.options.Session), &root); e != nil {
				t.Fatal("invalid owned dump")
			}
			if root.Clipboard == base64.StdEncoding.EncodeToString([]byte(event.Text())) {
				t.Fatal("same v2 yank re-entered replaceable legacy clipboard field")
			}
			next, e := c.Checkpoint(ctx)
			if e != nil {
				t.Fatal(e)
			}
			view.Release()
			view = next
			ackInputClient(t, c, view)
			if view.Header().CopyMode {
				t.Fatal("yank did not leave native copy mode")
			}
			in, e := c.SubmitText(ctx, `test "$$" = "$ASD_COPY_SCOPE_PID" && printf '\033[HCOPY_SCOPE_AFTER_%s\n' "$ASD_COPY_SCOPE_TOKEN"`+"\r")
			if e != nil || in.State != terminal.InputWritten {
				t.Fatal("original shell input unavailable", e)
			}
			waitPublicMarker(t, f, "COPY_SCOPE_AFTER_kept")
			t.Logf("actual %dx%d original engine prompt, selection and scoped yank; binding=%t; backend clipboard substitute count stayed 1", view.Header().Cols, view.Header().Rows, binding)
		})
	}
}
