package main

import (
	"charm.land/lipgloss/v2"
)

func (m model) colorPickerView() string {
	block := m.baseStyle

	currColColor := m.board().Columns[m.colIndex].Color
	lines := []string{}
	for i, c := range columnColors {
		lines = append(lines, m.colorSelectItem(i, c, currColColor))
	}
	colorList := lipgloss.JoinVertical(lipgloss.Left, lines...)
	colPreview := m.columnView(m.colIndex)
	colPreview = m.baseStyle.MarginLeft(5).Render(colPreview)
	content := lipgloss.JoinHorizontal(lipgloss.Center, colorList, colPreview)
	// return block.Render(strings.Join(lines, "\n"))
	return block.Render(content)
}

func (m model) colorSelectItem(colorIndex int, color, currColor string) string {
	cursor := "  "
	if m.colorIndex == colorIndex {
		cursor = "> "
	}
	cursor = m.baseStyle.Bold(true).Render(cursor)
	active := " "
	if color == currColor {
		active = " *"
	}

	colorBox := m.baseStyle.
		Foreground(lipgloss.Color(color)).
		Render("██")
	return cursor + colorBox + active
}
