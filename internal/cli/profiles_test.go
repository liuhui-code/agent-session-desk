package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/backend"
	"github.com/liuhui-code/agent-session-desk/internal/profiles"
	"github.com/liuhui-code/agent-session-desk/internal/ui"
)

func runProfiles(t *testing.T, state string, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	flags := []string{"--backend", filepath.Join(t.TempDir(), "absent-backend"), "--state-dir", state, "profiles"}
	code := Run(context.Background(), append(flags, args...), strings.NewReader(""), &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestProfilesOfflinePathIsTheUIFileAndDoesNotCreateState(t *testing.T) {
	root := filepath.Join(t.TempDir(), "not-created")
	code, out, errOut := runProfiles(t, root, "path")
	want := filepath.Join(root, "terminal-profiles.toml")
	if code != 0 || strings.TrimSpace(out) != want {
		t.Fatalf("path: %d %q %q", code, out, errOut)
	}
	settings := withQuickLaunch(ui.Options{}, backend.Options{}, root, "")
	if settings.ProfilesPath != want {
		t.Fatal("CLI/UI use different profile files")
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatal("path created state or backend files", err)
	}
}

func TestProfilesOfflineImportCheckAndRepeatedImport(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "old presets.toml")
	want := profiles.Library{Version: 1, Profiles: []profiles.Profile{{ID: "b", Name: "中文", Command: `Write-Output 'single "double"'`}, {ID: "a", Name: "Plain shell"}}}
	if err := profiles.Save(source, want); err != nil {
		t.Fatal(err)
	}
	state := filepath.Join(root, "state")
	for i := 0; i < 2; i++ {
		code, out, errOut := runProfiles(t, state, "import", source)
		var result struct{ Imported, Skipped int }
		if code != 0 || json.Unmarshal([]byte(out), &result) != nil {
			t.Fatalf("import: %d %q %q", code, out, errOut)
		}
		if i == 0 && result.Imported != 2 || i == 1 && (result.Imported != 0 || result.Skipped != 2) {
			t.Fatal("not idempotent", result)
		}
	}
	code, out, errOut := runProfiles(t, state, "check")
	var result struct {
		Path    string
		Version int `json:"schema_version"`
		Count   int `json:"profiles"`
		Exists  bool
	}
	if code != 0 || json.Unmarshal([]byte(out), &result) != nil || result.Version != 1 || result.Count != 2 || !result.Exists {
		t.Fatalf("check: %d %q %q", code, out, errOut)
	}
	lib, err := profiles.Load(withQuickLaunch(ui.Options{}, backend.Options{}, state, "").ProfilesPath)
	if err != nil || len(lib.Profiles) != 2 || lib.Profiles[0] != want.Profiles[0] || lib.Profiles[1] != want.Profiles[1] {
		t.Fatal("UI file changed values/identity/order", lib, err)
	}
	if _, err := os.Stat(filepath.Join(state, "metadata.sqlite3")); !os.IsNotExist(err) {
		t.Fatal("offline command opened metadata")
	}
}

func TestProfilesOfflineInvalidVersionProtectsFileAndNeverUsesLaunchConfig(t *testing.T) {
	state := t.TempDir()
	path := filepath.Join(state, "terminal-profiles.toml")
	raw := []byte("schema_version = 99\n# keep original\n")
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := runProfiles(t, state, "check")
	if code == 0 || !strings.Contains(errOut, "version") {
		t.Fatal("unsupported version accepted", code, errOut)
	}
	after, _ := os.ReadFile(path)
	if !bytes.Equal(raw, after) {
		t.Fatal("check overwrote original")
	}
	var out, errors bytes.Buffer
	code = Run(context.Background(), []string{"--config", path, "profiles", "path"}, nil, &out, &errors)
	if code == 0 || !strings.Contains(errors.String(), "--config") {
		t.Fatal("Profiles hijacked launch --config")
	}
}

func TestProfilesPathsFollowStateRuntimeAndDefaultConfiguration(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("APPDATA", root)
	t.Setenv("XDG_CONFIG_HOME", root)
	cases := []struct {
		opts  backend.Options
		state string
		want  string
	}{
		{backend.Options{RuntimeDir: root, Namespace: "asd-a"}, "", filepath.Join(root, "asd-a", profiles.FileName)},
		{backend.Options{RuntimeDir: root, Namespace: "asd-b"}, "", filepath.Join(root, "asd-b", profiles.FileName)},
		{backend.Options{RuntimeDir: root, Namespace: "asd-a"}, filepath.Join(root, "explicit-state"), filepath.Join(root, "explicit-state", profiles.FileName)},
	}
	base, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	cases = append(cases, struct {
		opts  backend.Options
		state string
		want  string
	}{backend.Options{}, "", filepath.Join(base, "agent-session-desk", profiles.FileName)})
	for _, tc := range cases {
		settings := withQuickLaunch(ui.Options{}, tc.opts, tc.state, "")
		var out bytes.Buffer
		if err := profilesCommand(context.Background(), []string{"path"}, tc.opts, tc.state, &out); err != nil {
			t.Fatal(err)
		}
		if strings.TrimSpace(out.String()) != tc.want || settings.ProfilesPath != tc.want {
			t.Fatal("path contract differs", out.String(), settings.ProfilesPath, tc.want)
		}
		if _, err := os.Stat(filepath.Dir(tc.want)); !os.IsNotExist(err) && filepath.Dir(tc.want) != root {
			t.Fatal("path probe created directory", err)
		}
	}
}

func TestProfilesMissingDefaultCheckAndCommandShapesDoNotWrite(t *testing.T) {
	state := filepath.Join(t.TempDir(), "missing")
	code, out, errOut := runProfiles(t, state, "check")
	if code != 0 || !strings.Contains(out, `"exists":false`) || !strings.Contains(out, `"schema_version":1`) {
		t.Fatal(code, out, errOut)
	}
	for _, args := range [][]string{{}, {"path", "extra"}, {"unknown"}, {"import"}, {"import", "one", "two"}, {"check", "one", "two"}, {"check", filepath.Join(state, "missing-source.toml")}} {
		code, _, _ := runProfiles(t, state, args...)
		if code == 0 {
			t.Fatal("invalid command accepted", args)
		}
	}
	if _, err := os.Stat(state); !os.IsNotExist(err) {
		t.Fatal("offline check/invalid command created state")
	}
}
