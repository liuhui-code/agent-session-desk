package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/liuhui-code/agent-session-desk/internal/backend"
	"github.com/liuhui-code/agent-session-desk/internal/profiles"
)

// Workbench and offline commands resolve the same metadata-adjacent document.
func profilesPathForMetadata(metadata string) (string, error) {
	return filepath.Abs(filepath.Join(filepath.Dir(metadata), profiles.FileName))
}

func profilesCommand(ctx context.Context, args []string, opts backend.Options, stateDir string, out io.Writer) error {
	usage := fmt.Errorf("usage: asd [global options] profiles path | check [FILE] | import FILE")
	if len(args) < 1 {
		return usage
	}
	switch args[0] {
	case "path":
		if len(args) != 1 {
			return usage
		}
	case "check":
		if len(args) > 2 {
			return usage
		}
	case "import":
		if len(args) != 2 {
			return usage
		}
	default:
		return usage
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	metadata, _, err := metadataPath(opts, stateDir)
	if err != nil {
		return err
	}
	path, err := profilesPathForMetadata(metadata)
	if err != nil {
		return err
	}
	switch args[0] {
	case "path":
		_, err = fmt.Fprintln(out, path)
		return err
	case "check":
		if len(args) == 2 {
			path, err = filepath.Abs(args[1])
			if err != nil {
				return err
			}
		}
		lib, err := profiles.Load(path)
		if err != nil {
			return err
		}
		_, err = os.Lstat(path)
		exists := err == nil
		if err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("preset file unavailable")
		}
		if !exists && len(args) == 2 {
			return fmt.Errorf("preset check file not found")
		}
		return json.NewEncoder(out).Encode(struct {
			Path    string `json:"path"`
			Version int    `json:"schema_version"`
			Count   int    `json:"profiles"`
			Exists  bool   `json:"exists"`
		}{path, lib.Version, len(lib.Profiles), exists})
	case "import":
		result, err := profiles.Import(path, args[1])
		if err != nil {
			return err
		}
		return json.NewEncoder(out).Encode(struct {
			Path     string `json:"path"`
			Version  int    `json:"schema_version"`
			Imported int    `json:"imported"`
			Skipped  int    `json:"skipped"`
			Created  bool   `json:"created"`
		}{path, profiles.SchemaVersion, result.Imported, result.Skipped, result.Created})
	}
	return usage
}
