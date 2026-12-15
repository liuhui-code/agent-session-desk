// Package profiles stores named ordinary-terminal startup presets. Loading or
// saving a profile never executes its command or modifies launch.toml.
package profiles

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/BurntSushi/toml"
)

const MaxProfiles = 64
const maxFileBytes = 1 << 20

type Profile struct {
	ID      string `toml:"id"`
	Name    string `toml:"name"`
	Dir     string `toml:"cwd"`
	Command string `toml:"command"`
}
type Library struct {
	Version  int       `toml:"schema_version"`
	Profiles []Profile `toml:"profiles"`
}

func Validate(lib Library) error {
	if lib.Version != 1 || len(lib.Profiles) > MaxProfiles {
		return fmt.Errorf("invalid preset version or count")
	}
	seen := make(map[string]bool, len(lib.Profiles))
	for _, p := range lib.Profiles {
		if len(p.ID) < 1 || len(p.ID) > 64 || seen[p.ID] {
			return fmt.Errorf("preset identity invalid or duplicated")
		}
		for _, c := range p.ID {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
				return fmt.Errorf("preset identity invalid")
			}
		}
		seen[p.ID] = true
		if !utf8.ValidString(p.Name) || strings.TrimSpace(p.Name) == "" || len(p.Name) > 256 {
			return fmt.Errorf("preset name required within 256 bytes")
		}
		for _, c := range p.Name {
			if c < 32 || c >= 127 && c <= 159 {
				return fmt.Errorf("preset name contains controls")
			}
		}
		if !utf8.ValidString(p.Dir) || len(p.Dir) > 32768 || strings.ContainsAny(p.Dir, "\x00\r\n") {
			return fmt.Errorf("preset directory invalid")
		}
		if !utf8.ValidString(p.Command) || len(p.Command) > 65536 || strings.ContainsAny(p.Command, "\x00\r\n") {
			return fmt.Errorf("preset command must be one line within 64 KiB")
		}
	}
	return nil
}

func Load(path string) (Library, error) {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return Library{Version: 1}, nil
	}
	if err != nil {
		return Library{}, fmt.Errorf("preset file unavailable")
	}
	if !info.Mode().IsRegular() || info.Size() > maxFileBytes {
		return Library{}, fmt.Errorf("preset file must be regular and within 1 MiB")
	}
	f, err := os.Open(path)
	if err != nil {
		return Library{}, fmt.Errorf("preset file unavailable")
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxFileBytes+1))
	if err != nil || len(data) > maxFileBytes {
		return Library{}, fmt.Errorf("preset file exceeds read bound")
	}
	var lib Library
	meta, err := toml.Decode(string(data), &lib)
	if err != nil || len(meta.Undecoded()) != 0 {
		return Library{}, fmt.Errorf("invalid preset configuration")
	}
	for _, key := range meta.Keys() {
		valid := len(key) == 1 && (key[0] == "schema_version" || key[0] == "profiles")
		if len(key) == 2 && key[0] == "profiles" {
			switch key[1] {
			case "id", "name", "cwd", "command":
				valid = true
			}
		}
		if !valid {
			return Library{}, fmt.Errorf("unknown preset field")
		}
	}
	return lib, Validate(lib)
}

// Save replaces one private whole document. Callers serialize accepted edits;
// this does not claim a cross-process transactional compare-and-swap.
func Save(path string, lib Library) error {
	if err := Validate(lib); err != nil {
		return err
	}
	if _, err := Load(path); err != nil {
		return err
	}
	var data bytes.Buffer
	if err := toml.NewEncoder(&data).Encode(lib); err != nil {
		return fmt.Errorf("preset encoding failed")
	}
	if data.Len() > maxFileBytes {
		return fmt.Errorf("preset file exceeds 1 MiB")
	}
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
	if _, err = f.Write(data.Bytes()); err == nil {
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
	if _, err = Load(path); err != nil {
		return err
	}
	if err = os.Rename(name, path); err != nil {
		return fmt.Errorf("preset publication failed")
	}
	return nil
}
