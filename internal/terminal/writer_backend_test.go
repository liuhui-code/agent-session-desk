//go:build !windows

package terminal_test

import (
	"context"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type writerFixture struct {
	registry string // private fixture root, for explicit enumeration-path probes
	pid      int    // isolated registry-owned backend, for opt-in structural resource probes
	options  terminal.PSMuxOptions
	dial     func(context.Context) (net.Conn, error)
	command  func(...string) []byte
	attempt  func(...string) ([]byte, error)
	client   func(string, ...string) ([]byte, error) // same private environment, explicit client version
}

func writerRowStarts(frame terminal.Screen, prefix string) bool {
	for _, row := range frame.Rows {
		var line strings.Builder
		for _, run := range row.Runs {
			line.WriteString(run.Text)
		}
		if strings.HasPrefix(line.String(), prefix) {
			return true
		}
	}
	return false
}

func ownedWriterFixture(t *testing.T) writerFixture {
	return ownedWriterFixtureEnv(t, nil)
}

func ownedWriterFixtureEnv(t *testing.T, extra []string) writerFixture {
	t.Helper()
	binary := os.Getenv("ASD_WRITER_BACKEND")
	if binary == "" {
		t.Skip("set ASD_WRITER_BACKEND to isolated candidate executable")
	}
	root := t.TempDir()
	config := filepath.Join(root, "config")
	if err := os.WriteFile(config, nil, 0600); err != nil {
		t.Fatal(err)
	}
	env := []string{"PATH=/usr/bin:/bin", "HOME=" + root, "USERPROFILE=" + root, "TMPDIR=" + root,
		"SHELL=/bin/sh", "TERM=xterm-256color", "LANG=C", "PSMUX_NO_WARM=1", "PSMUX_ALLOW_NESTING=1",
		"PSMUX_DATA_DIR=" + filepath.Join(root, "registry"), "PSMUX_CONFIG_FILE=" + config,
		"XDG_CONFIG_HOME=" + filepath.Join(root, "config-home"), "XDG_STATE_HOME=" + filepath.Join(root, "state")}
	env = append(env, extra...)
	const namespace, session = "asd_writer_probe", "owned_shell"
	client := func(program string, args ...string) ([]byte, error) {
		ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		c := exec.CommandContext(ctx, program, append([]string{"-L", namespace}, args...)...)
		c.Dir, c.Env = root, env
		return c.CombinedOutput()
	}
	attempt := func(args ...string) ([]byte, error) { return client(binary, args...) }
	command := func(args ...string) []byte {
		t.Helper()
		output, err := attempt(args...)
		if err != nil {
			t.Fatalf("owned fixture command %q failed: %v (%d diagnostic bytes omitted)", args[0], err, len(output))
		}
		return output
	}
	command("new-session", "-d", "-s", session, "-c", root, "-x", "120", "-y", "32", "--", "/bin/sh", "-i")
	t.Cleanup(func() { command("kill-session", "-t", session) })
	base := filepath.Join(root, "registry") + "\\" + namespace + "__" + session
	key, err := os.ReadFile(base + ".key")
	if err != nil {
		t.Fatal(err)
	}
	port, err := os.ReadFile(base + ".port")
	if err != nil {
		t.Fatal(err)
	}
	pane, err := strconv.Atoi(strings.TrimPrefix(strings.TrimSpace(string(command("list-panes", "-t", session, "-F", "#{pane_id}"))), "%"))
	if err != nil {
		t.Fatal("invalid owned pane id")
	}
	pidData, _ := os.ReadFile(base + ".pid")
	pidText, _, _ := strings.Cut(strings.TrimSpace(string(pidData)), ":")
	pid, _ := strconv.Atoi(pidText)
	return writerFixture{registry: filepath.Join(root, "registry"), pid: pid, options: terminal.PSMuxOptions{Key: strings.TrimSpace(string(key)), Session: session, Pane: pane, Width: 120, Height: 32},
		dial: func(ctx context.Context) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "tcp", net.JoinHostPort("127.0.0.1", strings.TrimSpace(string(port))))
		}, command: command, attempt: attempt, client: client}
}

func TestWriterBackendViewAdmissionRejectsOnlyExcessClient(t *testing.T) {
	f := ownedWriterFixture(t)
	ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	var clients []*terminal.PSMux
	defer func() {
		for _, c := range clients {
			c.Close()
		}
	}()
	for i := 0; i < 4; i++ {
		c, err := terminal.DialPSMux(ctx, f.dial, f.options)
		if err != nil {
			t.Fatalf("admitted view %d: %v", i, err)
		}
		clients = append(clients, c)
	}
	extra, err := terminal.DialPSMux(ctx, f.dial, f.options)
	if extra != nil {
		extra.Close()
	}
	if err == nil {
		t.Fatal("fifth persistent view was admitted beyond the four-view budget")
	}
	if !strings.Contains(err.Error(), "resource budget exhausted") {
		t.Fatal("refusal lost its resource classification", err)
	}
	// Existing clients retain the original pane and can still execute input.
	if err = clients[1].SendText(ctx, "printf '\\033[HWRITER_ADMISSION_OK\\n'"); err == nil {
		err = clients[1].SendKey(ctx, "Enter")
	}
	if err != nil {
		t.Fatal("refusal poisoned accepted client", err)
	}
	for {
		frame, e := clients[1].Next(ctx)
		if e != nil {
			t.Fatal(e)
		}
		if writerRowStarts(frame, "WRITER_ADMISSION_OK") {
			break
		}
	}
	if got := strings.TrimSpace(string(f.command("list-panes", "-t", f.options.Session, "-F", "#{pane_id}"))); got != "%"+strconv.Itoa(f.options.Pane) {
		t.Fatal("refusal replaced original pane")
	}
	t.Log("four accepted views remain usable; only fifth refused; original pane retained")
}
