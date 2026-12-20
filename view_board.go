package main

import (
	"strings"

	"charm.land/lipgloss/v2"
)

func (m model) boardView() string {
	columns := make([]string, 0, len(m.board().Columns))
	for i := range m.board().Columns {
		columns = append(columns, m.columnView(i))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, columns...)
}

func (m model) columnView(i int) string {
	col := m.board().Columns[i]
	selected := i == m.colIndex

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

	if selected {
		block = block.BorderForeground(activeAccent)
	}

	if col.Collapsed {
		return m.collapsedColumnView(col.Title, selected, block, columnHeight)
	}

	titleStyle := m.baseStyle.
		Foreground(inactiveTitle).
		Bold(true).
		Width(columnInnerWidth).
		Align(lipgloss.Center).
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(inactiveBorder)
	if selected {
		titleStyle = titleStyle.
			Foreground(activeAccent)
	}

	lines := []string{
		titleStyle.Render(col.Title),
	}
	for taskIndex, task := range col.Tasks {
		lines = append(lines, m.taskLineView(task.Title, selected && taskIndex == m.taskIndex))
	}

	return block.Render(strings.Join(lines, "\n"))
}

func (m model) collapsedColumnView(title string, selected bool, block lipgloss.Style, height int) string {
	collapsedStyle := m.baseStyle.Foreground(inactiveTitle)
	if selected {
		collapsedStyle = m.baseStyle.Bold(true).Foreground(activeAccent)
	}

	return block.Width(5).Render(
		collapsedStyle.Render(verticalTitle(title, height-2)),
	)
}

func verticalTitle(title string, limit int) string {
	// rune holds the numeric unicode value for a character
	// iterating over a string gives runes, not bytes (string is stored as bytes)
	runes := []rune(title)
	if len(runes) > limit {
		if limit < 1 {
			return ""
		}
		runes = append(append([]rune{}, runes[:limit-1]...), '…')
	}
	// turn slice of runes into slice of string
	lines := make([]string, len(runes))
	for i, r := range runes {
		lines[i] = string(r)
	}
	return strings.Join(lines, "\n")
}

func (m model) taskLineView(title string, selected bool) string {
	if !selected {
		return title
	}
	return m.baseStyle.Bold(true).Foreground(activeTask).Render("> " + title)
}
