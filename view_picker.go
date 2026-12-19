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
		board := m.boards[i]
		cursor := "  "
		if m.pickerIndex == i {
			cursor = "> "
		}
		active := " "
		if i == m.boardIndex {
			active = "*"
		}
		n := board.taskCount()
		label := "tasks"
		if n == 1 {
			label = "task"
		}
		parts := []string{fmt.Sprintf("%d %s", n, label)}
		if board.Archived {
			parts = append(parts, "archived")
		}
		line := fmt.Sprintf("%s%s %s (%s)", cursor, active, board.Title, strings.Join(parts, ", "))
		if board.Archived {
			line = m.baseStyle.Foreground(inactiveTitle).Render(line)
		}
		if i == m.pickerIndex {
			line = m.baseStyle.Bold(true).Foreground(activeTask).Render(line)
		}
		lines = append(lines, line)
	}
	if n := m.archivedBoardCount(); n > 0 && !m.showArchived {
		label := "boards"
		if n == 1 {
			label = "board"
		}
		lines = append(lines, "")
		lines = append(lines, helpStyle.Render(
			fmt.Sprintf("%d archived %s hidden, v to show", n, label)))
	}
	return block.Render(strings.Join(lines, "\n"))
}
