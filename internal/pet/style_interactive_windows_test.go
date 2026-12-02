//go:build windows

package pet

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
	"unsafe"
)

func TestWindowsPetCharacterCommandsKeepWindowAndLiveIdleState(t *testing.T) {
	if os.Getenv("ASD_NATIVE_PET_INTERACTIVE") != "1" {
		t.Skip("explicit interactive desktop required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	report := filepath.Join(t.TempDir(), "style.json")
	c := NewCompanion(func(Activation) {})
	c.Publish(knownObservation(nil, true))
	done := make(chan error, 1)
	go func() { done <- Run(ctx, Options{Live: c, Style: Cat, Report: report}) }()
	stopped := false
	defer func() {
		cancel()
		if !stopped {
			if err := <-done; err != nil {
				t.Error(err)
			}
		}
	}()
	find := user.NewProc("FindWindowExW")
	visible := user.NewProc("IsWindowVisible")
	send := user.NewProc("SendMessageW")
	var hwnd uintptr
	until := time.Now().Add(5 * time.Second)
	for hwnd == 0 && time.Now().Before(until) {
		for after := uintptr(0); ; {
			h, _, _ := find.Call(0, after, uintptr(unsafe.Pointer(utf16("ASD.Pet.Demo"))), 0)
			if h == 0 {
				break
			}
			var pid uint32
			windowPID.Call(h, uintptr(unsafe.Pointer(&pid)))
			if pid == uint32(os.Getpid()) {
				if shown, _, _ := visible.Call(h); shown != 0 {
					hwnd = h
					break
				}
			}
			after = h
		}
		if hwnd == 0 {
			time.Sleep(20 * time.Millisecond)
		}
	}
	if hwnd == 0 {
		t.Fatal("original native pet window missing")
	}
	before := rect{}
	getWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&before)))
	for _, command := range []uintptr{9, 5, 8, 9, 5} {
		send.Call(hwnd, wmCommand, command, 0)
	}
	after := rect{}
	getWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&after)))
	if before != after {
		t.Fatal("character selection moved original window")
	}
	cancel()
	err := <-done
	stopped = true
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(report)
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Style  Style `json:"style"`
		State  Kind  `json:"state"`
		Paints int   `json:"paints"`
		Demo   bool  `json:"demo"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	if result.Style != Anya || result.State != Idle || result.Demo || result.Paints < 3 {
		t.Fatalf("native character commands altered live reminder: %+v", result)
	}
}
