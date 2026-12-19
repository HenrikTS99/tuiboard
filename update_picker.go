package main

import (
	"slices"

	tea "charm.land/bubbletea/v2"
)

func (m model) updateBoardPicker(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	s := msg.String()
	m.clearStatus()

	visible := m.visibleBoardIndexes()
	pos := slices.Index(visible, m.pickerIndex)
	switch s {
	case "esc":
		m.mode = modeNormal
		return m, nil
	case "ctrl+c":
		return m, tea.Quit

	case "enter":
		if ok := m.ensurePickerSelection(); !ok {
			return m, nil
		}
		if m.switchToBoard(m.pickerIndex) {
			m.persist()
			m.mode = modeNormal
		}
		return m, nil

	case "up", "k":
		if len(visible) == 0 {
			return m, nil
		}
		if pos > 0 {
			pos--
		} else {
			pos = len(visible) - 1
		}
		m.pickerIndex = visible[pos]
	case "down", "j":
		if len(visible) == 0 {
			return m, nil
		}
		if pos < len(visible)-1 {
			pos++
		} else {
			pos = 0
		}
		m.pickerIndex = visible[pos]

	case "a":
		return m, m.openInput(modeAddBoard, "", "Board title")

	case "r":
		if ok := m.ensurePickerSelection(); !ok {
			return m, nil
		}
		return m, m.openInput(
			modeRenameBoard, m.boards[m.pickerIndex].Title,
			"Board title")
	// toggle archive
	case "x":
		if ok := m.ensurePickerSelection(); !ok {
			return m, nil
		}
		if ok := m.toggleBoardArchive(m.pickerIndex); ok {
			m.clampPickerSelection()
			m.persist()
		}
	// toggle show archived
	case "v":
		m.showArchived = !m.showArchived
		if !m.showArchived {
			m.clampPickerSelection()
		}

	case "d":
		if ok := m.ensurePickerSelection(); !ok {
			return m, nil
		}
		if len(m.boards) <= 1 {
			m.setError("can't delete last board")
			return m, nil
		}
		m.mode = modeConfirmDeleteBoard
	}
	if len(s) == 1 && s[0] >= '1' && s[0] <= '9' {
		boardIndexes := m.recentBoardIndexes()
		target := int(s[0] - '1')
		if target < len(boardIndexes) {
			if ok := m.switchToBoard(boardIndexes[target]); ok {
				m.persist()
				m.mode = modeNormal
			}
		}
		return m, nil
	}

	return m, nil
}
