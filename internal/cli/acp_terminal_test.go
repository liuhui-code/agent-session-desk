package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/prediction"
)

func TestACPTerminalProfileConsentAndIsolation(t *testing.T) {
	root := t.TempDir()
	main, predictor := filepath.Join(root, "main"), filepath.Join(root, "predictor")
	for _, dir := range []string{main, predictor} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(root, "acp.toml")
	adapter := filepath.Join(root, "index.js")
	for _, tt := range []struct {
		name, home string
		consent    bool
		wantErr    bool
	}{
		{"off", "", false, false},
		{"on", predictor, true, false},
		{"same", main, true, true},
		{"ancestor", root, true, true},
		{"relative", "relative", true, true},
		{"removed prediction home", filepath.Join(root, "removed"), true, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			doc := fmt.Sprintf("schema_version = 1\n[agent]\nkind = 'codex'\nadapter = %q\nhome = %q\n", adapter, main)
			doc += fmt.Sprintf("[prediction]\nkind = 'claude'\nadapter = %q\nhome = %q\nshare_turn_text = %t\n", adapter, tt.home, tt.consent)
			if err := os.WriteFile(path, []byte(doc), 0600); err != nil {
				t.Fatal(err)
			}
			got, p, err := loadACPTerminalProfile(path)
			if tt.wantErr {
				if err == nil || p != nil {
					t.Fatalf("accepted unsafe configuration: %v", err)
				}
				return
			}
			wantProvider := tt.consent && tt.home == predictor
			if err != nil || got.CodexHome == "" || (p != nil) != wantProvider {
				t.Fatalf("unexpected configuration: %v", err)
			}
			if wantProvider && p.(prediction.ACP).ClaudeHome == "" {
				t.Fatal("missing isolated Claude home")
			}
		})
	}
}

func TestACPTerminalProfileLaunch(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "profile.toml")
	profile := fmt.Sprintf("schema_version = 1\n[agent]\nkind = 'codex'\nadapter = %q\nhome = %q\n", filepath.Join(root, "adapter.js"), root)
	if err := os.WriteFile(file, []byte(profile), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"--acp-profile", file}
	l, err := parseLaunch(args, io.Discard, io.Discard)
	if runtime.GOOS == "darwin" {
		if err != nil || len(l.Args) != 2 || l.Args[0] != acpTerminalCommand || l.Args[1] != file || !filepath.IsAbs(l.Executable) {
			t.Fatalf("ACP launch: %+v %v", l, err)
		}
	} else if err == nil {
		t.Fatal("advertised managed ACP launch on an unsupported platform")
	}
	for _, flags := range [][]string{{"--env", "TOKEN=synthetic"}, {"--template", "sample"}, {"--", "shell"}} {
		if _, err := parseLaunch(append(args, flags...), io.Discard, io.Discard); err == nil {
			t.Fatalf("ambiguous ACP launch accepted: %v", flags)
		}
	}
	l, err = parseLaunch([]string{"--", "codex", "--version"}, io.Discard, io.Discard)
	if err != nil || l.Executable != "codex" || len(l.Args) != 1 || l.Args[0] != "--version" {
		t.Fatalf("ordinary CLI changed: %+v %v", l, err)
	}
}
