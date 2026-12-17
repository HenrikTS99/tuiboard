package main

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch m.mode {
		case modeNormal:
			return m.updateNormal(msg)
		case modeAddTask, modeEditTask, modeAddColumn, modeRenameColumn, modeAddBoard, modeRenameBoard:
			return m.updateForm(msg)
		case modeConfirmDeleteTask, modeConfirmDeleteColumn, modeConfirmDeleteBoard:
			return m.updateConfirmDelete(msg)
		case modeBoardPicker:
			return m.updateBoardPicker(msg)
		}
	}

	if m.mode != modeNormal {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m model) updateNormal(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	m.status = ""
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit

	// select task
	case "up", "k":
		tasks := m.board().Columns[m.colIndex].Tasks
		if len(tasks) == 0 {
			return m, nil
		}
		if m.taskIndex > 0 {
			m.taskIndex--
		} else {
			m.taskIndex = len(tasks) - 1
		}
	case "down", "j":
		tasks := m.board().Columns[m.colIndex].Tasks
		if len(tasks) == 0 {
			return m, nil
		}
		if m.taskIndex < len(tasks)-1 {
			m.taskIndex++
		} else {
			m.taskIndex = 0
		}
	case "left", "h":
		if m.colIndex > 0 {
			m.colIndex--
		} else {
			m.colIndex = len(m.board().Columns) - 1
		}
		m.taskClampIndex()
	case "right", "l":
		if m.colIndex < len(m.board().Columns)-1 {
			m.colIndex++
		} else {
			m.colIndex = 0
		}
		m.taskClampIndex()

	// move task
	case "L", "shift+right":
		if colIndex, taskIndex, ok := m.board().moveTask(m.colIndex, m.taskIndex, moveRight); ok {
			m.colIndex = colIndex
			m.taskIndex = taskIndex
			m.persist()
		}
	case "H", "shift+left":
		if colIndex, taskIndex, ok := m.board().moveTask(m.colIndex, m.taskIndex, moveLeft); ok {
			m.colIndex = colIndex
			m.taskIndex = taskIndex
			m.persist()
		}
	case "K", "shift+up":
		if colIndex, taskIndex, ok := m.board().moveTask(m.colIndex, m.taskIndex, moveUp); ok {
			m.colIndex = colIndex
			m.taskIndex = taskIndex
			m.persist()
		}
	case "J", "shift+down":
		if colIndex, taskIndex, ok := m.board().moveTask(m.colIndex, m.taskIndex, moveDown); ok {
			m.colIndex = colIndex
			m.taskIndex = taskIndex
			m.persist()
		}

	// move column
	case "<":
		if colIndex, ok := m.board().moveColumn(m.colIndex, moveLeft); ok {
			m.colIndex = colIndex
			m.persist()
		}
	case ">":
		if colIndex, ok := m.board().moveColumn(m.colIndex, moveRight); ok {
			m.colIndex = colIndex
			m.persist()
		}

	// add task
	case "a":
		m.mode = modeAddTask
		m.input.SetValue("")
		m.input.Placeholder = "Task title"
		return m, m.input.Focus()

	// edit task
	case "e":
		tasks := m.board().Columns[m.colIndex].Tasks
		if len(tasks) == 0 || m.taskIndex >= len(tasks) {
			return m, nil
		}
		m.mode = modeEditTask
		m.input.SetValue(m.board().Columns[m.colIndex].Tasks[m.taskIndex].Title)
		m.input.Placeholder = "Task title"
		return m, m.input.Focus()

	// delete task (ask for confirmation)
	case "d":
		tasks := m.board().Columns[m.colIndex].Tasks
		if len(tasks) == 0 || m.taskIndex >= len(tasks) {
			return m, nil
		}
		m.mode = modeConfirmDeleteTask
		return m, nil

	// add column
	case "c":
		m.mode = modeAddColumn
		m.input.SetValue("")
		m.input.Placeholder = "Column title"
		return m, m.input.Focus()
	// rename column
	case "r":
		if len(m.board().Columns) == 0 {
			return m, nil
		}
		m.mode = modeRenameColumn
		m.input.SetValue(m.board().Columns[m.colIndex].Title)
		m.input.Placeholder = "Column title"
		return m, m.input.Focus()
	// delete column
	case "D":
		if len(m.board().Columns) <= 1 {
			m.status = "can't delete last column"
			return m, nil
		}
		m.mode = modeConfirmDeleteColumn
		return m, nil

	// board picker
	case "b":
		m.mode = modeBoardPicker
		m.pickerIndex = m.boardIndex
		return m, nil
	}
	return m, nil
}

func (m model) updateForm(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.input.Blur()
		if m.mode == modeAddBoard || m.mode == modeRenameBoard {
			m.mode = modeBoardPicker
		} else {
			m.mode = modeNormal
		}
		return m, nil
	case "ctrl+c":
		return m, tea.Quit

	case "enter":
		title := strings.TrimSpace(m.input.Value())
		if title == "" {
			return m, nil
		}

		switch m.mode {
		case modeAddTask:
			if idx := m.board().addTask(title, m.colIndex); idx >= 0 {
				m.taskIndex = idx
				m.persist()
			}

		case modeEditTask:
			if m.board().editTask(title, m.colIndex, m.taskIndex) {
				m.persist()
			}

		case modeAddColumn:
			if idx := m.board().addColumn(title, m.colIndex); idx >= 0 {
				m.colIndex = idx
				m.taskIndex = 0
				m.persist()
			}
		case modeRenameColumn:
			if m.board().renameColumn(title, m.colIndex) {
				m.persist()
			}
		case modeAddBoard:
			m.boards = append(m.boards, createBoard(title))
			m.boardIndex = len(m.boards) - 1
			m.colIndex = 0
			m.taskIndex = 0
			m.persist()

		case modeRenameBoard:
			m.boards[m.pickerIndex].rename(title)
			m.persist()
			m.mode = modeBoardPicker
			m.input.Blur()
			return m, nil
		}
		m.mode = modeNormal
		m.input.Blur()
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m model) updateConfirmDelete(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "n":
		if m.mode == modeConfirmDeleteBoard {
			m.mode = modeBoardPicker
		} else {
			m.mode = modeNormal
		}
		return m, nil
	case "ctrl+c":
		return m, tea.Quit

	case "enter", "y":
		switch m.mode {

		case modeConfirmDeleteTask:
			if m.board().deleteTask(m.colIndex, m.taskIndex) {
				m.taskClampIndex()
				m.persist()
			}

		case modeConfirmDeleteColumn:
			if m.board().deleteColumn(m.colIndex) {
				if m.colIndex >= len(m.board().Columns) {
					m.colIndex = len(m.board().Columns) - 1
				}
				m.taskIndex = 0
				m.taskClampIndex()
				m.persist()
			}

		case modeConfirmDeleteBoard:
			deletedIndex := m.pickerIndex
			if m.deleteBoard(deletedIndex) {
				if deletedIndex < m.boardIndex {
					m.boardIndex--
				} else if deletedIndex == m.boardIndex {
					// active board deleted: pick nearest
					if m.boardIndex >= len(m.boards) {
						m.boardIndex = len(m.boards) - 1
					}
					m.colIndex = 0
					m.taskIndex = 0
					m.taskClampIndex()
				}
				if m.pickerIndex >= len(m.boards) {
					m.pickerIndex = len(m.boards) - 1
				}
				m.persist()
			}
			m.mode = modeBoardPicker
			return m, nil
		}
		m.mode = modeNormal
		return m, nil
	}
	return m, nil
}

func (m model) updateBoardPicker(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	m.status = ""
	switch msg.String() {
	case "esc":
		m.mode = modeNormal
		return m, nil
	case "ctrl+c":
		return m, tea.Quit

	case "enter":
		m.boardIndex = m.pickerIndex
		m.colIndex = 0
		m.taskIndex = 0
		m.persist()
		m.mode = modeNormal
		return m, nil

	case "up", "k":
		if len(m.boards) == 0 {
			return m, nil
		}
		if m.pickerIndex > 0 {
			m.pickerIndex--
		} else {
			m.pickerIndex = len(m.boards) - 1
		}
	case "down", "j":
		if len(m.boards) == 0 {
			return m, nil
		}
		if m.pickerIndex < len(m.boards)-1 {
			m.pickerIndex++
		} else {
			m.pickerIndex = 0
		}

	case "a":
		m.mode = modeAddBoard
		m.input.SetValue("")
		m.input.Placeholder = "Board title"
		return m, m.input.Focus()

	case "r":
		m.mode = modeRenameBoard
		m.input.SetValue(m.boards[m.pickerIndex].Title)
		m.input.Placeholder = "Board title"
		return m, m.input.Focus()

	case "d":
		if len(m.boards) <= 1 {
			m.status = "can't delete last board"
			return m, nil
		}
		m.mode = modeConfirmDeleteBoard
	}
	return m, nil
}
