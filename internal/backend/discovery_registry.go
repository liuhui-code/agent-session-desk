package backend

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
)

const maxDiscoveryRegistryEntries = 4096

// The fixed psmux CLI can silently skip unreadable registry entries. Names in
// the private namespace identify candidates only, including at cold startup.
// Commands still validate each exact product record and its pane.
func (b *Backend) discoveryRegistryNames(ctx context.Context) ([]string, error) {
	dir, err := os.Open(b.dataDir)
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	prefix := b.namespace + "__"
	var names []string
	seen := 0
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		entries, err := dir.ReadDir(128)
		seen += len(entries)
		if seen > maxDiscoveryRegistryEntries {
			return nil, errors.New("backend session registry exceeded its entry limit")
		}
		for _, entry := range entries {
			name, hasPrefix := strings.CutPrefix(entry.Name(), prefix)
			name, isPort := strings.CutSuffix(name, ".port")
			if hasPrefix && isPort && namePattern.MatchString(name) {
				names = append(names, name)
			}
		}
		if errors.Is(err, io.EOF) {
			return names, nil
		}
		if err != nil {
			return nil, err
		}
	}
}
