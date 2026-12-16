package profiles

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestReviewedSaveNoOpPreservesOriginalTextAndRejectsStaleOrInvalid(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	raw := []byte("# editable comment\nschema_version=1\n[[profiles]]\nid='a'\nname='Original'\ncwd=''\ncommand=''\n")
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	before, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = SaveReviewed(path, before, before); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if !bytes.Equal(got, raw) {
		t.Fatal("unchanged save rewrote original")
	}
	external := Library{Version: 1, Profiles: []Profile{{ID: "a", Name: "External"}}}
	if err = Save(path, external); err != nil {
		t.Fatal(err)
	}
	externalBytes, _ := os.ReadFile(path)
	if err = SaveReviewed(path, before, before); !errors.Is(err, ErrChanged) {
		t.Fatal("stale UI review accepted", err)
	}
	got, _ = os.ReadFile(path)
	if !bytes.Equal(got, externalBytes) {
		t.Fatal("stale review overwrote file")
	}
	invalid := []byte("schema_version=9\n# keep future file\n")
	if err = os.WriteFile(path, invalid, 0600); err != nil {
		t.Fatal(err)
	}
	if err = SaveReviewed(path, external, before); !errors.Is(err, ErrVersion) {
		t.Fatal("unsupported target overwritten", err)
	}
	got, _ = os.ReadFile(path)
	if !bytes.Equal(got, invalid) {
		t.Fatal("invalid original changed")
	}
}

func TestReviewedSaveEmptyLibraryThenAppend(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	before := Library{Version: 1}
	if err := Save(path, before); err != nil {
		t.Fatal(err)
	}
	next := Library{Version: 1, Profiles: []Profile{{ID: "new", Name: "New"}}}
	if err := SaveReviewed(path, before, next); err != nil {
		t.Fatal("empty-library round trip rejected own UI state", err)
	}
	got, err := Load(path)
	if err != nil || !reflect.DeepEqual(got, next) {
		t.Fatal(got, err)
	}
}

func TestPublisherRejectsConcurrentDestinationAndLeavesNoTemporaryFile(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, FileName)
	original := []byte("schema_version=1\n# another writer\n")
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	if err := publishDocument(path, []byte("schema_version=1\n"), nil, true); !errors.Is(err, ErrChanged) {
		t.Fatal("concurrent target replaced", err)
	}
	got, _ := os.ReadFile(path)
	if !bytes.Equal(got, original) {
		t.Fatal("concurrent target changed")
	}
	files, err := filepath.Glob(filepath.Join(root, ".terminal-profiles-*.tmp"))
	if err != nil || len(files) != 0 {
		t.Fatal("temporary files leaked", files, err)
	}
}

func TestLibraryTypesDefaultsWindowsEscapesAndUTF8(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	raw := []byte("schema_version=1\n[[profiles]]\nid='default'\nname='Shell'\n[[profiles]]\nid='quoted'\nname='中文'\ncwd='C:\\工作区\\project'\ncommand=\"Write-Output 'single \\\"double\\\"'; & \\\"C:\\\\Program Files\\\\Tool\\\\tool.exe\\\" --flag\"\n")
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	lib, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if lib.Profiles[0].Dir != "" || lib.Profiles[0].Command != "" || lib.Profiles[1].Dir != `C:\工作区\project` || lib.Profiles[1].Command != `Write-Output 'single "double"'; & "C:\Program Files\Tool\tool.exe" --flag` {
		t.Fatal("defaults or escaping changed", lib)
	}
	if err := Save(path, lib); err != nil {
		t.Fatal(err)
	}
	got, _ := Load(path)
	if !reflect.DeepEqual(got, lib) {
		t.Fatal("escaping not round-tripped", got)
	}
	for _, invalid := range [][]byte{[]byte("schema_version=1\n[[profiles]]\nid='x'\nname='X'\ncwd=3"), []byte{0xff, 0xfe, 's', 0}} {
		os.WriteFile(path, invalid, 0600)
		if _, err := Load(path); err == nil {
			t.Fatal("invalid type/UTF-16 accepted")
		}
		if err := Save(path, lib); err == nil {
			t.Fatal("invalid type/encoding overwritten")
		}
	}
}
