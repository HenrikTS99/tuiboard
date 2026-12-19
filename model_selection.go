package main

import "slices"

// clamp task/column selection
func (m *model) clampSelection() {
	// clamp colIndex
	cols := m.board().Columns
	if len(cols) == 0 {
		m.colIndex, m.taskIndex = 0, 0
		return
	}
	if m.colIndex < 0 {
		m.colIndex = 0
	}
	if m.colIndex >= len(cols) {
		m.colIndex = len(cols) - 1
	}

	// clamp taskIndex
	tasks := cols[m.colIndex].Tasks
	if len(tasks) == 0 {
		m.taskIndex = 0
		return
	}
	if m.taskIndex >= len(tasks) {
		m.taskIndex = len(tasks) - 1
	}
	if m.taskIndex < 0 {
		m.taskIndex = 0
	}
}

// keep pickerIndex pointing at a visible board
func (m *model) clampPickerSelection() {
	visible := m.visibleBoardIndexes()
	if len(visible) == 0 {
		m.pickerIndex = 0
		return
	}
	if slices.Contains(visible, m.pickerIndex) {
		return
	}
	// get closest visible board to index
	best := visible[0]
	for _, idx := range visible {
		if idx > m.pickerIndex {
			break
		}
		best = idx
	}
	m.pickerIndex = best
}

func (m *model) focusFirstExpandedColumn() {
	m.colIndex = max(m.board().firstExpandedColumnIndex(), 0)
	m.taskIndex = 0
}
