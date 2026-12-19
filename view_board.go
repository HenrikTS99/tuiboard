package main

import (
	"strings"

	"charm.land/lipgloss/v2"
)

func (m model) boardView() string {
	if m.inBoardPicker() {
		return m.boardPickerView()
	}
	columns := make([]string, 0, len(m.board().Columns))
	for i := range m.board().Columns {
		columns = append(columns, m.columnView(i))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, columns...)
}

func verticalTitle(title string, max int) string {
	// rune holds the numeric unicode value for a character
	// iterating over a string gives runes, not bytes (string is stored as bytes)
	runes := []rune(title)
	if len(runes) > max {
		if max < 1 {
			return ""
		}
		runes = append(append([]rune{}, runes[:max-1]...), '…')
	}
	// turn slice of runes into slice of string
	lines := make([]string, len(runes))
	for i, r := range runes {
		lines[i] = string(r)
	}
	return strings.Join(lines, "\n")
}

func (m model) columnView(i int) string {
	col := m.board().Columns[i]

	const (
		columnWidth  = 30
		columnHeight = 15
	)
	const columnInnerWidth = columnWidth - 4

	block := m.baseStyle.
		Border(lipgloss.RoundedBorder()).
		BorderForeground(inactiveBorder).
		Padding(0, 1).
		Width(columnWidth).
		Height(columnHeight)

	titleStyle := m.baseStyle.
		Foreground(inactiveTitle).
		Bold(true).
		Width(columnInnerWidth).
		Align(lipgloss.Center).
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(inactiveBorder)

	if i == m.colIndex {
		block = block.BorderForeground(activeAccent)
		titleStyle = titleStyle.
			Foreground(activeAccent)
	}

	// collapse column
	if col.Collapsed {
		labelStyle := m.baseStyle.Foreground(inactiveTitle)
		if i == m.colIndex {
			labelStyle = m.baseStyle.Bold(true).Foreground(activeAccent)
		}

		return block.Width(5).Render(
			labelStyle.Render(verticalTitle(col.Title, columnHeight-2)),
		)
	}

	lines := []string{
		titleStyle.Render(col.Title),
	}

	for taskIndex, task := range col.Tasks {
		line := task.Title
		if i == m.colIndex && taskIndex == m.taskIndex {
			line = m.baseStyle.
				Bold(true).
				Foreground(activeTask).
				Render("> " + line)
		}
		lines = append(lines, line)
	}

	return block.Render(strings.Join(lines, "\n"))
}
