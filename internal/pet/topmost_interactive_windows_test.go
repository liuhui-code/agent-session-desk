//go:build windows

package pet

import (
	"context"
	"os"
	"runtime"
	"testing"
	"time"
	"unsafe"
)

func TestWindowsResidentPetStaysTopmostWithoutActivation(t *testing.T) {
	if os.Getenv("ASD_NATIVE_PET_INTERACTIVE") != "1" {
		t.Skip("requires explicit interactive Windows desktop")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	first := newFocusTestWindow(t, "ASD foreground A")
	defer destroyWindow.Call(first.hwnd)
	second := newFocusTestWindow(t, "ASD foreground B")
	defer destroyWindow.Call(second.hwnd)
	setFocus, getFocus := user.NewProc("SetFocus"), user.NewProc("GetFocus")
	visible := user.NewProc("IsWindowVisible")
	getWindow := user.NewProc("GetWindow")
	post := func(hwnd uintptr, msg uint32, wp, lp uintptr) {
		t.Helper()
		if ok, _, err := postMessage.Call(hwnd, uintptr(msg), wp, lp); ok == 0 {
			t.Fatalf("post owned pet message: %v", err)
		}
	}
	acquire := func(w focusTestWindow) bool {
		setForeground.Call(w.hwnd)
		if !waitPetDesktop(time.Second, func() bool {
			active, _, _ := getForeground.Call()
			return active == w.hwnd
		}) {
			return false
		}
		setFocus.Call(w.edit)
		focus, _, _ := getFocus.Call()
		return focus == w.edit
	}
	if !acquire(first) {
		t.Skip("Windows denied initial foreground or EDIT focus to the owned fixture")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	done := make(chan error, 1)
	c := NewCompanion(func(Activation) { t.Error("passive window operation requested workbench navigation") })
	c.Publish(knownObservation(nil, true))
	go func() { done <- Run(ctx, Options{Live: c, Style: Cat}) }()
	defer func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(4 * time.Second):
			t.Error("owned pet did not stop")
		}
	}()

	pet := uintptr(0)
	if !waitPetDesktop(4*time.Second, func() bool {
		pet = findResidentTestWindow()
		shown, _, _ := visible.Call(pet)
		return pet != 0 && shown != 0
	}) {
		t.Fatal("visible pet HWND owned by the test process not found")
	}
	var before rect
	getWindowRect.Call(pet, uintptr(unsafe.Pointer(&before)))
	for _, owner := range []focusTestWindow{first, second} {
		const noActivate = 0x0010
		if ok, _, err := setWindowPos.Call(owner.hwnd, ^uintptr(1), uintptr(before.Left), uintptr(before.Top),
			uintptr(before.Right-before.Left), uintptr(before.Bottom-before.Top), noActivate); ok == 0 {
			t.Fatalf("overlap test window with pet: %v", err)
		}
		var overlap rect
		getWindowRect.Call(owner.hwnd, uintptr(unsafe.Pointer(&overlap)))
		style, _, _ := getWindowStyle.Call(owner.hwnd, ^uintptr(19))
		if style&8 != 0 || overlap.Left >= before.Right || overlap.Right <= before.Left ||
			overlap.Top >= before.Bottom || overlap.Bottom <= before.Top {
			t.Fatal("ordinary test window does not overlap the pet")
		}
	}
	assertForeground := func(owner focusTestWindow) {
		t.Helper()
		foreground, _, _ := getForeground.Call()
		focus, _, _ := getFocus.Call()
		if foreground != owner.hwnd || focus != owner.edit {
			t.Fatal("passive pet operation changed foreground window or keyboard focus")
		}
	}
	assertRaised := func(owner focusTestWindow) {
		t.Helper()
		if !waitPetDesktop(2*time.Second, func() bool {
			assertForeground(owner)
			style, _, _ := getWindowStyle.Call(pet, ^uintptr(19))
			shown, _, _ := visible.Call(pet)
			if shown == 0 || style&0x08000008 != 0x08000008 { // NOACTIVATE | TOPMOST
				return false
			}
			// Check actual Z-order as well as the style bit. Only the two
			// overlapping test windows are treated as occlusion references.
			found := 0
			for hwnd, hops := pet, 0; hwnd != 0 && hops < 512; hops++ {
				hwnd, _, _ = getWindow.Call(hwnd, 2) // GW_HWNDNEXT
				if hwnd == first.hwnd || hwnd == second.hwnd {
					found++
				}
				if found == 2 {
					return true
				}
			}
			return false
		}) {
			t.Fatal("visible pet did not stay above both overlapping windows")
		}
		// Let queued foreground events run after the initial observation.
		waitPetDesktop(120*time.Millisecond, func() bool {
			assertForeground(owner)
			return false
		})
	}
	demote := func() {
		t.Helper()
		if ok, _, err := setWindowPos.Call(pet, ^uintptr(1), 0, 0, 0, 0, 0x0013); ok == 0 {
			t.Fatalf("demote owned pet for regression: %v", err)
		}
	}

	assertRaised(first)
	demote()
	assertRaised(first) // No foreground switch is needed to repair an explicit demotion.
	for _, owner := range []focusTestWindow{second, first, second} {
		if !acquire(owner) {
			t.Fatal("could not switch between owned foreground fixtures")
		}
		assertRaised(owner)
	}
	post(pet, wmCommand, 5, 0)
	if !waitPetDesktop(time.Second, func() bool {
		shown, _, _ := visible.Call(pet)
		return shown == 0
	}) {
		t.Fatal("pet did not hide")
	}
	demote()
	if !acquire(first) {
		t.Fatal("could not switch applications while the pet is hidden")
	}
	end := time.Now().Add(180 * time.Millisecond)
	if waitPetDesktop(time.Until(end), func() bool {
		assertForeground(first)
		shown, _, _ := visible.Call(pet)
		return shown != 0
	}) {
		t.Fatal("foreground switch revealed the hidden pet")
	}
	style, _, _ := getWindowStyle.Call(pet, ^uintptr(19))
	if style&8 != 0 {
		t.Fatal("passive switch promoted an intentionally hidden and demoted pet")
	}
	post(pet, wmTray, 0, uintptr(wmLeftUp))
	assertRaised(first)
	var after rect
	getWindowRect.Call(pet, uintptr(unsafe.Pointer(&after)))
	if after != before {
		t.Fatal("pet moved during layer repair or tray restore")
	}
	t.Log("topmost startup, forced demotion recovery, three foreground switches, hidden switch, and tray restore kept the owned EDIT focused")
}

type focusTestWindow struct{ hwnd, edit uintptr }

func newFocusTestWindow(t *testing.T, title string) focusTestWindow {
	t.Helper()
	instance, _, _ := getModule.Call(0)
	window, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(utf16("STATIC"))), uintptr(unsafe.Pointer(utf16(title))),
		0x10cf0000, 40, 40, 400, 240, 0, 0, instance, 0) // WS_VISIBLE | WS_OVERLAPPEDWINDOW
	if window == 0 {
		t.Fatalf("create owned test window: %v", err)
	}
	edit, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(utf16("EDIT"))), 0,
		0x50010000, 0, 0, 80, 28, window, 0, instance, 0) // WS_CHILD | WS_VISIBLE | WS_TABSTOP
	if edit == 0 {
		destroyWindow.Call(window)
		t.Fatalf("create owned keyboard focus control: %v", err)
	}
	return focusTestWindow{hwnd: window, edit: edit}
}

func findResidentTestWindow() uintptr {
	find := user.NewProc("FindWindowExW")
	class := utf16("ASD.Pet.Demo")
	for after, hops := uintptr(0), 0; hops < 512; hops++ {
		hwnd, _, _ := find.Call(0, after, uintptr(unsafe.Pointer(class)), 0)
		if hwnd == 0 {
			return 0
		}
		var pid uint32
		windowPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if pid == uint32(os.Getpid()) {
			return hwnd
		}
		after = hwnd
	}
	return 0
}

func waitPetDesktop(timeout time.Duration, check func() bool) bool {
	peek := user.NewProc("PeekMessageW")
	for until := time.Now().Add(timeout); time.Now().Before(until); {
		for range 64 {
			var msg message
			if found, _, _ := peek.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 1); found == 0 {
				break
			}
			translateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			dispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
		}
		if check() {
			return true
		}
		time.Sleep(15 * time.Millisecond)
	}
	return false
}
