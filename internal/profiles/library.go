// Package profiles stores named ordinary-terminal startup presets. Loading or
// saving a profile never executes its command or modifies launch.toml.
package profiles

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	SchemaVersion = 1
	FileName      = "terminal-profiles.toml"
	MaxProfiles   = 64
	maxFileBytes  = 1 << 20
)

var ErrVersion = errors.New("unsupported Profiles schema_version; supported version is 1; original file preserved")
var ErrChanged = errors.New("Presets changed on disk; reopen before saving")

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
	if lib.Version != SchemaVersion {
		return ErrVersion
	}
	if len(lib.Profiles) > MaxProfiles {
		return fmt.Errorf("preset count exceeds 64")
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
