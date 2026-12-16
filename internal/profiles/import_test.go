package profiles

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func TestImportPreservesSourceBytesIdentityOrderAndRepeatsWithoutWriting(t *testing.T) {
	root := t.TempDir()
	source, dest := filepath.Join(root, "old.toml"), filepath.Join(root, "new", "terminal-profiles.toml")
	raw := []byte("# original comment\nschema_version = 1\n\n[[profiles]]\nid='b'\nname='中文'\ncommand=\"Write-Output 'single \\\"double\\\"'\"\n\n[[profiles]]\nid='a'\nname='Shell'\n")
	if err := os.WriteFile(source, raw, 0600); err != nil {
		t.Fatal(err)
	}
	want, err := Load(source)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		got, err := Import(dest, source)
		if err != nil || i == 0 && got.Imported != 2 || i == 1 && (got.Imported != 0 || got.Skipped != 2) {
			t.Fatal(got, err)
		}
		lib, err := Load(dest)
		if err != nil || !reflect.DeepEqual(lib, want) {
			t.Fatal("changed fields/identity/order", lib, err)
		}
		for _, path := range []string{source, dest} {
			data, _ := os.ReadFile(path)
			if !bytes.Equal(data, raw) {
				t.Fatal("copy/repeat rewrote original bytes", path)
			}
		}
	}
}

func TestImportMergesInOrderSkipsByIdentityAndNeverPartiallyImports(t *testing.T) {
	root := t.TempDir()
	dest, source := filepath.Join(root, "profiles.toml"), filepath.Join(root, "old.toml")
	base := Library{Version: 1, Profiles: []Profile{{ID: "old", Name: "Existing"}, {ID: "shared", Name: "Shared"}}}
	input := Library{Version: 1, Profiles: []Profile{{ID: "b", Name: "Same title"}, {ID: "shared", Name: "Shared"}, {ID: "a", Name: "Same title"}}}
	if err := Save(dest, base); err != nil {
		t.Fatal(err)
	}
	if err := Save(source, input); err != nil {
		t.Fatal(err)
	}
	beforeSource, _ := os.ReadFile(source)
	result, err := Import(dest, source)
	if err != nil || result.Imported != 2 || result.Skipped != 1 {
		t.Fatal(result, err)
	}
	want := Library{Version: 1, Profiles: append(append([]Profile(nil), base.Profiles...), input.Profiles[0], input.Profiles[2])}
	got, err := Load(dest)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatal(got, err)
	}
	before, _ := os.ReadFile(dest)
	result, err = Import(dest, source)
	after, _ := os.ReadFile(dest)
	if err != nil || result.Imported != 0 || result.Skipped != 3 || !bytes.Equal(before, after) {
		t.Fatal("repeat rewrote/duplicated", result, err)
	}
	input.Profiles = []Profile{{ID: "new", Name: "Do not partially append"}, {ID: "shared", Name: "Conflicting change"}}
	if err := Save(source, input); err != nil {
		t.Fatal(err)
	}
	if _, err = Import(dest, source); err == nil {
		t.Fatal("identity conflict accepted")
	}
	after, _ = os.ReadFile(dest)
	if !bytes.Equal(before, after) {
		t.Fatal("partial import after conflict")
	}
	// The initial source was preserved by the successful import as well.
	check := filepath.Join(root, "source-copy.toml")
	if err := os.WriteFile(check, beforeSource, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = Import(dest, check); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(check)
	if !bytes.Equal(data, beforeSource) {
		t.Fatal("source overwritten")
	}
}

func TestImportRejectsInvalidSourceOrDestinationAndPreservesOriginals(t *testing.T) {
	for _, invalid := range []string{"schema_version=2\n# preserve", "schema_version='1'", "schema_version=1\nPRIVATE='secret-source-value'", "schema_version=1\n[[profiles]]\nid='x'\nname=3", "schema_version=1\n[[profiles]]\nid='x'\nname='X'\n[[profiles]]\nid='x'\nname='Duplicate'", "\xffbad", "schema_version=1\nprofiles='bad'"} {
		for _, badTarget := range []bool{false, true} {
			t.Run(fmt.Sprint(badTarget, invalid[:min(18, len(invalid))]), func(t *testing.T) {
				root := t.TempDir()
				source, dest := filepath.Join(root, "old.toml"), filepath.Join(root, "profiles.toml")
				valid := []byte("schema_version=1\n[[profiles]]\nid='x'\nname='X'\n")
				sourceRaw, targetRaw := []byte(invalid), valid
				if badTarget {
					sourceRaw, targetRaw = valid, []byte(invalid)
				}
				os.WriteFile(source, sourceRaw, 0600)
				os.WriteFile(dest, targetRaw, 0600)
				if _, err := Import(dest, source); err == nil || strings.Contains(err.Error(), "secret-source-value") {
					t.Fatal("invalid accepted or echoed", err)
				}
				for p, want := range map[string][]byte{source: sourceRaw, dest: targetRaw} {
					got, _ := os.ReadFile(p)
					if !bytes.Equal(got, want) {
						t.Fatal("original changed", p)
					}
				}
				if !badTarget {
					missing := filepath.Join(root, "not-created", "profiles.toml")
					if _, err := Import(missing, source); err == nil {
						t.Fatal("invalid source imported into new file")
					}
					if _, err := os.Stat(filepath.Dir(missing)); !os.IsNotExist(err) {
						t.Fatal("invalid source created destination directory")
					}
				}
			})
		}
	}
}

func TestImportRelativeCwdCannotSilentlyChangeBase(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "old.toml")
	for _, cwd := range []string{"relative-project", filepath.Join(".", "中文"), "", "~", "~/project", filepath.Join(root, "absolute-project")} {
		lib := Library{Version: 1, Profiles: []Profile{{ID: "x", Name: "X", Dir: cwd}}}
		if err := Save(source, lib); err != nil {
			t.Fatal(err)
		}
		cross := filepath.Join(t.TempDir(), "profiles.toml")
		_, err := Import(cross, source)
		if cwd == "relative-project" || cwd == filepath.Join(".", "中文") {
			if err == nil {
				t.Fatal("relative cwd changed meaning")
			}
			if _, err := os.Stat(cross); !os.IsNotExist(err) {
				t.Fatal("failed relative move created file")
			}
		} else if err != nil {
			t.Fatal(cwd, err)
		}
	}
	// Same directory and already canonical source need no path transformation.
	lib := Library{Version: 1, Profiles: []Profile{{ID: "x", Name: "X", Dir: "relative-project"}}}
	if err := Save(source, lib); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(root, "profiles.toml")
	if _, err := Import(dest, source); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(dest)
	result, err := Import(dest, dest)
	after, _ := os.ReadFile(dest)
	if err != nil || result.Imported != 0 || result.Skipped != 1 || !bytes.Equal(before, after) {
		t.Fatal("canonical migration not a no-op", result, err)
	}
}

func TestImportCountBoundAndMissingSourceDoNotWrite(t *testing.T) {
	root := t.TempDir()
	source, dest := filepath.Join(root, "old.toml"), filepath.Join(root, "profiles.toml")
	lib := Library{Version: 1}
	for i := 0; i < MaxProfiles; i++ {
		lib.Profiles = append(lib.Profiles, Profile{ID: fmt.Sprint(i), Name: "Preset"})
	}
	if err := Save(source, lib); err != nil {
		t.Fatal(err)
	}
	if err := Save(dest, Library{Version: 1, Profiles: []Profile{{ID: "extra", Name: "Keep"}}}); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(dest)
	if _, err := Import(dest, source); err == nil {
		t.Fatal("unbounded import")
	}
	if _, err := Import(dest, filepath.Join(root, "missing")); err == nil {
		t.Fatal("missing source treated as empty")
	}
	after, _ := os.ReadFile(dest)
	if !bytes.Equal(before, after) {
		t.Fatal("failed import changed target")
	}
}

func TestConcurrentImportIntoMissingDestinationNeverLosesSuccessfulEntries(t *testing.T) {
	root := t.TempDir()
	dest := filepath.Join(root, "profiles.toml")
	sources := []string{filepath.Join(root, "a.toml"), filepath.Join(root, "b.toml")}
	for i, p := range sources {
		if err := Save(p, Library{Version: 1, Profiles: []Profile{{ID: fmt.Sprint(i), Name: "Concurrent"}}}); err != nil {
			t.Fatal(err)
		}
	}
	start := make(chan struct{})
	results := make([]error, len(sources))
	var wg sync.WaitGroup
	for i, source := range sources {
		wg.Add(1)
		go func(i int, source string) { defer wg.Done(); <-start; _, results[i] = Import(dest, source) }(i, source)
	}
	close(start)
	wg.Wait()
	lib, err := Load(dest)
	if err != nil || len(lib.Profiles) < 1 {
		t.Fatal("no complete publication", lib, err)
	}
	present := map[string]bool{}
	for _, p := range lib.Profiles {
		present[p.ID] = true
	}
	for i, err := range results {
		if err == nil && !present[fmt.Sprint(i)] {
			t.Fatal("successful import lost", i)
		}
	}
}
