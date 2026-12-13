package ui

import (
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// Defensive retention bounds, not a resource acceptance budget. These are
// display snapshots only: no client, history, cursor authority or disk writes.
const workspaceSnapshotLimit = 10
const workspaceSnapshotBytes = 512 * 1024

type workspaceSnapshot struct {
	key    string
	bytes  int
	screen terminal.Screen
}

func screenRetentionBytes(s terminal.Screen) int {
	if s.Width < 1 || s.Height < 1 || s.CopyMode || s.CopyPrompt != nil || s.Selection != nil || s.CopyCursor != nil || len(s.CopyHighlights) > 0 {
		return workspaceSnapshotBytes + 1
	}
	// Charge generously for slice/object headers, allocator rounding and strings.
	n := 512 + 2*len(s.Status)
	for i := range s.RowCount() {
		row := s.RowAt(i)
		n += 64
		for j := range row.RunCount() {
			r := row.RunAt(j)
			n += 128 + 2*(len(r.Text)+len(r.Foreground)+len(r.Background)+len(r.UnderlineColor))
			if r.Link != nil {
				n += 32 + 2*len(*r.Link)
			}
		}
	}
	return n
}
func (w *workspaceState) rememberScreen() {
	if w.conn == nil || w.busy || w.err != nil || w.active < 0 || w.active >= len(w.tabs) {
		return
	}
	key := activityKey(w.tabs[w.active].session)
	size := screenRetentionBytes(w.screen)
	if size > workspaceSnapshotBytes {
		return
	}
	s, ok := w.screen.Snapshot()
	if !ok {
		return
	}
	var next []workspaceSnapshot
	total := size
	for _, entry := range w.snapshots {
		if entry.key != key && len(next) < workspaceSnapshotLimit-1 && total+entry.bytes <= workspaceSnapshotBytes {
			next = append(next, entry)
			total += entry.bytes
		} else {
			entry.screen.Release()
		}
	}
	w.snapshots = append([]workspaceSnapshot{{key: key, bytes: size, screen: s}}, next...)
}
func (w *workspaceState) lastScreen() terminal.Screen { return w.snapshotScreen(w.active, false) }

// Transfer an incoming cached screen before retaining the outgoing view.
// The current view is separate from the ten inactive retention slots.
func (w *workspaceState) takeScreen(index int) terminal.Screen { return w.snapshotScreen(index, true) }
func (w *workspaceState) snapshotScreen(index int, take bool) terminal.Screen {
	if index < 0 || index >= len(w.tabs) || !w.tabs[index].live || w.tabs[index].session.TerminalState != session.TerminalAvailable {
		return terminal.Screen{}
	}
	key := activityKey(w.tabs[index].session)
	for i, entry := range w.snapshots {
		if entry.key == key {
			if take {
				copy(w.snapshots[i:], w.snapshots[i+1:])
				w.snapshots[len(w.snapshots)-1] = workspaceSnapshot{}
				w.snapshots = w.snapshots[:len(w.snapshots)-1]
			}
			if !take && !entry.screen.Retain() {
				return terminal.Screen{}
			}
			return entry.screen
		}
	}
	return terminal.Screen{}
}

func (w *workspaceState) closeViews() {
	w.disconnect()
	w.buffered = nil
	w.screen.Release()
	for i := range w.snapshots {
		w.snapshots[i].screen.Release()
	}
	w.snapshots = nil
}
func (m *Model) workspaceConnecting() bool {
	return m.workspace != nil && (m.workspace.busy || m.workspace.transition == workspaceSwitch)
}
