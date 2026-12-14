package main

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m model) View() tea.View {
	content := m.baseStyle.
		Render(
			lipgloss.JoinVertical(lipgloss.Left,
				m.headerView(),
				m.boardView(),
			),
		)
	return tea.NewView(content)
}

func (m model) headerView() string {
	return m.baseStyle.Bold(true).Render(m.board.Title)
}

func (m model) boardView() string {
	columns := make([]string, 0, len(m.board.Columns))
	for i := range m.board.Columns {
		columns = append(columns, m.columnView(i))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, columns...)
}

func (m model) columnView(i int) string {
	col := m.board.Columns[i]

	lines := []string{col.Title}

	for taskIndex, task := range col.Tasks {
		line := task.Title
		if i == m.colIndex && taskIndex == m.taskIndex {
			line = m.baseStyle.Bold(true).Render("> " + line)
		}
		lines = append(lines, line)
	}

	block := m.baseStyle.
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1).
		Width(30).
		Height(10)
	return block.Render(strings.Join(lines, "\n"))
}
