package main

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	inactiveBorder = lipgloss.Color("240")
	inactiveTitle  = lipgloss.Color("245")
	activeAccent   = lipgloss.Color("212")
	activeTask     = lipgloss.Color("117")
)

func (m model) View() tea.View {
	content := m.baseStyle.
		Render(
			lipgloss.JoinVertical(lipgloss.Left,
				m.headerView(),
				m.boardView(),
				"",
				m.footerView(),
			),
		)
	return tea.NewView(content)
}

func (m model) headerView() string {
	return m.baseStyle.Bold(true).Render(m.board().Title)
}

func (m model) boardView() string {
	if m.mode == modeBoardPicker || m.mode == modeAddBoard || m.mode == modeRenameBoard || m.mode == modeConfirmDeleteBoard {
		return m.boardPickerView()
	}
	columns := make([]string, 0, len(m.board().Columns))
	for i := range m.board().Columns {
		columns = append(columns, m.columnView(i))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, columns...)
}

func (m model) columnView(i int) string {
	col := m.board().Columns[i]

	const columnWidth = 30
	const columnInnerWidth = columnWidth - 4

	block := m.baseStyle.
		Border(lipgloss.RoundedBorder()).
		BorderForeground(inactiveBorder).
		Padding(0, 1).
		Width(columnWidth).
		Height(10)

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

func (m model) boardPickerView() string {
	const width = 30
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
	for i, board := range m.boards {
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
		line := fmt.Sprintf("%s%s %s (%d %s)", cursor, active, board.Title, n, label)
		if i == m.pickerIndex {
			line = m.baseStyle.Bold(true).Foreground(activeTask).Render(line)
		}
		lines = append(lines, line)
	}
	return block.Render(strings.Join(lines, "\n"))
}

func (m model) footerView() string {
	labelStyle := m.baseStyle.Bold(true).Foreground(activeAccent)
	helpStyle := m.baseStyle.Foreground(inactiveTitle)
	statusStyle := m.baseStyle.Foreground(lipgloss.Color("196"))

	var content string
	switch m.mode {
	case modeAddTask:
		content = labelStyle.Render("New task:") + "\n" +
			m.input.View() + "\n\n" +
			helpStyle.Render("Enter: save | Esc: cancel")

	case modeEditTask:
		content = labelStyle.Render("Edit task:") + "\n" +
			m.input.View() + "\n\n" +
			helpStyle.Render("Enter: save | Esc: cancel")

	case modeConfirmDeleteTask:
		title := m.board().Columns[m.colIndex].Tasks[m.taskIndex].Title
		content = labelStyle.Render("Delete task? ") + title + "\n\n" + helpStyle.Render("y/enter: delete | n/esc: cancel")

	case modeConfirmDeleteColumn:
		col := m.board().Columns[m.colIndex]
		n := len(col.Tasks)

		prompt := fmt.Sprintf("Delete column %q?", col.Title)
		if n == 1 {
			prompt = fmt.Sprintf("Delete column %q and its 1 task?", col.Title)
		} else if n > 1 {
			prompt = fmt.Sprintf("Delete column %q and its %d tasks?", col.Title, n)
		}

		content = labelStyle.Render(prompt) + "\n\n" +
			helpStyle.Render("y/enter: delete | n/esc: cancel")

	case modeAddColumn:
		content = labelStyle.Render("New column:") + "\n" +
			m.input.View() + "\n\n" +
			helpStyle.Render("Enter: save | Esc: cancel")

	case modeRenameColumn:
		content = labelStyle.Render("Rename column:") + "\n" +
			m.input.View() + "\n\n" +
			helpStyle.Render("Enter: save | Esc: cancel")

	case modeBoardPicker:
		content = helpStyle.Render("j/k: move  enter: select  a: new  r: rename  d: delete  esc: close")

	case modeAddBoard:
		content = labelStyle.Render("New board:") + "\n" +
			m.input.View() + "\n\n" +
			helpStyle.Render("Enter: save | Esc: cancel")

	case modeRenameBoard:
		content = labelStyle.Render("Rename board:") + "\n" +
			m.input.View() + "\n\n" +
			helpStyle.Render("Enter: save | Esc: cancel")

	case modeConfirmDeleteBoard:
		board := m.boards[m.pickerIndex]
		col := len(board.Columns)
		tasks := board.taskCount()

		prompt := fmt.Sprintf("Delete board %q? (%d col)", board.Title, col)
		if tasks == 1 {
			prompt = fmt.Sprintf("Delete board %q and its 1 task? (%d col)", board.Title, col)
		} else if tasks > 1 {
			prompt = fmt.Sprintf("Delete board %q and its %d tasks? (%d col)", board.Title, tasks, col)
		}

		content = labelStyle.Render(prompt) + "\n\n" +
			helpStyle.Render("y/enter: delete | n/esc: cancel")

	default:
		content = helpStyle.Render(
			"tasks: a add  e edit  d delete  H/J/K/L move\n" +
				"columns: c new  r rename  D delete  < > reorder\n" +
				"h/j/k/l navigate b boards ctrl+c quit",
		)
	}

	if m.status != "" {
		content += "\n" + statusStyle.Render(m.status)
	}

	return content
}
