package cli

import (
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/hostfont"
	"os"
	"path/filepath"
	"runtime"
)

func workbenchFontZoom() func(context.Context, int) error {
	if runtime.GOOS != "windows" {
		return nil
	}
	executable, e := os.Executable()
	if e != nil {
		return nil
	}
	root := filepath.Dir(executable)
	host, e := localTerminalHost(root)
	if e != nil || host.Path == "" || host.Profile == "" {
		return nil
	}
	relative, e := filepath.Rel(root, host.Path)
	if e != nil || !filepath.IsLocal(relative) {
		return nil
	}
	dir := filepath.Dir(host.Path)
	return func(ctx context.Context, delta int) error { return hostfont.Adjust(ctx, dir, host.Profile, delta) }
}
