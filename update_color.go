package main

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
)

func (m model) updateColorPicker(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = modeNormal
		return m, nil
	case "ctrl+c":
		return m, tea.Quit

	case "enter":
		// give color to column
		m.board().colorColumn(m.colorIndex, m.colIndex)
		m.persist()
		m.setStatus(fmt.Sprintf("%d color, %d column", m.colorIndex, m.colIndex))
		m.mode = modeNormal
		return m, nil
	case "up", "k":
		if m.colorIndex > 0 {
			m.colorIndex--
		} else {
			m.colorIndex = len(columnColors) - 1
		}
	case "down", "j":
		if m.colorIndex < len(columnColors)-1 {
			m.colorIndex++
		} else {
			m.colorIndex = 0
		}
	}
	return m, nil
}
