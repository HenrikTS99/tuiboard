package main

import (
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

func (m model) updateForm(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Cancel):
		m.input.Blur()
		if m.inBoardPicker() {
			m.mode = modeBoardPicker
		} else {
			m.mode = modeNormal
		}
		return m, nil

	case key.Matches(msg, keys.Confirm):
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
			if m.switchToBoard(len(m.boards) - 1) {
				m.persist()
			}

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
