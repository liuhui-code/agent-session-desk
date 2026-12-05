//go:build !windows

package terminal_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestV2MouseConnectionReachesOwnedForegroundPTYExactlyOnce(t *testing.T) {
	binary := os.Getenv("ASD_V2_MOUSE_BACKEND")
	if binary == "" {
		t.Skip("set isolated program-mouse service fixture")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	pressureReceipt := ""
	var extra []string
	if os.Getenv("ASD_MOUSE_PRESSURE_EXPECT") == "1" {
		pressureReceipt = filepath.Join(t.TempDir(), "public-pressure.txt")
		extra = []string{"ASD_MOUSE_PRESSURE_RECEIPT=" + pressureReceipt}
	}
	f := ownedWriterFixtureEnv(t, extra)
	endpointShellMarker(t, f, `ASD_MOUSE_ORIGINAL_PID=$$; ASD_MOUSE_TOKEN=kept; printf '\033[2J\033[HGO_MOUSE_SHELL\n'`, "GO_MOUSE_SHELL")
	path := filepath.Join(t.TempDir(), "public_mouse_reader.py")
	script := `import os, sys, termios, tty
old=termios.tcgetattr(0)
expected=b"\x1b[<28;5;3M\x1b[<60;5;3M\x1b[<28;5;3m\x1b[<63;5;3M\x1b[<92;5;3M\x1b[<93;5;3M"
got=b""
try:
    tty.setraw(0)
    os.write(1,b"\x1b[?1003h\x1b[?1006h\x1b[2J\x1b[HGO_MOUSE_READY\n")
    while len(got)<=4096:
        ch=os.read(0,1)
        if not ch or ch==b"X": break
        got+=ch
finally:
    os.write(1,b"\x1b[?1003l\x1b[?1006l")
    termios.tcsetattr(0,termios.TCSANOW,old)
print("GO_MOUSE_EXACT_ONCE" if got==expected else "GO_MOUSE_BAD",flush=True)
`
	if pressureReceipt != "" {
		script = strings.Replace(script, `\x1b[<60;5;3M`, "", 1)
	}
	if os.Getenv("ASD_MOUSE_IGNORED_EXPECT") == "1" {
		script = strings.Replace(script, `\x1b[<63;5;3M\x1b[<92;5;3M\x1b[<93;5;3M`, "", 1)
	}
	if e := os.WriteFile(path, []byte(script), 0600); e != nil {
		t.Fatal(e)
	}
	eventShellCommand(t, f, "python3 '"+strings.ReplaceAll(path, "'", "'\\''")+"'")
	waitPublicMarker(t, f, "GO_MOUSE_READY")
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	socket, e := f.dial(ctx)
	if e != nil {
		t.Fatal(e)
	}
	core, first, e := terminal.OpenPSMuxV2Mouse(ctx, socket, f.options, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.ProgramMouse)
	if e != nil {
		t.Fatal("real backend program-mouse negotiation", e)
	}
	c, e := terminal.NewPSMuxV2Connection(core, first, "owned-session", "owned-run")
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	target := terminal.ViewTarget{SessionID: "owned-session", RunID: "owned-run", Generation: 1}
	if e = c.BindViewTarget(target); e != nil {
		t.Fatal(e)
	}
	s, e := c.Next(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Release()
	if !s.WantsMouse {
		t.Fatal("live parser did not retain tracking mode")
	}
	if e = c.ApplyViewTarget(s, target); e != nil {
		t.Fatal(e)
	}
	for _, action := range []string{"down", "drag", "up", "move", "wheel-up", "wheel-down"} {
		if action == "drag" && pressureReceipt != "" {
			if e = c.Mouse(ctx, action, "left", 7, 4, 2); !errors.Is(e, terminal.ErrInputNotSent) {
				t.Fatal("ordinary drag borrowed protected quota", e)
			}
			continue
		}
		button := "left"
		if action == "move" || strings.HasPrefix(action, "wheel-") {
			button = "none"
		}
		if e = c.Mouse(ctx, action, button, 7, 4, 2); e != nil {
			t.Fatal(action, e)
		}
	}
	if e = c.SendText(ctx, "X"); e != nil {
		t.Fatal(e)
	}
	waitPublicMarker(t, f, "GO_MOUSE_EXACT_ONCE")
	if pressureReceipt != "" {
		data, err := os.ReadFile(pressureReceipt)
		if err != nil {
			t.Fatal(err)
		}
		fields := strings.Fields(string(data))
		if len(fields) != 9 || fields[0] != "press" || fields[1] != "33554432" || fields[2] != "33554432" || fields[3] != "release-admission" || fields[4] != "33554432" || fields[5] != "33554432" || fields[6] != "release-retired" || fields[8] != "33554432" {
			t.Fatal("actual pressure stages missing", len(data))
		}
		retired, err := strconv.Atoi(fields[7])
		if err != nil || retired < 1 || retired > 33554432 {
			t.Fatal("invalid retired structural count")
		}
		t.Logf("press/admission quota=%s/%s; actual release retirement=%d", fields[1], fields[2], retired)
	}
	c.Close()
	endpointShellMarker(t, f, `test "$$" = "$ASD_MOUSE_ORIGINAL_PID" && printf '\033[HGO_MOUSE_AFTER_%s\n' "$ASD_MOUSE_TOKEN"`, "GO_MOUSE_AFTER_kept")
}

func TestV2MouseLegacyAndUTF8ReachOwnedForegroundWithoutSGRAssumption(t *testing.T) {
	binary := os.Getenv("ASD_V2_MOUSE_BACKEND")
	if binary == "" {
		t.Skip("set isolated program-mouse fixture")
	}
	for _, tc := range []struct {
		name, modes, expected string
		x, y, width, height   int
	}{
		{"legacy", `\x1b[?1003h\x1b[?1006l\x1b[?1005l`, "1b5b4d3c25231b5b4d5c25231b5b4d3f25231b5b4d5f25231b5b4d7c25231b5b4d7d2523", 4, 2, 120, 32},
		{"utf8-large", `\x1b[?1003h\x1b[?1006l\x1b[?1005h`, "1b5b4d3cc894c3a81b5b4d5cc894c3a81b5b4d3fc894c3a81b5b4d5fc894c3a81b5b4d7cc894c3a81b5b4d7dc894c3a8", 499, 199, 500, 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ASD_WRITER_BACKEND", binary)
			f := ownedWriterFixture(t)
			path := filepath.Join(t.TempDir(), "public_mouse_encoding.py")
			script := `import os,sys,termios,tty
old=termios.tcgetattr(0)
got=b""
try:
    tty.setraw(0)
    os.write(1,b"` + tc.modes + `\x1b[2J\x1b[HGO_ENCODING_READY\n")
    while len(got)<=4096:
        ch=os.read(0,1)
        if not ch or ch==b"X": break
        got+=ch
finally:
    os.write(1,b"\x1b[?1003l\x1b[?1005l\x1b[?1006l")
    termios.tcsetattr(0,termios.TCSANOW,old)
print("GO_ENCODING_EXACT" if got==bytes.fromhex("` + tc.expected + `") else "GO_ENCODING_BAD",flush=True)
`
			if e := os.WriteFile(path, []byte(script), 0600); e != nil {
				t.Fatal(e)
			}
			eventShellCommand(t, f, "python3 '"+strings.ReplaceAll(path, "'", "'\\''")+"'")
			waitPublicMarker(t, f, "GO_ENCODING_READY")
			f.options.Width, f.options.Height = tc.width, tc.height
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			socket, e := f.dial(ctx)
			if e != nil {
				t.Fatal(e)
			}
			c, v, e := terminal.OpenPSMuxV2Mouse(ctx, socket, f.options, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.ProgramMouse)
			if e != nil {
				t.Fatal(e)
			}
			defer c.Close()
			defer v.Release()
			h := v.Header()
			if h.Cols != uint16(tc.width) || h.Rows != uint16(tc.height) {
				t.Fatal("requested viewport not established")
			}
			if e = c.Acknowledge(ctx, h.Epoch, h.Seq); e != nil {
				t.Fatal(e)
			}
			for _, action := range []wirev2.MouseAction{wirev2.MousePress, wirev2.MouseDrag, wirev2.MouseRelease, wirev2.MouseHover, wirev2.MouseWheelUp, wirev2.MouseWheelDown} {
				button := uint8(0)
				if action >= wirev2.MouseHover {
					button = 3
				}
				r, e := c.SubmitMouse(ctx, wirev2.MouseCommand{Action: action, Button: button, Modifiers: 7, X: uint16(tc.x), Y: uint16(tc.y)})
				if e != nil || r.State != terminal.InputWritten || !r.CreditReturned {
					t.Fatal(action, r, e)
				}
			}
			if r, e := c.SubmitText(ctx, "X"); e != nil || r.State != terminal.InputWritten {
				t.Fatal(r, e)
			}
			waitPublicMarker(t, f, "GO_ENCODING_EXACT")
		})
	}
}
