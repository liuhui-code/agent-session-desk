package profiles

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

type ImportResult struct {
	Imported, Skipped int
	Created           bool
}

func Import(destination, source string) (ImportResult, error) {
	incoming, raw, err := readDocument(source)
	if err != nil {
		return ImportResult{}, fmt.Errorf("profile import source: %w", err)
	}
	if raw == nil {
		return ImportResult{}, fmt.Errorf("profile import source not found; nothing imported")
	}
	current, previous, err := readDocument(destination)
	if err != nil {
		return ImportResult{}, fmt.Errorf("profile import destination: %w", err)
	}
	next := Library{Version: SchemaVersion, Profiles: append([]Profile(nil), current.Profiles...)}
	byID := make(map[string]Profile, len(current.Profiles))
	for _, p := range current.Profiles {
		byID[p.ID] = p
	}
	result := ImportResult{}
	for _, p := range incoming.Profiles {
		if existing, found := byID[p.ID]; found {
			if existing != p {
				return ImportResult{}, fmt.Errorf("preset identity conflict; nothing imported; edit the canonical file or use a new id")
			}
			result.Skipped++
			continue
		}
		if !portableCwd(p.Dir, source, destination) {
			return ImportResult{}, fmt.Errorf("relative cwd cannot move across configuration directories; use an absolute cwd in a migration copy")
		}
		next.Profiles = append(next.Profiles, p)
		result.Imported++
	}
	if err = Validate(next); err != nil {
		return ImportResult{}, err
	}
	if previous == nil {
		// A new destination is a byte-for-byte copy, including comments. The
		// source remains the user's recovery copy; no delete/rename is attempted.
		if err = publishDocument(destination, raw, nil, true); err != nil {
			return ImportResult{}, err
		}
		result.Created = true
	} else if result.Imported > 0 {
		if err = SaveReviewed(destination, current, next); err != nil {
			return ImportResult{}, err
		}
	}
	return result, nil
}

func portableCwd(dir, source, destination string) bool {
	if dir == "" || filepath.IsAbs(dir) || dir == "~" || strings.HasPrefix(dir, "~/") || runtime.GOOS == "windows" && strings.HasPrefix(dir, `~\`) {
		return true
	}
	a, e1 := filepath.Abs(filepath.Dir(source))
	b, e2 := filepath.Abs(filepath.Dir(destination))
	if e1 != nil || e2 != nil {
		return false
	}
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}
