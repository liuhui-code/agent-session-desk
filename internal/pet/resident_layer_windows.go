//go:build windows

package pet

import (
	"fmt"

	"golang.org/x/sys/windows"
)

const (
	eventSystemForeground = 0x0003
	winEventOutOfContext  = 0
)

var foregroundProcedure = windows.NewCallback(petForegroundEvent)

func (w *nativeWindow) applyLayer(insertAfter, flags uintptr) error {
	if ok, _, err := setWindowPos.Call(w.hwnd, insertAfter, 0, 0, 0, 0, flags); ok == 0 {
		return err
	}
	return nil
}

func (w *nativeWindow) watchForeground() error {
	hook, _, err := setWinEventHook.Call(eventSystemForeground, eventSystemForeground, 0, foregroundProcedure, 0, 0, winEventOutOfContext)
	if hook == 0 {
		return fmt.Errorf("watch pet foreground changes: %w", err)
	}
	w.foregroundHook = hook
	return nil
}

func (w *nativeWindow) unwatchForeground() {
	if hook := w.foregroundHook; hook != 0 {
		w.foregroundHook = 0
		w.repairQueued = false
		unhookWinEvent.Call(hook)
	}
}

// Out-of-context callbacks are delivered on the thread that owns the pet.
// Post one repair to keep window mutation out of the hook, including when
// the native popup menu is running a nested message loop.
func petForegroundEvent(hook, event, hwnd, _, _, _, _ uintptr) uintptr {
	w := activeWindow
	if w != nil && hook == w.foregroundHook && event == eventSystemForeground && hwnd != 0 && hwnd != w.hwnd {
		w.postLayerRepair()
	}
	return 0
}

func (w *nativeWindow) postLayerRepair() {
	w.queueRepair(func() bool {
		posted, _, _ := postMessage.Call(w.hwnd, wmRepairLayer, 0, 0)
		return posted != 0
	})
}
