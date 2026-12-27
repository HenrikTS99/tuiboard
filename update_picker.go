package main

import (
	"slices"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

func (m model) updateBoardPicker(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	s := msg.String()
	m.clearStatus()

	visible := m.visibleBoardIndexes()
	pos := slices.Index(visible, m.pickerIndex)
	switch {
	case key.Matches(msg, keys.Cancel):
		m.mode = modeNormal
		return m, nil

	case key.Matches(msg, keys.Confirm):
		if ok := m.ensurePickerSelection(); !ok {
			return m, nil
		}
		if m.switchToBoard(m.pickerIndex) {
			m.persist()
			m.mode = modeNormal
		}
		return m, nil

	case key.Matches(msg, keys.Up):
		if len(visible) == 0 {
			return m, nil
		}
		if pos > 0 {
			pos--
		} else {
			pos = len(visible) - 1
		}
		m.pickerIndex = visible[pos]
	case key.Matches(msg, keys.Down):
		if len(visible) == 0 {
			return m, nil
		}
		if pos < len(visible)-1 {
			pos++
		} else {
			pos = 0
		}
		m.pickerIndex = visible[pos]

	case key.Matches(msg, keys.AddBoard):
		return m, m.openInput(modeAddBoard, "", "Board title")

	case key.Matches(msg, keys.Rename):
		if ok := m.ensurePickerSelection(); !ok {
			return m, nil
		}
		return m, m.openInput(
			modeRenameBoard, m.boards[m.pickerIndex].Title,
			"Board title")
	// toggle archive
	case key.Matches(msg, keys.ToggleArchive):
		if ok := m.ensurePickerSelection(); !ok {
			return m, nil
		}
		if ok := m.toggleBoardArchive(m.pickerIndex); ok {
			m.clampPickerSelection()
			m.persist()
		}
	// toggle show archived
	case key.Matches(msg, keys.ToggleShowArchived):
		m.showArchived = !m.showArchived
		if !m.showArchived {
			m.clampPickerSelection()
		}

	case key.Matches(msg, keys.DeleteBoard):
		if ok := m.ensurePickerSelection(); !ok {
			return m, nil
		}
		if len(m.boards) <= 1 {
			m.setError("can't delete last board")
			return m, nil
		}
		m.mode = modeConfirmDeleteBoard

	case key.Matches(msg, keys.SelectRecentBoard):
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
