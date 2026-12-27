package main

import (
	"fmt"
	"slices"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

func (m model) updateNormal(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	m.clearStatus()
	s := msg.String()

	switch {
	// numbers 1-9 jump to column
	case key.Matches(msg, keys.JumpColumn):
		target := int(s[0] - '1')
		if target < len(m.board().Columns) {
			m.colIndex = target
			m.taskIndex = 0
		}
		return m, nil

	case key.Matches(msg, keys.Help):
		m.help.ShowAll = !m.help.ShowAll
	// quit
	case key.Matches(msg, keys.Quit):
		return m, tea.Quit
	// select task
	case key.Matches(msg, keys.Up):
		tasks := m.board().Columns[m.colIndex].Tasks
		if len(tasks) == 0 {
			return m, nil
		}
		m.taskIndex = (m.taskIndex - 1 + len(tasks)) % len(tasks)
	case key.Matches(msg, keys.Down):
		tasks := m.board().Columns[m.colIndex].Tasks
		if len(tasks) == 0 {
			return m, nil
		}
		m.taskIndex = (m.taskIndex + 1) % len(tasks)
	case key.Matches(msg, keys.Left):
		cols := len(m.board().Columns)
		if cols == 0 {
			return m, nil
		}
		m.colIndex = (m.colIndex - 1 + cols) % cols
		m.clampSelection()

	case key.Matches(msg, keys.Right):
		cols := len(m.board().Columns)
		if cols == 0 {
			return m, nil
		}
		m.colIndex = (m.colIndex + 1) % cols
		m.clampSelection()
		// move task
	case key.Matches(msg, keys.MoveTaskRight):
		if colIndex, taskIndex, ok := m.board().moveTask(m.colIndex, m.taskIndex, moveRight); ok {
			m.colIndex = colIndex
			m.taskIndex = taskIndex
			m.persist()
		}
	case key.Matches(msg, keys.MoveTaskLeft):
		if colIndex, taskIndex, ok := m.board().moveTask(m.colIndex, m.taskIndex, moveLeft); ok {
			m.colIndex = colIndex
			m.taskIndex = taskIndex
			m.persist()
		}
	case key.Matches(msg, keys.MoveTaskUp):
		if colIndex, taskIndex, ok := m.board().moveTask(m.colIndex, m.taskIndex, moveUp); ok {
			m.colIndex = colIndex
			m.taskIndex = taskIndex
			m.persist()
		}
	case key.Matches(msg, keys.MoveTaskDown):
		if colIndex, taskIndex, ok := m.board().moveTask(m.colIndex, m.taskIndex, moveDown); ok {
			m.colIndex = colIndex
			m.taskIndex = taskIndex
			m.persist()
		}
	// advance task one step to the right (not wrapping)
	case key.Matches(msg, keys.AdvanceTask):
		if m.colIndex+1 >= len(m.board().Columns) {
			return m, nil
		}
		if colIndex, taskIndex, ok := m.board().moveTask(m.colIndex, m.taskIndex, moveRight); ok {
			m.colIndex = colIndex
			m.taskIndex = taskIndex
			m.persist()
		}
	// enter Move task mode, so tasks can be moved by m+column number
	case key.Matches(msg, keys.MoveTaskMode):
		if m.board().validTaskIndex(m.colIndex, m.taskIndex) {
			m.mode = modeMoveTask
		}

	// move column
	case key.Matches(msg, keys.MoveColumnLeft):
		if colIndex, ok := m.board().moveColumn(m.colIndex, moveLeft); ok {
			m.colIndex = colIndex
			m.persist()
		}
	case key.Matches(msg, keys.MoveColumnRight):
		if colIndex, ok := m.board().moveColumn(m.colIndex, moveRight); ok {
			m.colIndex = colIndex
			m.persist()
		}

	// add task
	case key.Matches(msg, keys.AddTask):
		return m, m.openInput(modeAddTask, "", "Task title")

	// edit task
	case key.Matches(msg, keys.EditTask):
		tasks := m.board().Columns[m.colIndex].Tasks
		if len(tasks) == 0 || m.taskIndex >= len(tasks) {
			return m, nil
		}
		return m, m.openInput(
			modeEditTask,
			m.board().Columns[m.colIndex].Tasks[m.taskIndex].Title,
			"Task title")

	// delete task (ask for confirmation)
	case key.Matches(msg, keys.DeleteTask):
		tasks := m.board().Columns[m.colIndex].Tasks
		if len(tasks) == 0 || m.taskIndex >= len(tasks) {
			return m, nil
		}
		m.mode = modeConfirmDeleteTask
		return m, nil

	// add column
	case key.Matches(msg, keys.AddColumn):
		return m, m.openInput(modeAddColumn, "", "Column title")
	// rename column
	case key.Matches(msg, keys.RenameColumn):
		if len(m.board().Columns) == 0 {
			return m, nil
		}
		return m, m.openInput(
			modeRenameColumn,
			m.board().Columns[m.colIndex].Title,
			"Column title")
	// toggle collapse column
	case key.Matches(msg, keys.ToggleCollapse):
		m.board().Columns[m.colIndex].Collapsed = !m.board().Columns[m.colIndex].Collapsed
		m.persist()
	// enter color picker
	case key.Matches(msg, keys.ColorColumn):
		if len(m.board().Columns) == 0 {
			return m, nil
		}
		m.colorIndex = max(slices.Index(columnColors, m.board().Columns[m.colIndex].Color), 0)
		m.mode = modeColorColumn
		return m, nil
	// set column as the space target
	case key.Matches(msg, keys.SetSpaceTarget):
		if ok := m.board().setRole(m.colIndex, roleMark); ok {
			m.persist()
			if m.status == "" { // dont overwrite errormsg in m.persist()
				m.setStatus(fmt.Sprintf("space target: %s", m.board().Columns[m.colIndex].Title))
			}
		}
		return m, nil
	// set column as backspace target
	case key.Matches(msg, keys.SetBackspaceTarget):
		if ok := m.board().setRole(m.colIndex, rolePark); ok {
			m.persist()
			if m.status == "" {
				m.setStatus(fmt.Sprintf("backspace target: %s", m.board().Columns[m.colIndex].Title))
			}
		}
		return m, nil

	// send task to space target
	case key.Matches(msg, keys.SendToSpaceTarget):
		m.sendTaskToColumnRole(roleMark)
		return m, nil
	// send task to backspace target
	case key.Matches(msg, keys.SendToBackspaceTarget):
		m.sendTaskToColumnRole(rolePark)
		return m, nil

	// delete column
	case key.Matches(msg, keys.DeleteColumn):
		if len(m.board().Columns) <= 1 {
			m.setError("can't delete last column")
			return m, nil
		}
		m.mode = modeConfirmDeleteColumn
		return m, nil

	// board picker
	case key.Matches(msg, keys.BoardPicker):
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
