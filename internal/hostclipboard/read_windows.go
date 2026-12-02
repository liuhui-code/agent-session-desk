//go:build windows

package hostclipboard

import (
	"context"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	clipUser         = windows.NewLazySystemDLL("user32.dll")
	clipKernel       = windows.NewLazySystemDLL("kernel32.dll")
	openClipboard    = clipUser.NewProc("OpenClipboard")
	closeClipboard   = clipUser.NewProc("CloseClipboard")
	getClipboardData = clipUser.NewProc("GetClipboardData")
	globalSize       = clipKernel.NewProc("GlobalSize")
	globalLock       = clipKernel.NewProc("GlobalLock")
	globalUnlock     = clipKernel.NewProc("GlobalUnlock")
)

func Reader() func(context.Context) (string, error) { return readText }

func readText(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	// Open/Close are kept on one OS thread. One attempt: no retry loop, polling,
	// new goroutine, clipboard mutation, CF_HDROP or bitmap conversion.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	opened, _, _ := openClipboard.Call(0)
	if opened == 0 {
		return "", ErrUnavailable
	}
	defer closeClipboard.Call()
	handle, _, _ := getClipboardData.Call(13) // CF_UNICODETEXT only
	if handle == 0 {
		return "", ErrUnavailable
	}
	size, _, _ := globalSize.Call(handle)
	if size < 2 {
		return "", ErrUnavailable
	}
	ptr, _, _ := globalLock.Call(handle)
	if ptr == 0 {
		return "", ErrUnavailable
	}
	defer globalUnlock.Call(handle)
	// Bound even hostile shared memory; never dereference outside GlobalSize.
	count := min(size/2, uintptr(MaxBytes+1))
	// Copy through the bounded OS API instead of turning a stored uintptr into
	// a Go pointer. An invalid native range fails without a Go memory dereference.
	units := make([]uint16, int(count))
	var copied uintptr
	if err := windows.ReadProcessMemory(windows.CurrentProcess(), ptr, (*byte)(unsafe.Pointer(&units[0])), count*2, &copied); err != nil || copied != count*2 {
		return "", ErrUnavailable
	}
	text, err := decodeText(units)
	if err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return text, nil
}
