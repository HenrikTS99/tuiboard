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

var (
	labelStyle     = lipgloss.NewStyle().Bold(true).Foreground(activeAccent)
	helpStyle      = lipgloss.NewStyle().Foreground(inactiveTitle)
	statusStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("114")).Bold(true)
	statusErrStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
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

func (m model) headerView() string {
	boardIndexes := m.recentBoardIndexes()
	boardsHeaderStr := make([]string, 0, len(boardIndexes)*2)
	for i, boardIndex := range boardIndexes {
		boardsHeaderStr = append(boardsHeaderStr, m.boardHeaderView(boardIndex, i+1))
		if i < len(boardIndexes)-1 {
			boardsHeaderStr = append(boardsHeaderStr, helpStyle.Render(" | "))
		}
	}
	return m.baseStyle.PaddingLeft(1).Render(lipgloss.JoinHorizontal(lipgloss.Top, boardsHeaderStr...))
}

func (m model) boardHeaderView(boardIndex, recentIndex int) string {
	title := m.boards[boardIndex].Title
	if m.boards[boardIndex].Archived {
		title += " (archived)"
	}
	style := m.baseStyle.Foreground(inactiveTitle)
	if boardIndex == m.boardIndex {
		style = style.Bold(true).Foreground(activeAccent)
	}
	return style.Render(fmt.Sprintf("%d %s", recentIndex, title))
}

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

func (m model) footerView() string {
	var content string
	switch m.mode {
	// tasks
	case modeAddTask:
		content = m.formFooter("New task:", "Enter: save | Esc: cancel")
	case modeEditTask:
		content = m.formFooter("Edit task:", "Enter: save | Esc: cancel")
	case modeMoveTask:
		max := min(len(m.board().Columns), 9)
		taskName := m.board().Columns[m.colIndex].Tasks[m.taskIndex].Title
		content = promptFooter(
			fmt.Sprintf("Move task '%s' to column 1-%d", taskName, max),
			fmt.Sprintf("1-%d: move  Esc: cancel", max))
	case modeConfirmDeleteTask:
		title := m.board().Columns[m.colIndex].Tasks[m.taskIndex].Title
		content = confirmFooter("Delete task? " + title)

	// columns
	case modeAddColumn:
		content = m.formFooter("New column:", "Enter: save | Esc: cancel")
	case modeRenameColumn:
		content = m.formFooter("Rename column:", "Enter: save | Esc: cancel")
	case modeConfirmDeleteColumn:
		col := m.board().Columns[m.colIndex]
		n := len(col.Tasks)

		prompt := fmt.Sprintf("Delete column %q?", col.Title)
		if n == 1 {
			prompt = fmt.Sprintf("Delete column %q and its 1 task?", col.Title)
		} else if n > 1 {
			prompt = fmt.Sprintf("Delete column %q and its %d tasks?", col.Title, n)
		}
		content = confirmFooter(prompt)

	// boards
	case modeBoardPicker:
		content = helpStyle.Render(fmt.Sprintf(
			"j/k: move  1-%d/enter: select  x: archive  v: archived  a: new  r: rename  d: delete  esc: close",
			min(len(m.recentBoardIndexes()), recentLimit)))
	case modeAddBoard:
		content = m.formFooter("New board:", "Enter: save | Esc: cancel")
	case modeRenameBoard:
		content = m.formFooter("Rename board:", "Enter: save | Esc: cancel")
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
		content = confirmFooter(prompt)

	default:
		max := min(len(m.board().Columns), 9)
		content = helpStyle.Render(fmt.Sprintf(
			"tasks: a add  e edit  d delete  enter advance  H/J/K/L move  m+1-%d move to column\n"+
				"columns: c new  r rename  x collapse  D delete  < > reorder\n"+
				"targets: M set space target  P set backspace target  space send task  backspace send task\n"+
				"h/j/k/l navigate  1-%d jump to column  b boards ctrl+c quit", max, max),
		)
	}
	// possible error messages
	if m.status != "" {
		style := statusStyle
		if m.statusError {
			style = statusErrStyle
		}
		content += "\n" + style.Render(m.status)
	}

	return content
}

func promptFooter(label, help string) string {
	return labelStyle.Render(label) + "\n\n" +
		helpStyle.Render(help)
}

func (m model) formFooter(label, help string) string {
	return labelStyle.Render(label) + "\n" +
		m.input.View() + "\n\n" +
		helpStyle.Render(help)
}

func confirmFooter(label string) string {
	return promptFooter(label, "y/enter: delete | n/esc: cancel")
}
