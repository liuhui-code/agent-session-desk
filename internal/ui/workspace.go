package ui

import (
	"context"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/keybindings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type workspaceService interface {
	OpenTerminal(context.Context, session.Session, int, int) (terminal.Connection, error)
}
type workspaceTab struct {
	viewID  uint64
	session session.Session
	live    bool
	cursor  workspaceCursorState
}
type workspaceTransition uint8

const (
	workspaceIdle workspaceTransition = iota
	workspaceSwitch
	workspaceQuit
	workspaceClose
	workspaceHistory
	workspaceHelp
	workspaceAttach
	workspaceLaunch
	workspaceLaunchEdit
	workspaceSettings
	workspaceSearch
	workspaceRename
	workspaceGroup
	workspaceRemoval
	workspaceStop
	workspaceDeleteSession
	workspaceAttention
	workspaceAttentionCenter
	workspaceUpdate
)

type workspaceState struct {
	quote                                 *selectionQuoteState
	streamSource                          session.Session
	delivery                              *workspaceDelivery
	opening                               *workspaceOpenDelivery
	copyMotion                            *copyMotionSlot
	resize                                *workspaceResizeSlot
	snapshots                             []workspaceSnapshot
	bindings                              keybindings.Map
	document                              *documentOpen
	documentPointer                       bool
	sidebarHidden, sidebarFocusBeforeHide bool
	footerHovered                         bool
	directories                           directoryState
	programPointer                        *workspaceProgramPointer
	programHover                          workspaceProgramHover
	copyPointer                           *workspaceCopyPointer
	visibleCopy                           *visiblePaneCopy
	pendingHost                           *terminal.HostClipboardIntent
	pendingClipboard                      *workspaceClipboard
	clipboardReading                      bool
	listClick                             workspaceListClick
	split                                 workspaceSplit
	readBusy                              bool
	transition                            workspaceTransition
	pending                               int
	switchTarget                          uint64
	buffered                              []workspaceInput
	inputs                                chan workspaceInput
	service                               workspaceService
	tabs                                  []workspaceTab
	active                                int
	nextID                                uint64
	recent                                []string
	initialized, focused, busy            bool
	generation                            uint64
	cancel                                context.CancelFunc
	ctx                                   context.Context
	conn                                  terminal.Connection
	target                                terminal.ViewTarget
	screen                                terminal.Screen
	err                                   error
}
type workspaceOpened struct {
	screen        terminal.Screen
	generation    uint64
	conn          terminal.Connection
	err           error
	width, height int
}
type workspaceFrame struct {
	generation uint64
	screen     terminal.Screen
	err        error
}
type workspaceResized struct {
	generation uint64
	err        error
}

func (w *workspaceState) disconnect() {
	w.quote = nil
	revokeWorkspaceTarget(w.conn)
	if w.opening != nil {
		w.opening.close()
		w.opening = nil
	}
	if w.delivery != nil {
		w.delivery.close()
		w.delivery = nil
	}
	w.sealCopyMotion()
	w.sealWorkspaceResize()
	if w.document != nil {
		w.document.cancel()
		w.document = nil
	}
	w.documentPointer = false
	w.footerHovered = false
	w.programPointer = nil
	w.programHover = workspaceProgramHover{}
	w.copyPointer = nil
	if w.visibleCopy != nil {
		w.visibleCopy.cancel()
		w.visibleCopy = nil
	}
	w.pendingHost = nil
	w.pendingClipboard = nil
	w.clipboardReading = false
	w.split.dragging = false
	w.split.hovered = false
	w.generation++
	if w.cancel != nil {
		w.cancel()
		w.cancel = nil
	}
	if w.conn != nil {
		_ = w.conn.Close()
		w.conn = nil
	}
	w.busy = false
	w.readBusy = false
	w.inputs = nil
	w.pending = 0
}

func (m *Model) workspaceSessions() tea.Cmd {
	w := m.workspace
	if !w.initialized && len(m.sessions) > 0 {
		for _, s := range m.sessions {
			w.nextID++
			w.tabs = append(w.tabs, workspaceTab{viewID: w.nextID, session: s, live: true})
		}
		w.initialized = true
	}
	for i := range w.tabs {
		tab := &w.tabs[i]
		tab.live = false
		for _, s := range m.sessions {
			if sameRun(s, tab.session) {
				tab.session = s
				tab.live = true
				break
			}
		}
	}
	if len(w.tabs) == 0 {
		return nil
	}
	tab := w.tabs[w.active]
	// Enumeration absence is uncertainty, not a failure of the native client.
	// Its own identity checks and stream errors remain authoritative.
	if !tab.live && (w.conn != nil || w.busy) {
		return nil
	}
	if !tab.live || tab.session.TerminalState != session.TerminalAvailable {
		m.failWorkspace(fmt.Errorf("Target terminal is not interactive; view retained, no automatic restart"))
		return nil
	}
	if w.conn == nil && !w.busy && w.err == nil {
		return m.connectWorkspace()
	}
	return nil
}

func (m *Model) workspaceSize() tea.Cmd {
	w := m.workspace
	w.footerHovered = false
	release := tea.Batch(m.finishProgramPointer(), m.finishCopyPointer())
	w.split.hovered = false
	if w.conn == nil {
		if !w.busy && w.err == nil {
			return tea.Batch(release, m.workspaceSessions())
		}
		return release
	}
	g := m.workspaceGeometry()
	if g.width < 1 || g.height < 1 {
		return release
	}
	m.activityViewport(g.width, g.height)
	return tea.Batch(release, m.workspaceWrite(workspaceInput{kind: "resize", width: g.width, height: g.height}))
}

func (m *Model) readWorkspace() tea.Cmd {
	w := m.workspace
	w.readBusy = true
	generation, conn, ctx := w.generation, w.conn, w.ctx
	slot := new(workspaceDelivery)
	w.delivery = slot
	read := presentationRead(ctx, conn, generation, m.presentation.cost)
	return func() tea.Msg { slot.publish(read().(workspaceFrame)); return workspaceDeliveredFrame{slot} }
}

func (m *Model) workspaceEvent(msg tea.Msg) (tea.Cmd, bool) {
	w := m.workspace
	if cmd, handled := m.documentEvent(msg); handled {
		return cmd, true
	}
	if cmd, handled := m.programHoverEvent(msg); handled {
		return cmd, true
	}
	if cmd, handled := m.workspaceClipboardEvent(msg); handled {
		return cmd, true
	}
	if c, ok := m.projectEvent(msg); ok {
		return c, true
	}
	switch msg := msg.(type) {
	case workspaceSplitTick:
		return m.workspaceSplitExpired(), true
	case tea.MouseWheelMsg:
		if m.workspaceFooterHit(msg.X, msg.Y) && w.programPointer == nil && w.copyPointer == nil {
			return nil, true
		}
		if !m.attaching && !m.history.open && !m.help && m.launch == nil {
			w.footerHovered = false
			return m.workspaceWheel(msg), true
		}
		return nil, true
	case tea.MouseMotionMsg:
		if m.workspaceFooterMotion(msg) {
			return nil, true
		}
		if !m.attaching && !m.history.open && !m.help && m.launch == nil {
			if cmd, handled := m.moveProgramPointer(msg); handled {
				return cmd, true
			}
			if cmd, handled := m.moveCopyPointer(msg); handled {
				return cmd, true
			}
			return m.workspaceSplitMotion(msg), true
		}
		return nil, true
	case tea.MouseReleaseMsg:
		if !m.attaching && !m.history.open && !m.help && m.launch == nil {
			if cmd, handled := m.releaseProgramPointer(msg); handled {
				return cmd, true
			}
			if cmd, handled := m.releaseCopyPointer(msg); handled {
				return cmd, true
			}
			return m.workspaceSplitRelease(msg), true
		}
		return nil, true
	case tea.MouseClickMsg:
		if m.workspaceFooterHit(msg.X, msg.Y) && w.programPointer == nil && w.copyPointer == nil {
			return nil, true
		}
		if !m.attaching && !m.history.open && !m.help && m.launch == nil {
			w.footerHovered = false
			return m.workspaceClick(msg), true
		}
		return nil, true
	case tea.PasteMsg:
		w.footerHovered = false
		release := tea.Batch(m.finishProgramPointer(), m.finishCopyPointer())
		if !m.attaching && !m.history.open && !m.help && w.focused && len(w.tabs) > 0 && w.transition != workspaceQuit && w.transition != workspaceClose && w.transition != workspaceAttention {
			return tea.Batch(release, m.workspaceWrite(workspaceInput{kind: "paste", text: msg.Content})), true
		}
		return release, true
	case tea.KeyPressMsg:
		w.footerHovered = false
		if m.attaching {
			return nil, true
		}
		if !m.history.open && !m.help {
			return m.workspaceKey(msg), true
		}

	case workspaceInputDone:
		if msg.generation != w.generation {
			return nil, true
		}
		if w.pending > 0 {
			w.pending--
		}
		if msg.err != nil && m.failWorkspaceInput(msg.err) {
			return nil, true
		}
		w.observeCursorFrame()
		if w.pending == 0 && w.transition >= workspaceHistory {
			return m.finishWorkspaceNavigation(), true
		}
		if w.pending == 0 && m.launch != nil {
			w.disconnect()
			return nil, true
		}
		if w.pending == 0 && w.transition == workspaceClose {
			return m.closeWorkspaceTabNow(), true
		}
		if w.pending == 0 && w.transition == workspaceQuit {
			if m.preferences.busy {
				return nil, true
			}
			m.prepareQuit()
			return tea.Quit, true
		}
		if w.pending == 0 && w.transition == workspaceSwitch && !w.busy {
			for i, tab := range w.tabs {
				if tab.viewID == w.switchTarget {
					return m.activateWorkspaceNow(i), true
				}
			}
		}
		return m.resumeWorkspaceHostClipboard(), true

	case workspaceOpened:
		if msg.generation != w.generation {
			discardWorkspaceOpened(msg)
			return nil, true
		}
		w.busy = false
		w.err = msg.err
		if msg.err != nil {
			discardWorkspaceOpened(msg)
			m.failWorkspace(msg.err)
			return nil, true
		}
		if msg.err == nil && msg.conn != nil {
			if err := applyWorkspaceScreen(msg.conn, msg.screen, w.target); err != nil {
				discardWorkspaceOpened(msg)
				m.failWorkspace(err)
				return nil, true
			}
			w.conn = msg.conn
			w.replaceScreen(msg.screen)
			m.observeProgram(w.streamSource, w.screen.Program, time.Now())
			m.activity.layoutKey = ""
			m.activityViewport(msg.width, msg.height)
			m.rememberWorkspace()
			w.inputs = make(chan workspaceInput, workspaceInputCapacity+workspaceInputProgressSlots)
			startWorkspaceWriter(w.ctx, w.conn, w.inputs)
			if w.transition == workspaceSwitch {
				w.transition = workspaceIdle
			}
			buffered := w.buffered
			w.buffered = nil
			var commands []tea.Cmd
			g := m.workspaceGeometry()
			if g.width != msg.width || g.height != msg.height {
				commands = append(commands, m.workspaceSize())
			}
			if m.launch == nil {
				commands = append(commands, m.readWorkspace())
			}
			commands = append(commands, m.readWorkspaceClipboard())
			for _, action := range buffered {
				cmd, _ := m.enqueueWorkspaceInput(action)
				commands = append(commands, cmd)
			}
			if m.launch != nil && w.pending == 0 {
				w.disconnect()
			}
			if w.pending == 0 && w.transition >= workspaceHistory {
				commands = append(commands, m.finishWorkspaceNavigation())
			}
			return tea.Batch(append(commands, m.activityTick())...), true
		}
		msg.screen.Release()
		return nil, true
	case workspaceFrame:
		if msg.generation != w.generation {
			msg.screen.Release()
			return nil, true
		}
		if msg.err != nil {
			msg.screen.Release()
			m.failWorkspace(msg.err)
			return nil, true
		}
		if err := applyWorkspaceScreen(w.conn, msg.screen, w.target); err != nil {
			msg.screen.Release()
			m.failWorkspace(err)
			return nil, true
		}
		w.readBusy = false
		w.replaceScreen(msg.screen)
		m.observeProgram(w.streamSource, w.screen.Program, time.Now())
		m.validateProgramHover()
		if w.programPointer != nil && !m.programPointerCurrent(w.programPointer) {
			w.programPointer = nil
			m.status = "Mouse gesture invalidated; release outcome unknown. Check the original program"
		}
		if w.copyPointer != nil && w.screen.CopyMode {
			w.copyPointer.observed = true
		}
		var cancelCopy tea.Cmd
		if w.copyPointer != nil && !m.copyPointerCurrent() {
			cancelCopy = m.finishCopyPointer()
		}
		if m.launch != nil {
			return cancelCopy, true
		}
		return tea.Batch(cancelCopy, m.readWorkspace(), m.activityTick()), true
	case workspaceResized:
		if msg.generation == w.generation && msg.err != nil {
			m.failWorkspace(msg.err)
		}
		return nil, true
	}
	return nil, false
}

func (m *Model) activateWorkspaceNow(index int) tea.Cmd {
	w := m.workspace
	if len(w.tabs) == 0 {
		return nil
	}
	index = (index + len(w.tabs)) % len(w.tabs)
	if index == w.active && w.conn != nil {
		return nil
	}
	// Take the incoming original before the outgoing screen can evict it.
	screen := w.takeScreen(index)
	w.rememberScreen()
	w.disconnect()
	w.active = index
	w.err = nil
	m.status = ""
	m.selectWorkspaceSession(w.tabs[index].session)
	cmd := m.connectWorkspace()
	if w.busy && screen.Width > 0 {
		w.replaceScreen(screen)
	} else {
		screen.Release()
	}
	if !w.busy {
		w.transition = workspaceIdle
	}
	return cmd
}

func (m *Model) activateWorkspace(index int) tea.Cmd {
	w := m.workspace
	if len(w.tabs) == 0 || w.transition != workspaceIdle {
		return nil
	}
	if w.busy {
		m.status = "Tab is connecting; wait before switching"
		return nil
	}
	index = (index + len(w.tabs)) % len(w.tabs)
	if index == w.active && w.conn != nil {
		return nil
	}
	w.transition = workspaceSwitch
	w.switchTarget = w.tabs[index].viewID
	m.selectWorkspaceSession(w.tabs[index].session)
	if w.pending > 0 {
		m.status = "Finishing input before switching tabs…"
		return nil
	}
	return m.activateWorkspaceNow(index)
}

func (m *Model) selectWorkspaceSession(target session.Session) {
	for i, s := range m.sessions {
		if sameRun(s, target) {
			m.cursor = i
			m.revealSidebarSession()
			return
		}
	}
}
