package profiles

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"

	"github.com/BurntSushi/toml"
)

// Save uses the same private whole-document publisher as reviewed UI edits.
func Save(path string, lib Library) error { return saveReviewed(path, nil, lib) }

// SaveReviewed rejects a changed observed library and rechecks bytes immediately
// before publication. This is optimistic review, not a cross-process SQL CAS.
func SaveReviewed(path string, before, next Library) error { return saveReviewed(path, &before, next) }

func saveReviewed(path string, expected *Library, next Library) error {
	if err := Validate(next); err != nil {
		return err
	}
	current, raw, err := readDocument(path)
	if err != nil {
		return err
	}
	if expected != nil && !reflect.DeepEqual(current, *expected) {
		return ErrChanged
	}
	if raw != nil && reflect.DeepEqual(current, next) {
		return nil
	}
	var encoded bytes.Buffer
	if err := toml.NewEncoder(&encoded).Encode(next); err != nil {
		return fmt.Errorf("preset encoding failed")
	}
	if encoded.Len() > maxFileBytes {
		return fmt.Errorf("preset file exceeds 1 MiB")
	}
	return publishDocument(path, encoded.Bytes(), raw, false)
}

// exclusive is used only when importing into a missing destination: publish a
// fully validated file without ever replacing a concurrently created target.
func publishDocument(path string, data, reviewed []byte, exclusive bool) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("preset directory unavailable")
	}
	f, err := os.CreateTemp(dir, ".terminal-profiles-*.tmp")
	if err != nil {
		return fmt.Errorf("preset temporary file unavailable")
	}
	name := f.Name()
	defer os.Remove(name)
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("preset write failed")
	}
	if _, err = Load(name); err != nil {
		return err
	}
	_, current, err := readDocument(path)
	if err != nil {
		return err
	}
	if !bytes.Equal(current, reviewed) {
		return ErrChanged
	}
	if exclusive {
		if err = os.Link(name, path); err != nil {
			return fmt.Errorf("preset migration could not publish without replacement; original files preserved")
		}
		return nil
	}
	if err = os.Rename(name, path); err != nil {
		return fmt.Errorf("preset publication failed")
	}
	return nil
}
