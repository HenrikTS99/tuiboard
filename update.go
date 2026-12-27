package main

import (
	tea "charm.land/bubbletea/v2"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.help.SetWidth(msg.Width)

	case tea.KeyPressMsg:
		switch m.mode {
		case modeNormal:
			return m.updateNormal(msg)
		case modeAddTask, modeEditTask, modeAddColumn, modeRenameColumn, modeAddBoard, modeRenameBoard:
			return m.updateForm(msg)
		case modeMoveTask:
			return m.updateMoveTask(msg)
		case modeConfirmDeleteTask, modeConfirmDeleteColumn, modeConfirmDeleteBoard:
			return m.updateConfirmDelete(msg)
		case modeBoardPicker:
			return m.updateBoardPicker(msg)
		case modeColorColumn:
			return m.updateColorPicker(msg)
		}
	}

	if m.mode != modeNormal {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
	return m, nil
}
