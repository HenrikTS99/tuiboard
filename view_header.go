package main

import (
	"fmt"

	"charm.land/lipgloss/v2"
)

func (m model) headerView() string {
	boardIndexes := m.recentBoardIndexes()
	boardsHeaderStr := make([]string, 0, len(boardIndexes)*2)
	for i, boardIndex := range boardIndexes {
		boardsHeaderStr = append(boardsHeaderStr, m.boardHeaderView(boardIndex, i+1))
		if i < len(boardIndexes)-1 {
			boardsHeaderStr = append(boardsHeaderStr, helpStyle.Render(" | "))
		}
	}
	return m.baseStyle.PaddingLeft(1).Render(lipgloss.JoinHorizontal(lipgloss.Top, boardsHeaderStr...))
}

func (m model) boardHeaderView(boardIndex, recentIndex int) string {
	title := m.boards[boardIndex].Title
	if m.boards[boardIndex].Archived {
		title += " (archived)"
	}
	style := m.baseStyle.Foreground(inactiveTitle)
	if boardIndex == m.boardIndex {
		style = style.Bold(true).Foreground(activeAccent)
	}
	return style.Render(fmt.Sprintf("%d %s", recentIndex, title))
}
