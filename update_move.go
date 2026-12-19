package main

import (
	tea "charm.land/bubbletea/v2"
)

func (m model) updateMoveTask(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	s := msg.String()
	switch s {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.mode = modeNormal
		return m, nil
	case "m": // so you can hold m
		return m, nil
	}
	// get number input as int, move task if possible
	if len(s) == 1 && s[0] >= '1' && s[0] <= '9' {
		target := int(s[0] - '1')
		if col, task, ok := m.board().moveTaskToColumn(m.colIndex, m.taskIndex, target); ok {
			m.colIndex, m.taskIndex = col, task
			m.persist()
		}
		m.mode = modeNormal
		return m, nil
	}
	m.mode = modeNormal
	return m, nil
}
