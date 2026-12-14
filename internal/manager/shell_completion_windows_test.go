//go:build windows

package manager_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/manager"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
)

type shellCaptureTerminal struct {
	*terminal
	launch session.Launch
}

func (f *shellCaptureTerminal) Start(ctx context.Context, l session.Launch) (session.Session, error) {
	f.launch = l
	return f.terminal.Start(ctx, l)
}

func TestWindowsShellCompletionKeepsOriginalLaunchMetadata(t *testing.T) {
	root := t.TempDir()
	t.Setenv("LocalAppData", root)
	t.Setenv("ASD_SHELL_COMPLETION", "")
	exe := filepath.Join(root, "powershell.exe")
	if err := os.WriteFile(exe, nil, 0600); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	path := filepath.Join(root, "metadata.sqlite3")
	db, err := store.Open(ctx, path, "shell-completion")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	v := observed()
	v.Command = exe
	f := &shellCaptureTerminal{terminal: &terminal{items: []session.Session{v}}}
	original := session.Launch{Executable: exe, Dir: root, Args: []string{"-NoLogo", "-NoProfile", "-NoExit"}}
	if _, err = manager.New(f, db).Start(ctx, original); err != nil {
		t.Fatal(err)
	}
	if reflect.DeepEqual(f.launch.Args, original.Args) || f.launch.Args[len(f.launch.Args)-2] != "-EncodedCommand" {
		t.Fatal("shell startup not prepared")
	}
	reader, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var doc string
	if err = reader.QueryRowContext(ctx, "SELECT document FROM run_launches").Scan(&doc); err != nil {
		t.Fatal(err)
	}
	var saved session.Launch
	if err = json.Unmarshal([]byte(doc), &saved); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(saved.Args, original.Args) {
		t.Fatal("generated bootstrap persisted into user launch")
	}
}

func TestWindowsShellCompletionHonorsLastEnvironmentOverride(t *testing.T) {
	for _, tt := range []struct {
		name, parent string
		env          []string
		want         bool
	}{
		{"parent off", "0", nil, false},
		{"launch enables", "0", []string{"asd_shell_completion=1"}, true},
		{"last launch override disables", "1", []string{"ASD_SHELL_COMPLETION=1", "asd_shell_completion=0"}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			t.Setenv("LocalAppData", root)
			t.Setenv("ASD_SHELL_COMPLETION", tt.parent)
			exe := filepath.Join(root, "powershell.exe")
			if err := os.WriteFile(exe, nil, 0600); err != nil {
				t.Fatal(err)
			}
			ctx := context.Background()
			db, err := store.Open(ctx, filepath.Join(root, "metadata.sqlite3"), "shell-policy")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			v := observed()
			v.Command = exe
			f := &shellCaptureTerminal{terminal: &terminal{items: []session.Session{v}}}
			original := session.Launch{Executable: exe, Dir: root, Args: []string{"-NoProfile", "-NoExit"}, Env: tt.env}
			if _, err = manager.New(f, db).Start(ctx, original); err != nil {
				t.Fatal(err)
			}
			if got := !reflect.DeepEqual(f.launch.Args, original.Args); got != tt.want {
				t.Fatal("wrong completion policy", got)
			}
		})
	}
}
