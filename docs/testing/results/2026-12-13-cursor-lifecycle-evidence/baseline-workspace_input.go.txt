package ui

import (
	"context"
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

const workspaceInputCapacity = 64 // ordinary buffered/queued inputs, not an agent queue
// A successful Open may already own all 64 buffered inputs plus one resize.
// New ordinary admission cannot borrow this fixed progress slot.
const workspaceInputProgressSlots = 1

type workspaceInput struct {
	clipboard        func(context.Context) (string, error)
	motion           *copyMotionSlot
	resize           *workspaceResizeSlot
	kind, text       string
	key              terminal.KeyEvent
	button           string
	modifiers        uint8
	width, height    int
	x, y             int
	anchorX, anchorY int
	up               bool
	reply            chan error
	hover            *workspaceProgramPointer
}
type workspaceInputDone struct {
	generation uint64
	err        error
}

func (m *Model) workspaceWrite(action workspaceInput) tea.Cmd {
	cmd, _ := m.queueWorkspaceInput(action)
	return cmd
}

func (m *Model) queueWorkspaceInput(action workspaceInput) (tea.Cmd, bool) {
	w := m.workspace
	w.sealCopyMotion()
	if action.kind != "resize" {
		w.sealWorkspaceResize()
	}
	if m.pauseSynchronizingInput(action) {
		return nil, false
	}
	if action.kind == "resize" && w.resize != nil && w.resize.replace(action.width, action.height) {
		return nil, false
	}
	if len(action.text) > terminal.MaxInputBytes || len(action.key.Text) > terminal.MaxInputBytes {
		m.status = "Terminal input exceeds byte limit; not sent"
		return nil, false
	}
	if w.transition != workspaceIdle && w.transition != workspaceSwitch && terminalInputKind(action.kind) {
		m.status = "Navigation is finishing input; input not sent"
		return nil, false
	}
	if (w.busy || w.transition == workspaceSwitch) && terminalInputKind(action.kind) {
		if len(w.buffered) >= workspaceInputCapacity {
			m.status = "Connecting input buffer full; input not sent"
			return nil, false
		}
		w.buffered = append(w.buffered, action)
		return nil, false
	}
	if w.inputs != nil && len(w.inputs) >= workspaceInputCapacity && !workspaceReleaseInput(action) && w.programPointer == nil && w.copyPointer == nil {
		m.status = "Terminal input queue full; input not sent"
		return nil, false
	}
	return m.enqueueWorkspaceInput(action)
}

// Dispatch is distinct from new admission. A matching workspaceOpened may
// flush its original bounded buffer after navigation has stopped new input.
func (m *Model) enqueueWorkspaceInput(action workspaceInput) (tea.Cmd, bool) {
	w := m.workspace
	if len(action.text) > terminal.MaxInputBytes || len(action.key.Text) > terminal.MaxInputBytes {
		m.status = "Terminal input exceeds byte limit; not sent"
		return nil, false
	}
	if w.conn == nil || w.inputs == nil || w.err != nil || w.busy {
		m.status = "Terminal disconnected; input not sent"
		return nil, false
	}
	action.reply = make(chan error, 1)
	w.sealWorkspaceResize()
	if action.kind == "resize" {
		action.resize = &workspaceResizeSlot{width: action.width, height: action.height}
	}
	releasing := workspaceReleaseInput(action)
	if !releasing && (w.programPointer != nil || w.copyPointer != nil) && len(w.inputs) >= workspaceInputCapacity-1 {
		m.status = "Mouse input queue full; release position reserved for the original target"
		return nil, true
	}
	select {
	case w.inputs <- action:
		w.resize = action.resize
		switch action.kind {
		case "scroll":
			w.wheelBrowsing = true
		case "copy-mode", "copy-drag", "pointer":
			w.wheelBrowsing = false
		default:
			if terminalInputKind(action.kind) {
				w.wheelBrowsing = false
			}
		}
		if terminalInputKind(action.kind) && (m.status == errClipboardPaste.Error() || m.status == "Key combination unsupported; not sent" || copySuccessNotice(m.status)) {
			m.status = ""
		}
		w.pending++
	default:
		m.status = "Terminal input queue full; input not sent"
		return nil, false
	}
	generation, ctx := w.generation, w.ctx
	return func() tea.Msg {
		select {
		case err := <-action.reply:
			return workspacePointerReceipt(generation, err, action.hover)
		case <-ctx.Done():
			return workspacePointerReceipt(generation, ctx.Err(), action.hover)
		}
	}, false
}

func startWorkspaceWriter(ctx context.Context, conn terminal.Connection, inputs <-chan workspaceInput) {
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case action := <-inputs:
				if ctx.Err() != nil {
					return
				}
				if action.motion != nil {
					action.x, action.y = action.motion.take()
				}
				if action.resize != nil {
					action.width, action.height = action.resize.take()
				}
				var err error
				switch action.kind {
				case "text":
					err = conn.SendText(ctx, action.text)
				case "key":
					err = conn.SendKey(ctx, action.text)
				case "key-event":
					err = conn.SendKeyEvent(ctx, action.key)
				case "paste":
					err = conn.Paste(ctx, action.text)
				case "clipboard-paste":
					err = writeClipboardPaste(ctx, conn, action.clipboard)
				case "resize":
					err = conn.Resize(ctx, action.width, action.height)
				case "refresh":
					err = conn.Refresh(ctx)
				case "scroll":
					if native, ok := conn.(terminal.WheelConnection); ok {
						err = native.Wheel(ctx, action.x, action.y, action.up, action.modifiers)
					} else if action.modifiers == 0 {
						err = conn.Scroll(ctx, action.x, action.y, action.up)
					} else {
						err = fmt.Errorf("Modified wheel unsupported; %w", terminal.ErrInputNotSent)
					}
				case "program-mouse":
					if native, ok := conn.(terminal.ProgramMouseConnection); ok {
						err = native.Mouse(ctx, action.text, action.button, action.modifiers, action.x, action.y)
					} else if native, ok := conn.(terminal.PointerConnection); ok && action.button == "left" && action.modifiers == 0 {
						err = native.Pointer(ctx, action.text, action.x, action.y)
					} else {
						err = fmt.Errorf("Program mouse event unsupported by this connection")
					}
				case "pointer":
					if native, ok := conn.(terminal.PointerConnection); ok {
						err = native.Pointer(ctx, action.text, action.x, action.y)
					} else {
						err = fmt.Errorf("Native mouse input unsupported by this connection")
					}
				case "copy-cancel":
					if native, ok := conn.(terminal.CopyPointerCancellation); ok {
						err = native.CancelCopyPointer(ctx)
					}
				case "copy-drag":
					if native, ok := conn.(terminal.CopyDragConnection); ok {
						err = native.BeginCopyDrag(ctx, action.anchorX, action.anchorY, action.x, action.y)
					} else {
						err = fmt.Errorf("Live terminal selection unsupported by this connection")
					}
				case "copy-mode":
					if native, ok := conn.(terminal.CopyModeConnection); ok {
						err = native.EnterCopyMode(ctx)
					} else {
						err = fmt.Errorf("Native selection/search unsupported by this connection")
					}
				default:
					err = fmt.Errorf("Unknown terminal input type")
				}
				if err == nil {
					err = drainWorkspaceInput(ctx, conn)
				}
				action.reply <- err
				if err != nil && !recoverableInputError(err) {
					return
				}
			}
		}
	}()
}

func (m *Model) workspaceTerminalKey(msg tea.KeyPressMsg) tea.Cmd {
	if len(msg.Text) > terminal.MaxInputBytes {
		m.status = "Terminal input exceeds byte limit; not sent"
		return nil
	}
	event := workspaceKeyEvent(msg.Key())
	plan, err := m.planTerminalKey(event)
	if err != nil {
		m.status = "Key combination unsupported; not sent"
		return nil
	}
	if plan.Disposition != terminal.KeyTransmit {
		return nil
	}
	return m.workspaceWrite(workspaceInput{kind: "key-event", key: event})
}

func terminalInputKind(kind string) bool {
	switch kind {
	case "text", "key", "key-event", "paste", "clipboard-paste":
		return true
	}
	return false
}

func workspaceReleaseInput(action workspaceInput) bool {
	return action.kind == "copy-cancel" || (action.kind == "pointer" || action.kind == "program-mouse") && action.text == "up"
}
