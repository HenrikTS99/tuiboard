package main

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m model) View() tea.View {
	content := m.baseStyle.Render(
		lipgloss.JoinVertical(lipgloss.Left,
			m.headerView(),
			"",
			m.boardView(),
			"",
			m.footerView(),
		),
	)
	return tea.NewView(content)
}
