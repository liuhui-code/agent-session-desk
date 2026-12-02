//go:build !windows

package hostclipboard

import "context"

// Reader is absent on other platforms; retain their native host/key behavior.
func Reader() func(context.Context) (string, error) { return nil }
