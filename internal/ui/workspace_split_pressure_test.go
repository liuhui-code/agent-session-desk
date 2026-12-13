package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestWorkspaceRepeatedLargeDragsDeliverFinalTerminalSize(t *testing.T) {
	service := newStopFixture()
	h := newWorkspaceHarness(t, service)
	h.until(func() bool { return h.m.workspace.conn != nil && h.m.workspace.pending == 0 })
	service.mu.Lock()
	stream := service.streams["first"]
	service.mu.Unlock()
	gate := make(chan struct{})
	stream.mu.Lock()
	stream.gate = gate
	stream.mu.Unlock()
	released := false
	defer func() {
		if !released {
			close(gate)
		}
	}()
	g := h.m.workspaceGeometry()
	h.send(tea.MouseClickMsg{X: g.bodyX + g.left, Y: g.y + 2, Button: tea.MouseLeft})
	for i := 0; i < 200; i++ {
		x := g.bodyX + g.bodyWidth
		if i%2 == 1 {
			x = g.bodyX
		}
		h.send(tea.MouseMotionMsg{X: x, Y: g.y + 2, Button: tea.MouseLeft})
	}
	h.send(tea.MouseMotionMsg{X: g.bodyX + 20, Y: g.y + 2, Button: tea.MouseLeft})
	h.send(tea.MouseReleaseMsg{X: g.bodyX + 20, Y: g.y + 2, Button: tea.MouseLeft})
	final := h.m.workspaceGeometry()
	close(gate)
	released = true
	h.until(func() bool { return h.m.workspace.pending == 0 })
	stream.mu.Lock()
	defer stream.mu.Unlock()
	last := ""
	for _, write := range stream.writes {
		if strings.HasPrefix(write, "size:") {
			last = write
		}
	}
	want := fmt.Sprintf("size:%d,%d", final.width, final.height)
	if last != want {
		t.Fatalf("large drag left real terminal at %s; visible content requires %s", last, want)
	}
}

func TestWorkspaceResizeCoalescingPreservesInputBarrier(t *testing.T) {
	service := newStopFixture()
	h := newWorkspaceHarness(t, service)
	h.until(func() bool { return h.m.workspace.conn != nil && h.m.workspace.pending == 0 })
	service.mu.Lock()
	stream := service.streams["first"]
	service.mu.Unlock()
	gate := make(chan struct{})
	stream.mu.Lock()
	stream.gate = gate
	stream.mu.Unlock()
	released := false
	defer func() {
		if !released {
			close(gate)
		}
	}()
	for _, width := range []int{90, 80} {
		h.send(tea.WindowSizeMsg{Width: width, Height: 32})
	}
	before := h.m.workspaceGeometry()
	h.send(tea.KeyPressMsg{Code: 'b', Text: "barrier"})
	for _, width := range []int{140, 160} {
		h.send(tea.WindowSizeMsg{Width: width, Height: 32})
	}
	after := h.m.workspaceGeometry()
	close(gate)
	released = true
	h.until(func() bool { return h.m.workspace.pending == 0 })
	stream.mu.Lock()
	defer stream.mu.Unlock()
	last := ""
	seen := false
	for _, write := range stream.writes {
		if strings.HasPrefix(write, "size:") {
			last = write
		}
		if write == "text:barrier" {
			if seen || last != fmt.Sprintf("size:%d,%d", before.width, before.height) {
				t.Fatalf("text crossed resize boundary: %v", stream.writes)
			}
			seen = true
		}
	}
	if !seen || last != fmt.Sprintf("size:%d,%d", after.width, after.height) {
		t.Fatalf("final size or original input lost: %v", stream.writes)
	}
}
