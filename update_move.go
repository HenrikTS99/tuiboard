package main

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

func (m model) updateMoveTask(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	s := msg.String()
	switch {
	case key.Matches(msg, keys.Cancel):
		m.mode = modeNormal
		return m, nil
	case key.Matches(msg, keys.MoveTaskMode):
		return m, nil
	// get number input as int, move task if possible
	case key.Matches(msg, keys.JumpColumn):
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
