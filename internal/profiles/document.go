package profiles

import (
	"fmt"
	"io"
	"os"
	"unicode/utf8"

	"github.com/BurntSushi/toml"
)

func Load(path string) (Library, error) {
	lib, _, err := readDocument(path)
	return lib, err
}

// A nil byte slice denotes absence, never an invalid/empty file. Callers must
// not treat a parse failure as an empty library or a migration opportunity.
func readDocument(path string) (Library, []byte, error) {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return Library{Version: SchemaVersion}, nil, nil
	}
	if err != nil {
		return Library{}, nil, fmt.Errorf("preset file unavailable")
	}
	if !info.Mode().IsRegular() || info.Size() > maxFileBytes {
		return Library{}, nil, fmt.Errorf("preset file must be regular and within 1 MiB")
	}
	f, err := os.Open(path)
	if err != nil {
		return Library{}, nil, fmt.Errorf("preset file unavailable")
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return Library{}, nil, fmt.Errorf("preset file changed while opening")
	}
	data, err := io.ReadAll(io.LimitReader(f, maxFileBytes+1))
	if err != nil || len(data) > maxFileBytes {
		return Library{}, nil, fmt.Errorf("preset file exceeds read bound")
	}
	if !utf8.Valid(data) {
		return Library{}, nil, fmt.Errorf("preset configuration must be UTF-8")
	}
	var lib Library
	meta, err := toml.Decode(string(data), &lib)
	if err != nil || len(meta.Undecoded()) != 0 {
		return Library{}, nil, fmt.Errorf("invalid preset configuration")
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
			return Library{}, nil, fmt.Errorf("unknown preset field")
		}
	}
	if err := Validate(lib); err != nil {
		return Library{}, nil, err
	}
	return lib, data, nil
}
