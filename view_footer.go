package main

import (
	"fmt"
)

var formLabels = map[mode]string{
	modeAddTask:      "New task:",
	modeEditTask:     "Edit task:",
	modeAddColumn:    "New column:",
	modeRenameColumn: "Rename column:",
	modeAddBoard:     "New board:",
	modeRenameBoard:  "Rename board:",
}

func (m model) footerView() string {
	// If in form mode
	if label, ok := formLabels[m.mode]; ok {
		return m.formFooter(label) + m.viewStatusMessage()
	}
	var content string
	switch m.mode {
	case modeMoveTask:
		content = m.moveTaskFooter()
	case modeConfirmDeleteTask:
		title := m.board().Columns[m.colIndex].Tasks[m.taskIndex].Title
		content = m.confirmFooter("Delete task? " + title)
	case modeConfirmDeleteColumn:
		content = m.deleteColumnFooter()
	case modeConfirmDeleteBoard:
		content = m.deleteBoardFooter()
	default:
		content = m.helpView()
	}
	return content + m.viewStatusMessage()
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
