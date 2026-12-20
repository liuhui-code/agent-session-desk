package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type markdownService interface {
	ResolveMarkdown(context.Context, session.Session, string) (string, error)
}
type documentOpen struct {
	generation uint64
	target     session.Session
	ctx        context.Context
	cancel     context.CancelFunc
	copyMode   bool
	offset     uint64
	frame      terminal.FrameIdentity
}
type documentResolved struct {
	operation *documentOpen
	path      string
	err       error
}
type documentOpened struct {
	operation *documentOpen
	err       error
}

func (m *Model) startDocumentClick(msg tea.MouseClickMsg) (tea.Cmd, bool) {
	w := m.workspace
	if msg.Button != tea.MouseLeft || !documentCtrl(msg.Mod) {
		return nil, false
	}
	hit, ok := m.workspaceDocumentAt(msg.X, msg.Y)
	if !ok {
		return nil, false
	}
	w.documentPointer = true
	if hit.ref == "" {
		m.status = "Could not open Markdown: invalid explicit link metadata"
		return nil, true
	}
	if w.document != nil {
		m.status = "Markdown open already in progress"
		return nil, true
	}
	service, ok := m.service.(markdownService)
	if !ok || m.openDocument == nil {
		m.status = "External Markdown opening unavailable"
		return nil, true
	}
	op := w.newDocumentOpen()
	w.document = op
	m.status = "Opening Markdown…"
	return resolveDocument(service, op, hit.ref), true
}

func documentCtrl(mod tea.KeyMod) bool {
	locks := tea.ModCapsLock | tea.ModNumLock | tea.ModScrollLock
	return mod & ^locks == tea.ModCtrl
}

func (w *workspaceState) newDocumentOpen() *documentOpen {
	ctx, cancel := context.WithTimeout(w.ctx, 5*time.Second)
	op := &documentOpen{generation: w.generation, target: w.tabs[w.active].session, ctx: ctx, cancel: cancel, copyMode: w.screen.CopyMode, offset: w.screen.ScrollbackOffset}
	op.frame, _ = w.screen.FrameIdentity()
	return op
}

func resolveDocument(service markdownService, op *documentOpen, ref string) tea.Cmd {
	// Do not pin a borrowed typed frame via a small link.
	ref = strings.Clone(ref)
	return func() tea.Msg {
		path, err := service.ResolveMarkdown(op.ctx, op.target, ref)
		return documentResolved{op, path, err}
	}
}

func (w *workspaceState) documentTargetCurrent(op *documentOpen) bool {
	return op.generation == w.generation && w.conn != nil && w.err == nil && w.transition == workspaceIdle && w.active >= 0 && w.active < len(w.tabs) &&
		sameStopTarget(w.tabs[w.active].session, op.target) && op.copyMode == w.screen.CopyMode && op.offset == w.screen.ScrollbackOffset &&
		terminal.FrameSynchronized(w.conn, w.screen) && documentFrameEpochMatches(op.frame, w.screen)
}
func (m *Model) documentEvent(msg tea.Msg) (tea.Cmd, bool) {
	w := m.workspace
	switch v := msg.(type) {
	case documentHoverResolved:
		return m.finishDocumentHover(v), true
	case tea.MouseReleaseMsg:
		if w.documentPointer && (v.Button == tea.MouseLeft || v.Button == tea.MouseNone) {
			w.documentPointer = false
			return nil, true
		}
	case tea.MouseMotionMsg:
		if w.documentPointer {
			return nil, true
		}
	case documentResolved:
		op := v.operation
		if op == nil || w.document != op {
			return nil, true
		}
		if v.err == nil && !w.documentTargetCurrent(op) {
			v.err = fmt.Errorf("original view changed")
		}
		if v.err != nil {
			op.cancel()
			w.document = nil
			m.status = "Could not open Markdown: " + label(v.err.Error())
			return nil, true
		}
		open := m.openDocument
		return func() tea.Msg { return documentOpened{op, open(op.ctx, v.path)} }, true
	case documentOpened:
		if v.operation == nil || w.document != v.operation {
			return nil, true
		}
		v.operation.cancel()
		w.document = nil
		if v.err != nil {
			m.status = "Could not open Markdown: " + label(v.err.Error())
		} else {
			m.status = "Markdown open requested in the external editor"
		}
		return nil, true
	}
	return nil, false
}

func documentFrameEpochMatches(original terminal.FrameIdentity, screen terminal.Screen) bool {
	current, live := screen.FrameIdentity()
	return original.Epoch == 0 || live && original.Binding == current.Binding && original.Epoch == current.Epoch
}
