package ui

// A group header occupies one row while cards occupy density-dependent rows.
// Rendering and mouse hit-testing consume these same visible rectangles.
type sidebarHit struct {
	index, top, height, level int
	groupID                   string
}
type sidebarWindow struct {
	start, end, leading int
	rows                []sidebarHit
	remaining           int
}

func (m *Model) sidebarNavigationWindow(width, height int) sidebarWindow {
	if height <= 0 {
		return sidebarWindow{}
	}
	rows := m.workspaceSidebarRows(width, height)
	count, selected := len(m.sessions), m.cursor
	itemAt := func(i int) sidebarItem { return sidebarItem{index: i} }
	if m.groupedSidebar() {
		items := m.sidebarItems()
		count, selected = len(items), m.sidebarSelectedItem(items)
		itemAt = func(i int) sidebarItem { return items[i] }
	}
	if count == 0 {
		return sidebarWindow{}
	}
	selected = min(max(0, selected), count-1)
	itemHeight := func(i int) int {
		item := itemAt(i)
		if item.index < 0 {
			return min(height, m.tokens.sidebar.groupRows)
		}
		return m.workspaceCardRows(item.index, rows) + m.tokens.sidebar.cardGap
	}
	build := func(start int) sidebarWindow {
		window := sidebarWindow{start: start, end: start}
		top := 0
		if start > 0 && height >= m.tokens.layout.aboveMinHeight {
			window.leading = 1
			top = 1
		}
		for i := start; i < count && top < height; i++ {
			drawn := itemHeight(i)
			if top+drawn > height {
				if len(window.rows) > 0 {
					break
				}
				drawn = height - top
			}
			item := itemAt(i)
			window.rows = append(window.rows, sidebarHit{index: item.index, top: top, height: drawn, level: item.level, groupID: item.groupID})
			top += drawn
			window.end = i + 1
		}
		window.remaining = count - window.end
		return window
	}
	window := build(0)
	if window.end == count {
		return window
	}
	start := max(0, min(m.viewOffset, selected))
	if start != 0 {
		window = build(start)
	}
	if selected >= window.end {
		start = selected
		budget := height
		if start > 0 && height >= m.tokens.layout.aboveMinHeight {
			budget--
		}
		used := min(budget, itemHeight(selected))
		for start > 0 && used+itemHeight(start-1) <= budget {
			start--
			used += itemHeight(start)
		}
		window = build(start)
	}
	return window
}
