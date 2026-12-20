package ui

import "github.com/liuhui-code/agent-session-desk/internal/release"

type helpSection struct {
	title string
	items [][2]string
}

func workspaceHelpSections() []helpSection {
	return []helpSection{
		{"Build", [][2]string{{release.Build(), "U Check releases"}, {"update CLI", "Explicit download, offline apply and program rollback; docs/UPDATES.md"}}},
		{"Tabs and terminals", [][2]string{
			{"F6", "Toggle navigation/terminal focus"},
			{"r", "Retry the disconnected terminal from navigation"},
			{"Ctrl+S", "Show/hide sidebar (outside dialogs)"},
			{"Alt+J / Alt+K", "Next / previous session; preserve terminal draft"},
			{"Alt+1–9", "Go directly to an open tab by its current position"},
			{"Alt+N", "Open next due decision in its original terminal; never answer it"},
			{"Alt+A / reminder", "Pending items: Enter Open, s/S Snooze 10/30m, u Resume, Tab Filter"},
			{"Enter", "Open the selected session's original run"},
			{"N", "Edit a launch configuration"},
			{"n", "Create from last/default configuration"},
			{"+ above session list", "New Session form; add to the list, then Enter to open"},
			{"P (navigation focus)", "Terminal profiles: select then open a new tab; Ctrl+N New, Ctrl+E Edit"},
			{"x / × button", "Close only the view; keep the run alive"},
			{"d/Delete (navigation), Delete (history)", "Review deleting this app Session; default Cancel; preserve files and Agent history"},
			{"s (navigation focus)", "Confirm stopping the selected Run; preserve its view and history"},
			{"[ / ]", "Move the active tab left or right"},
			{"F7", "Search instruction snippets; preview then paste without adding Enter"},
			{"Paste", "Use the host terminal paste shortcut"},
			{"q / Ctrl+C", "Sent to the target program with terminal focus"},
		}},
		{"Selection and search (navigation focus)", [][2]string{
			{"↑ / ↓ / k / j", "Select a list item; click Select, double-click Open"},
			{"Home / End", "Select first/last item"},
			{"/", "Search local session names or programs"},
			{"F2 / r", "Rename selected session/group (F2 uses active terminal with terminal focus)"},
			{"Ctrl+R", "Refresh backend observations"},
		}},
		{"Groups (navigation focus)", [][2]string{
			{"Alt+V", "Toggle grouped/flat navigation"},
			{"1–9", "Select root group"},
			{"Enter / → / Tab", "Expand/collapse group; ← Return to group and collapse"},
			{"g", "Create a group or subgroup with an optional default directory"},
			{"M", "Move the selected session to a group"},
			{"Shift/Ctrl+↑↓ / K / J / + / -", "Reorder sessions within a group or sibling groups, then save"},
			{"d", "Review group removal; move members to the default group. Cancel by default"},
		}},
		{"Interface, history and auxiliary actions", [][2]string{
			{"S", "Theme and density; apply after saving"},
			{"< / >", "Adjust and save split; drag saves on release"},
			{"=", "Restore and save automatic split"},
			{"h", "Read-only history; no terminal input"},
			{"R", "Recovery: reattach, review a new Session, or explicitly restore"},
			{"D", "Diagnostics: status, recent failures and sanitized export"},
			{"v", "Native selection: Space Select, Enter Copy, / Search, Esc/q Back"},
			{"V", "Copy the selected session's current screen, excluding history"},
			{"Ctrl+hover / click", "Underline a verified local Markdown link; Ctrl+click opens it in the external editor"},
			{"Left drag", "Select terminal text when the program has not requested mouse input; Esc returns to typing"},
			{"Left button", "Mouse-enabled programs receive press, drag and release"},
			{"Wheel", "Scroll the list or native terminal history under the pointer"},
			{"a", "Auxiliary full-screen attach; Ctrl+b then d to return"},
			{"?", "Open quick start; Tab shows all shortcuts"},
			{"q / Ctrl+C", "Quit from navigation; keep background runs alive"},
		}},
	}
}
