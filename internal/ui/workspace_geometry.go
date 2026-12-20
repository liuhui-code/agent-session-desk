package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

type workspaceGeometry struct {
	x, y, width, height, left, outerWidth, bodyHeight, above, listWidth, listHeight int
	bodyX, bodyY, bodyWidth, listX, listY                                           int
	paneInset, listInset, noticeY                                                   int
}

func (m *Model) workspaceGeometry() workspaceGeometry {
	t := m.tokens
	inset := min(t.workspace.sideInset, max(0, (m.width-t.workspace.minPane)/2))
	top := min(t.workspace.topInsetRows, max(0, m.height-1))
	bodyWidth := max(0, m.width-2*inset)
	bodyHeight := max(0, m.height-top)
	minFrame := t.workspace.minTerminalRows
	noticeY := -1
	if bodyHeight-minFrame >= t.workspace.noticeRows {
		bodyHeight -= t.workspace.noticeRows
		noticeY = top + bodyHeight
	}
	left, gap := 0, lipgloss.Width(t.workspaceDivider(false))
	if !m.workspace.sidebarHidden && bodyWidth >= t.layout.stackedBelow {
		left = max(t.workspace.minPane, (bodyWidth*m.workspaceSidebarPercent()+50)/100)
		left = min(left, max(0, bodyWidth-gap-t.workspace.minPane))
	} else {
		gap = 0
	}
	outer := max(0, bodyWidth-left-gap)
	above, terminalHeight := 0, bodyHeight
	minList := t.layout.stackedListMin
	if !m.workspace.sidebarHidden && bodyWidth < t.layout.stackedBelow && !m.workspace.focused {
		above, terminalHeight = bodyHeight, 0
		if bodyWidth >= t.layout.singleBelow && bodyHeight >= minList+t.layout.stackedGap+minFrame {
			listHeight := max(minList, bodyHeight*t.workspace.stackedSidebarPercent/100)
			if bodyHeight >= t.workspace.stackedSidebarRows+t.layout.stackedGap+t.workspace.stackedTerminalRows {
				listHeight = max(listHeight, t.workspace.stackedSidebarRows)
			}
			listHeight = min(listHeight, bodyHeight-t.layout.stackedGap-minFrame)
			above = listHeight + t.layout.stackedGap
			terminalHeight = bodyHeight - above
		}
	}
	listWidth, listHeight := left, bodyHeight
	if above > 0 {
		listWidth, listHeight = bodyWidth, above
		if terminalHeight > 0 {
			listHeight -= t.layout.stackedGap
		}
	}
	listInset := min(t.workspace.sidebarInset, max(0, listWidth-1))
	paneInset := min(t.workspace.contentInset, max(0, (outer-t.workspace.minPane)/2))
	return workspaceGeometry{
		x: inset + left + gap + paneInset, y: top + above,
		width: max(0, outer-2*paneInset), height: terminalHeight,
		left: left, outerWidth: outer, bodyHeight: bodyHeight, above: above,
		listWidth: listWidth - listInset, listHeight: listHeight,
		bodyX: inset, bodyY: top, bodyWidth: bodyWidth, listX: inset + listInset, listY: top,
		paneInset: paneInset, listInset: listInset, noticeY: noticeY,
	}
}

func (m *Model) padWorkspaceBody(body string, g workspaceGeometry) string {
	lines := strings.Split(fitFrame(body, g.bodyWidth, g.bodyHeight), "\n")
	frame := make([]string, m.height)
	for y := range frame {
		frame[y] = strings.Repeat(" ", m.width)
	}
	for y := 0; y < g.bodyHeight; y++ {
		frame[g.bodyY+y] = strings.Repeat(" ", g.bodyX) + lines[y]
	}
	return fitFrame(strings.Join(frame, "\n"), m.width, m.height)
}
