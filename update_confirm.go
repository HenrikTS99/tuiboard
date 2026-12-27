package main

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

func (m model) updateConfirmDelete(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.CancelDelete):
		if m.inBoardPicker() {
			m.mode = modeBoardPicker
		} else {
			m.mode = modeNormal
		}
		return m, nil

	case key.Matches(msg, keys.ConfirmDelete):
		switch m.mode {

		case modeConfirmDeleteTask:
			if m.board().deleteTask(m.colIndex, m.taskIndex) {
				m.clampSelection()
				m.persist()
			}

		case modeConfirmDeleteColumn:
			if m.board().deleteColumn(m.colIndex) {
				m.taskIndex = 0
				m.clampSelection()
				m.persist()
			}

		case modeConfirmDeleteBoard:
			if m.deleteBoard(m.pickerIndex) {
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
