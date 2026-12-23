package main

import (
	"fmt"
	"slices"

	tea "charm.land/bubbletea/v2"
)

func (m model) updateNormal(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	m.clearStatus()
	s := msg.String()

	// numbers 1-9 jump to column
	if len(s) == 1 && s[0] >= '1' && s[0] <= '9' {
		target := int(s[0] - '1')
		if target < len(m.board().Columns) {
			m.colIndex = target
			m.taskIndex = 0
		}
		return m, nil
	}
	switch s {
	case "ctrl+c":
		return m, tea.Quit

	// select task
	case "up", "k":
		tasks := m.board().Columns[m.colIndex].Tasks
		if len(tasks) == 0 {
			return m, nil
		}
		m.taskIndex = (m.taskIndex - 1 + len(tasks)) % len(tasks)
	case "down", "j":
		tasks := m.board().Columns[m.colIndex].Tasks
		if len(tasks) == 0 {
			return m, nil
		}
		m.taskIndex = (m.taskIndex + 1) % len(tasks)

	case "left", "h":
		cols := len(m.board().Columns)
		if cols == 0 {
			return m, nil
		}
		m.colIndex = (m.colIndex - 1 + cols) % cols
		m.clampSelection()

	case "right", "l":
		cols := len(m.board().Columns)
		if cols == 0 {
			return m, nil
		}
		m.colIndex = (m.colIndex + 1) % cols
		m.clampSelection()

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
	// advance task one step to the right (not wrapping)
	case "enter":
		if m.colIndex+1 >= len(m.board().Columns) {
			return m, nil
		}
		if colIndex, taskIndex, ok := m.board().moveTask(m.colIndex, m.taskIndex, moveRight); ok {
			m.colIndex = colIndex
			m.taskIndex = taskIndex
			m.persist()
		}
	// enter Move task mode, so tasks can be moved by m+column number
	case "m":
		if m.board().validTaskIndex(m.colIndex, m.taskIndex) {
			m.mode = modeMoveTask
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
		return m, m.openInput(modeAddTask, "", "Task title")

	// edit task
	case "e":
		tasks := m.board().Columns[m.colIndex].Tasks
		if len(tasks) == 0 || m.taskIndex >= len(tasks) {
			return m, nil
		}
		return m, m.openInput(
			modeEditTask,
			m.board().Columns[m.colIndex].Tasks[m.taskIndex].Title,
			"Task title")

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
		return m, m.openInput(modeAddColumn, "", "Column title")
	// rename column
	case "r":
		if len(m.board().Columns) == 0 {
			return m, nil
		}
		return m, m.openInput(
			modeRenameColumn,
			m.board().Columns[m.colIndex].Title,
			"Column title")
	// toggle collapse column
	case "x":
		m.board().Columns[m.colIndex].Collapsed = !m.board().Columns[m.colIndex].Collapsed
		m.persist()
	// enter color picker
	case "C":
		if len(m.board().Columns) == 0 {
			return m, nil
		}
		m.colorIndex = max(slices.Index(columnColors, m.board().Columns[m.colIndex].Color), 0)
		m.mode = modeColorColumn
		return m, nil
	// set column as the space target
	case "M":
		if ok := m.board().setRole(m.colIndex, roleMark); ok {
			m.persist()
			if m.status == "" { // dont overwrite errormsg in m.persist()
				m.setStatus(fmt.Sprintf("space target: %s", m.board().Columns[m.colIndex].Title))
			}
		}
		return m, nil
	// set column as backspace target
	case "P":
		if ok := m.board().setRole(m.colIndex, rolePark); ok {
			m.persist()
			if m.status == "" {
				m.setStatus(fmt.Sprintf("backspace target: %s", m.board().Columns[m.colIndex].Title))
			}
		}
		return m, nil

	// send task to space target
	case "space":
		m.sendTaskToColumnRole(roleMark)
		return m, nil
	// send task to backspace target
	case "backspace":
		m.sendTaskToColumnRole(rolePark)
		return m, nil

	// delete column
	case "D":
		if len(m.board().Columns) <= 1 {
			m.setError("can't delete last column")
			return m, nil
		}
		m.mode = modeConfirmDeleteColumn
		return m, nil

	// board picker
	case "b":
		m.mode = modeBoardPicker
		m.pickerIndex = m.boardIndex
		m.clampPickerSelection() // incase selected board is archived and only showing unarchived
		return m, nil
	}
	return m, nil
}

func (m *model) sendTaskToColumnRole(role columnRole) {
	if !m.board().validTaskIndex(m.colIndex, m.taskIndex) {
		return
	}
	setKey := "M"
	if role == rolePark {
		setKey = "P"
	}
	triggerKey := "space"
	if role == rolePark {
		triggerKey = "backspace"
	}
	if target, ok := m.board().columnIndexByRole(role); ok {
		if target == m.colIndex {
			m.setStatus(fmt.Sprintf(
				"task is already in %s target (%s)",
				triggerKey, m.board().Columns[m.colIndex].Title))
			return
		}
		if _, _, moved := m.board().moveTaskToColumn(m.colIndex, m.taskIndex, target); moved {
			m.clampSelection()
			m.persist()
		}
	} else {
		m.setError(fmt.Sprintf("no %s target set (%s to set)", triggerKey, setKey))
	}
}
