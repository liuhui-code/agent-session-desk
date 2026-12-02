package cli

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/backend"
	"github.com/liuhui-code/agent-session-desk/internal/updater"
)

func TestWorkbenchUpdateHandoffWaitsForShutdownAndStartsExactlyOnce(t *testing.T) {
	var events []string
	runUI := func() error {
		defer func() { events = append(events, "metadata closed", "instance closed") }()
		return &workbenchUpdateExit{review: updater.Review{PlanID: "consented"}, args: []string{"--pet", "--pet-style", "anya", "--inside-terminal", "--window-token", "old-token", "--config=my.toml"}}
	}
	err := runUI() // All production run() defers complete at this boundary.
	var request *workbenchUpdateExit
	if !errors.As(err, &request) {
		t.Fatal(err)
	}
	apply := func(_ context.Context, id string) (updater.Receipt, error) {
		if id != "consented" {
			t.Fatal("different consent")
		}
		events = append(events, "apply")
		return updater.Receipt{Current: "next.exe"}, nil
	}
	lookup := func(context.Context) (string, error) {
		events = append(events, "entrypoint")
		return "/bundle/next.exe", nil
	}
	start := func(target string, args []string) error {
		events = append(events, "start")
		want := []string{"--pet", "--pet-style", "anya", "--config=my.toml"}
		if target != "/bundle/next.exe" || !reflect.DeepEqual(args, want) {
			t.Fatalf("%s %v", target, args)
		}
		return nil
	}
	if err = completeWorkbenchUpdate(context.Background(), request, apply, lookup, start); err != nil {
		t.Fatal(err)
	}
	want := []string{"metadata closed", "instance closed", "apply", "entrypoint", "start"}
	if !reflect.DeepEqual(events, want) {
		t.Fatal(events)
	}
}

func TestWorkbenchUpdateFailureNeverRetriesOrStartsAnotherProgram(t *testing.T) {
	for _, kind := range []string{"apply", "entry", "changed-entry", "start", "cancel"} {
		t.Run(kind, func(t *testing.T) {
			applied, started := 0, 0
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if kind == "cancel" {
				cancel()
			}
			err := completeWorkbenchUpdate(ctx, &workbenchUpdateExit{}, func(context.Context, string) (updater.Receipt, error) {
				applied++
				if kind == "apply" {
					return updater.Receipt{}, errors.New("disk full")
				}
				return updater.Receipt{Current: "next.exe"}, nil
			}, func(context.Context) (string, error) {
				if kind == "entry" {
					return "", errors.New("manifest invalid")
				}
				if kind == "changed-entry" {
					return "/other.exe", nil
				}
				return "/next.exe", nil
			}, func(string, []string) error { started++; return errors.New("could not launch") })
			if err == nil || applied > 1 || started > 1 || (kind != "start" && started != 0) || (kind == "cancel" && applied != 0) {
				t.Fatal(err, applied, started)
			}
		})
	}
}

func TestRestartArgumentsPreserveLiteralValuesAndDropOnlyInternalWindowBinding(t *testing.T) {
	got := updateRestartArgs([]string{"--config", "--window-token", "--inside-terminal=true", "--window-token=old", "--document-app", "system-notepad", "--pet", "--pet-style=anya"})
	want := []string{"--config", "--window-token", "--document-app", "system-notepad", "--pet", "--pet-style=anya"}
	if !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
}

func TestWorkbenchUpdatesRequireTheExactManagedScope(t *testing.T) {
	base := backend.Options{TerminalBundle: "/portable/terminal-runtime", RuntimeDir: "/portable/data/runtime", Namespace: "portable"}
	if !samePortableScope(base, "/portable/data/state", base, "/portable/data/state") {
		t.Fatal("default scope refused")
	}
	for _, kind := range []string{"binary", "runtime", "bundle", "namespace", "state"} {
		t.Run(kind, func(t *testing.T) {
			changed := base
			dir := "/portable/data/state"
			switch kind {
			case "binary":
				changed.Binary = "external.exe"
			case "runtime":
				changed.RuntimeDir = "/other/runtime"
			case "bundle":
				changed.TerminalBundle = "/other/bundle"
			case "namespace":
				changed.Namespace = "other"
			case "state":
				dir = "/other/state"
			}
			if samePortableScope(changed, dir, base, "/portable/data/state") {
				t.Fatal("custom scope accepted")
			}
		})
	}
}
