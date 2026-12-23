package main

import (
	"fmt"
	"image/color"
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
	code := col.Color
	if m.mode == modeColorColumn {
		code = columnColors[m.colorIndex]
	}
	colColor := lipgloss.Color(code)

	const (
		columnWidth  = 30
		columnHeight = 15
	)
	const columnInnerWidth = columnWidth - 4

	block := m.baseStyle.
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colColor).
		Padding(0, 1).
		Width(columnWidth).
		Height(columnHeight)

	if selected && m.mode != modeColorColumn {
		block = block.BorderForeground(activeAccent)
	}

	if col.Collapsed {
		return m.collapsedColumnView(col.Title, len(col.Tasks), selected, block, columnHeight, colColor)
	}

	titleStyle := m.baseStyle.
		Foreground(colColor).
		Bold(true).
		Width(columnInnerWidth).
		Align(lipgloss.Center).
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(inactiveBorder)
	if selected && m.mode != modeColorColumn {
		titleStyle = titleStyle.
			Foreground(activeAccent).Bold(true).
			BorderForeground(activeAccent)
	}

	title := col.Title
	if n := len(col.Tasks); n > 0 {
		title = fmt.Sprintf("%s (%d)", title, n)
	}
	lines := []string{
		titleStyle.Render(title),
	}
	for taskIndex, task := range col.Tasks {
		lines = append(lines, m.taskLineView(task.Title, selected && taskIndex == m.taskIndex))
	}

	return block.Render(strings.Join(lines, "\n"))
}

func (m model) collapsedColumnView(title string, taskCount int, selected bool, block lipgloss.Style, height int, colColor color.Color) string {
	collapsedStyle := m.baseStyle.Foreground(colColor)
	if selected && m.mode != modeColorColumn {
		collapsedStyle = m.baseStyle.Bold(true).Foreground(activeAccent)
	}
	count := fmt.Sprintf("%d", taskCount)
	content := lipgloss.JoinVertical(
		lipgloss.Top,
		collapsedStyle.Height(height-3).Render(verticalTitle(title, height-4)),
		collapsedStyle.Height(1).Render(count),
	)
	width := 4 + len(count)

	return block.Width(width).Render(content)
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
