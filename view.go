package main

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m model) View() tea.View {
	main := m.boardView()
	if m.inBoardPicker() {
		main = m.boardPickerView()
	}
	if m.mode == modeColorColumn {
		main = m.colorPickerView()
	}

	content := m.baseStyle.Render(
		lipgloss.JoinVertical(lipgloss.Left,
			m.headerView(),
			"",
			main,
			"",
			m.footerView(),
		),
	)
	return tea.NewView(content)
}

func taskCountLabel(n int) string {
	if n == 1 {
		return "1 task"
	}
	return fmt.Sprintf("%d tasks", n)
}
