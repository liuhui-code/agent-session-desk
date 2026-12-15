package profiles

import (
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestLibraryMissingAndRoundTripPreserveOrderAndCommands(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profiles.toml")
	got, err := Load(path)
	if err != nil || got.Version != 1 || len(got.Profiles) != 0 {
		t.Fatal(got, err)
	}
	if _, err = os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("read created file")
	}
	want := Library{Version: 1, Profiles: []Profile{{ID: "b", Name: "中文", Dir: `C:\work\项目`, Command: `codex --model "model name"; echo '$x'`}, {ID: "a", Name: "Shell"}}}
	if err = Save(path, want); err != nil {
		t.Fatal(err)
	}
	got, err = Load(path)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatal(got, err)
	}
}
func TestLibraryRejectsInvalidAndDoesNotOverwriteDamagedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profiles.toml")
	for _, raw := range []string{"schema_version=2", "schema_version=1\nUnexpected='PRIVATE_VALUE'", "schema_version=1\n[[profiles]]\nID='x'\nname='x'", "schema_version=1\n[[profiles]]\nid='x'\nname='x'\n[[profiles]]\nid='x'\nname='y'", strings.Repeat("x", 1<<20+1)} {
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); err == nil || strings.Contains(err.Error(), "PRIVATE_VALUE") {
			t.Fatal("invalid or private parse error", err)
		}
		if err := Save(path, Library{Version: 1}); err == nil {
			t.Fatal("damaged file overwritten")
		}
		b, _ := os.ReadFile(path)
		if string(b) != raw {
			t.Fatal("damaged file changed")
		}
	}
}
func TestLibraryValidationBoundsAndLinks(t *testing.T) {
	good := Profile{ID: "good-1", Name: "Name"}
	for _, p := range []Profile{{Name: "No id"}, {ID: "bad.id", Name: "x"}, {ID: "x", Name: "\x1bunsafe"}, {ID: "x", Name: "x", Command: "line\nline"}, {ID: "x", Name: "x", Dir: "dir\x00"}} {
		if Validate(Library{Version: 1, Profiles: []Profile{p}}) == nil {
			t.Fatal("invalid profile accepted")
		}
	}
	lib := Library{Version: 1}
	for i := range 65 {
		p := good
		p.ID = strconv.Itoa(i)
		lib.Profiles = append(lib.Profiles, p)
	}
	if Validate(lib) == nil {
		t.Fatal("profile count grew beyond bound")
	}
	root := t.TempDir()
	target := filepath.Join(root, "target")
	link := filepath.Join(root, "link")
	if err := Save(target, Library{Version: 1, Profiles: []Profile{good}}); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skip(err)
	}
	if _, err := Load(link); err == nil {
		t.Fatal("linked file loaded")
	}
	if err := Save(link, Library{Version: 1}); err == nil {
		t.Fatal("linked destination replaced")
	}
}
