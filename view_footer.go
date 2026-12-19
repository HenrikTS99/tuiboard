package main

import "fmt"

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
