package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

type workspaceGeometry struct {
	x, y, width, height, left, outerWidth, bodyHeight, above, terminalHeight, listWidth, listHeight int
	bodyX, bodyY, bodyWidth, listX, listY                                                           int
	headerRows, listHeaderRows, paneInset, listInset                                                int
	noticeY                                                                                         int
}

func (m *Model) workspaceGeometry() workspaceGeometry {
	t := m.tokens
	inset := min(t.workspace.sideInset, max(0, (m.width-t.workspace.minPane)/2))
	top := min(t.workspace.topInsetRows, max(0, m.height-1))
	wideChrome := m.height >= t.workspace.chromeMinHeight && m.width >= t.workspace.headerMinWidth
	bodyWidth := max(0, m.width-2*inset)
	bodyHeight := max(0, m.height-top)
	minFrame := t.workspace.minTerminalRows
	noticeY := -1
	if room := bodyHeight - minFrame; room >= t.workspace.noticeRows {
		gap := min(t.workspace.bottomInsetRows, room-t.workspace.noticeRows)
		bodyHeight -= t.workspace.noticeRows + gap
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
	above, terminalHeight, listHeader := 0, bodyHeight, 0
	minList := t.layout.stackedListMin
	if !m.workspace.sidebarHidden && bodyWidth < t.layout.stackedBelow && !m.workspace.focused {
		above, terminalHeight = bodyHeight, 0
		if bodyWidth >= t.layout.singleBelow && bodyHeight >= minList+t.layout.stackedGap+minFrame {
			listHeight := max(minList, bodyHeight*t.workspace.stackedSidebarPercent/100)
			if bodyHeight >= t.workspace.stackedSidebarRows+t.layout.stackedGap+t.workspace.stackedTerminalRows {
				listHeight = max(listHeight, t.workspace.stackedSidebarRows)
			}
			listHeight = min(listHeight, bodyHeight-t.layout.stackedGap-minFrame)
			// Reserve the title above the list so it does not displace a visible session.
			minSidebarRows := 2 * (m.workspaceSidebarRows(bodyWidth, listHeight) + t.sidebar.cardGap)
			terminalRows := bodyHeight - listHeight - t.layout.stackedGap
			if wideChrome && listHeight >= minSidebarRows && terminalRows >= 2*t.workspace.headerRows+minFrame {
				listHeader = t.workspace.headerRows
				listHeight += listHeader
			}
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
	header := 0
	if wideChrome && outer >= t.workspace.headerMinWidth && terminalHeight >= t.workspace.headerRows+minFrame {
		header = t.workspace.headerRows
	}
	if (above == 0 || terminalHeight == 0) && wideChrome && listWidth >= t.workspace.headerMinWidth && listHeight >= t.workspace.headerRows+minList {
		listHeader = t.workspace.headerRows
	}
	listInset := min(t.workspace.sidebarInset, max(0, listWidth-1))
	paneInset := min(t.workspace.contentInset, max(0, (outer-t.workspace.minPane)/2))
	return workspaceGeometry{
		x: inset + left + gap + paneInset, y: top + above + header,
		width: max(0, outer-2*paneInset), height: max(0, terminalHeight-header),
		left: left, outerWidth: outer, bodyHeight: bodyHeight, above: above, terminalHeight: terminalHeight,
		listWidth: listWidth - listInset, listHeight: listHeight - listHeader, listHeaderRows: listHeader,
		bodyX: inset, bodyY: top, bodyWidth: bodyWidth, listX: inset + listInset, listY: top + listHeader,
		headerRows: header, paneInset: paneInset, listInset: listInset, noticeY: noticeY,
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
