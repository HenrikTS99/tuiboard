package main

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

func (m model) boardPickerView() string {
	const width = 40
	const innerWidth = width - 4

	block := m.baseStyle.
		Border(lipgloss.RoundedBorder()).
		BorderForeground(activeAccent).
		Padding(0, 1).
		Width(width)

	titleStyle := m.baseStyle.
		Foreground(activeAccent).
		Bold(true).
		Width(innerWidth).
		Align(lipgloss.Center).
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(inactiveBorder)

	lines := []string{
		titleStyle.Render("Select board"),
	}
	for _, i := range m.visibleBoardIndexes() {
		lines = append(lines, m.boardPickerItemView(i))
	}
	if line := m.boardPickerHiddenView(); line != "" {
		lines = append(lines, "", line)
	}
	return block.Render(strings.Join(lines, "\n"))
}

func (m model) boardPickerItemView(boardIndex int) string {
	board := m.boards[boardIndex]
	cursor := "  "
	if m.pickerIndex == boardIndex {
		cursor = "> "
	}
	active := " "
	if boardIndex == m.boardIndex {
		active = "*"
	}

	meta := taskCountLabel(board.taskCount())
	if board.Archived {
		meta += ", archived"
	}
	line := fmt.Sprintf("%s%s %s (%s)", cursor, active, board.Title, meta)
	if board.Archived {
		line = m.baseStyle.Foreground(inactiveTitle).Render(line)
	}
	// selected item
	if boardIndex == m.pickerIndex {
		line = m.baseStyle.Bold(true).Foreground(activeTask).Render(line)
	}
	return line
}

func (m model) boardPickerHiddenView() string {
	n := m.archivedBoardCount()
	if n == 0 || m.showArchived {
		return ""
	}
	label := "boards"
	if n == 1 {
		label = "board"
	}
	return helpStyle.Render(
		fmt.Sprintf("%d archived %s hidden, v to show", n, label))
}
