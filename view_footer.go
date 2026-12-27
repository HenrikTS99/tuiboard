package main

import (
	"fmt"

	"charm.land/bubbles/v2/key"
)

func (m model) footerView() string {
	var content string
	switch m.mode {
	// tasks
	case modeAddTask:
		content = m.formFooter("New task:", "Enter: save | Esc: cancel")
	case modeEditTask:
		content = m.formFooter("Edit task:", "Enter: save | Esc: cancel")
	case modeMoveTask:
		content = m.moveTaskFooter()
	case modeConfirmDeleteTask:
		title := m.board().Columns[m.colIndex].Tasks[m.taskIndex].Title
		content = m.confirmFooter("Delete task? " + title)

	// columns
	case modeAddColumn:
		content = m.formFooter("New column:", "Enter: save | Esc: cancel")
	case modeRenameColumn:
		content = m.formFooter("Rename column:", "Enter: save | Esc: cancel")
	case modeConfirmDeleteColumn:
		content = m.deleteColumnFooter()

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
		content = m.deleteBoardFooter()

	default:
		content = m.defaultFooter()
	}

	content += m.viewStatusMessage()

	return content
}

func (m model) defaultFooter() string {
	return m.helpView()
}

func (m model) moveTaskFooter() string {
	limit := min(len(m.board().Columns), 9)
	taskName := m.board().Columns[m.colIndex].Tasks[m.taskIndex].Title
	return promptFooter(
		fmt.Sprintf("Move task '%s' to column 1-%d", taskName, limit),
		m.help.ShortHelpView([]key.Binding{
			mergedHelp(fmt.Sprintf("1-%d", limit), "move", keys.JumpColumn),
			keys.Cancel,
			keys.Quit,
		}),
	)
}

func (m model) deleteColumnFooter() string {
	col := m.board().Columns[m.colIndex]
	n := len(col.Tasks)

	prompt := fmt.Sprintf("Delete column %q?", col.Title)
	if n > 0 {
		prompt = fmt.Sprintf("Delete column %q and its %s?", col.Title, taskCountLabel(n))
	}
	return m.confirmFooter(prompt)
}

func (m model) deleteBoardFooter() string {
	board := m.boards[m.pickerIndex]
	col := len(board.Columns)
	n := board.taskCount()

	prompt := fmt.Sprintf("Delete board %q? (%d col)", board.Title, col)
	if n > 0 {
		prompt = fmt.Sprintf("Delete board %q and its %s? (%d col)", board.Title, taskCountLabel(n), col)
	}
	return m.confirmFooter(prompt)
}

func (m model) viewStatusMessage() string {
	if m.status == "" {
		return ""
	}
	style := statusStyle
	if m.statusError {
		style = statusErrStyle
	}
	return "\n" + style.Render(m.status)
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

func (m model) confirmFooter(label string) string {
	return promptFooter(label, m.help.ShortHelpView([]key.Binding{
		keys.ConfirmDelete, keys.CancelDelete, keys.Quit,
	}))
}
