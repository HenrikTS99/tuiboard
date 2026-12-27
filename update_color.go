package main

import (
	"fmt"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

func (m model) updateColorPicker(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Cancel):
		m.mode = modeNormal
		return m, nil
	case key.Matches(msg, keys.Quit):
		return m, tea.Quit

	case key.Matches(msg, keys.Confirm):
		// give color to column
		m.board().colorColumn(m.colorIndex, m.colIndex)
		m.persist()
		m.setStatus(fmt.Sprintf("%d color, %d column", m.colorIndex, m.colIndex))
		m.mode = modeNormal
		return m, nil
	case key.Matches(msg, keys.Up):
		if m.colorIndex > 0 {
			m.colorIndex--
		} else {
			m.colorIndex = len(columnColors) - 1
		}
	case key.Matches(msg, keys.Down):
		if m.colorIndex < len(columnColors)-1 {
			m.colorIndex++
		} else {
			m.colorIndex = 0
		}
	}
	return m, nil
}
