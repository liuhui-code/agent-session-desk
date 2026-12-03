package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/backend"
	"github.com/liuhui-code/agent-session-desk/internal/ui"
	"github.com/liuhui-code/agent-session-desk/internal/updater"
)

type workbenchUpdateExit struct {
	root   string
	args   []string
	review updater.Review
}

func (*workbenchUpdateExit) Error() string { return "workbench closed for explicit update" }

func workbenchUpdates(options backend.Options, stateDir string) (ui.UpdateActions, string) {
	unavailable := ui.UpdateActions{Unavailable: "Program updates require the current managed Windows amd64 portable installation"}
	if runtime.GOOS != "windows" || runtime.GOARCH != "amd64" {
		return unavailable, ""
	}
	self, err := os.Executable()
	if err != nil {
		return unavailable, ""
	}
	root := filepath.Dir(self)
	defaults, dir, err := portableOptions(filepath.Join(root, "asd.exe"), backend.Options{}, "")
	if err != nil || defaults.TerminalBundle == "" || !samePortableScope(options, stateDir, defaults, dir) {
		return unavailable, ""
	}
	engine := newUpdateEngine(root, true)
	running := updater.CurrentProbe()
	inspect := func(ctx context.Context) (updater.Review, error) { return engine.Review(ctx, self, running) }
	return ui.UpdateActions{
		Inspect: inspect,
		Download: func(ctx context.Context, tag string) error {
			return downloadForWorkbench(ctx, tag, inspect, func(ctx context.Context, tag string) error {
				return engine.Download(ctx, tag, updater.Client{})
			})
		},
		Discard: func(ctx context.Context) error {
			target, err := updater.Entrypoint(ctx, root)
			if err != nil {
				return err
			}
			a, e1 := os.Stat(self)
			b, e2 := os.Stat(target)
			if e1 != nil || e2 != nil || !os.SameFile(a, b) {
				return fmt.Errorf("current installation changed; no discard")
			}
			return engine.Discard(ctx)
		},
	}, root
}

func downloadForWorkbench(ctx context.Context, tag string, inspect func(context.Context) (updater.Review, error), download func(context.Context, string) error) error {
	check, stop := context.WithTimeout(ctx, updater.InspectionTimeout)
	r, err := inspect(check)
	if check.Err() != nil {
		err = check.Err()
	}
	stop()
	if err != nil {
		return &updater.PreDownloadInspectionError{Err: err}
	}
	if r.PlanID != "" {
		return &updater.PreDownloadInspectionError{Err: fmt.Errorf("candidate already staged; inspect or discard first")}
	}
	return download(ctx, tag)
}
func samePortableScope(a backend.Options, adir string, b backend.Options, bdir string) bool {
	equal := func(a, b string) bool { return strings.EqualFold(filepath.Clean(a), filepath.Clean(b)) }
	return a.Binary == "" && a.Namespace == b.Namespace && equal(a.TerminalBundle, b.TerminalBundle) && equal(a.RuntimeDir, b.RuntimeDir) && equal(adir, bdir)
}

// Drop only internal handoff flags. Values belonging to other global flags
// remain literal even when they happen to look like an internal flag.
func updateRestartArgs(args []string) []string {
	var result []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		key, _, hasValue := strings.Cut(arg, "=")
		switch key {
		case "--inside-terminal", "-inside-terminal":
			continue
		case "--window-token", "-window-token":
			if !hasValue {
				i++
			}
			continue
		}
		result = append(result, arg)
		if !hasValue {
			switch key {
			case "--backend", "--terminal-bundle", "--runtime-dir", "--namespace", "--state-dir", "--config", "--pet-style", "--document-app", "-backend", "-terminal-bundle", "-runtime-dir", "-namespace", "-state-dir", "-config", "-pet-style", "-document-app":
				if i+1 < len(args) {
					i++
					result = append(result, args[i])
				}
			}
		}
	}
	return result
}

func completeWorkbenchUpdate(ctx context.Context, r *workbenchUpdateExit, apply func(context.Context, string) (updater.Receipt, error), entry func(context.Context) (string, error), start func(string, []string) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	receipt, err := apply(ctx, r.review.PlanID)
	if err != nil {
		return fmt.Errorf("update not completed; inspect update status / repair before retrying: %w", err)
	}
	target, err := entry(ctx)
	if err != nil || filepath.Base(target) != receipt.Current {
		return fmt.Errorf("program switch may be committed; entrypoint changed; inspect update status before starting")
	}
	if err = ctx.Err(); err != nil {
		return fmt.Errorf("program switched; restart cancelled; open the original shortcut once")
	}
	if err = start(target, updateRestartArgs(r.args)); err != nil {
		return fmt.Errorf("program switched; restart failed; open the original shortcut once or inspect update rollback: %w", err)
	}
	return nil
}
func finishWorkbenchUpdate(ctx context.Context, r *workbenchUpdateExit, input io.Reader, output, diag io.Writer) error {
	fmt.Fprintln(output, "Applying verified update; background Runs remain alive…")
	engine := newUpdateEngine(r.root, true)
	short, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	return completeWorkbenchUpdate(short, r, engine.ApplyReviewed, func(ctx context.Context) (string, error) { return updater.Entrypoint(ctx, r.root) }, func(target string, args []string) error {
		// This is the finite outer Windows Terminal launcher, not the resident UI.
		// It exits after WaitReady, so upgrades do not retain a chain of UI parents.
		cmd := exec.CommandContext(short, target, args...)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = input, output, diag
		cmd.WaitDelay = time.Second
		return cmd.Run()
	})
}
