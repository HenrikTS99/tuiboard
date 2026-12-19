package main

import "slices"

func (m *model) switchToBoard(target int) bool {
	if target < 0 || target >= len(m.boards) {
		return false
	}
	m.boardIndex = target
	m.recent = touchRecent(m.recent, m.board().ID)
	m.focusFirstExpandedColumn()
	return true
}

func (m *model) recentBoardIndexes() []int {
	indexes := make([]int, 0, len(m.recent))
	for _, id := range m.recent {
		idx := slices.IndexFunc(m.boards, func(b Board) bool {
			return b.ID == id
		})
		if idx != -1 {
			indexes = append(indexes, idx)
		}
	}
	return indexes
}

func (m *model) visibleBoardIndexes() []int {
	nonArchived := make([]int, 0, len(m.boards))
	archived := make([]int, 0, len(m.boards))
	for i, b := range m.boards {
		if b.Archived {
			archived = append(archived, i)
		} else {
			nonArchived = append(nonArchived, i)
		}
	}
	if m.showArchived {
		return append(nonArchived, archived...)
	}
	return nonArchived
}

func (m *model) toggleBoardArchive(index int) bool {
	if index < 0 || index >= len(m.boards) {
		return false
	}
	board := &m.boards[index]
	board.Archived = !board.Archived
	return true
}

func (m *model) archivedBoardCount() int {
	n := 0
	for _, b := range m.boards {
		if b.Archived {
			n++
		}
	}
	return n
}

// ensure picker cursor points at a visible board
func (m *model) ensurePickerSelection() bool {
	m.clampPickerSelection()
	if !slices.Contains(m.visibleBoardIndexes(), m.pickerIndex) {
		m.setError("no visible boards: press v to show archived or a to add")
		return false
	}
	return true
}

func (m *model) deleteBoard(index int) bool {
	if index < 0 || index >= len(m.boards) || len(m.boards) <= 1 {
		return false
	}

	deletedID := m.boards[index].ID
	m.boards = append(m.boards[:index], m.boards[index+1:]...)

	m.boardIndex = indexAfterDelete(m.boardIndex, index, len(m.boards))
	m.pickerIndex = indexAfterDelete(m.pickerIndex, index, len(m.boards))

	m.focusFirstExpandedColumn()
	m.recent = removeRecent(m.recent, deletedID)
	m.recent = touchRecent(m.recent, m.board().ID)
	return true
}

func indexAfterDelete(i, deleted, length int) int {
	if i > deleted {
		return i - 1
	}
	if i >= length {
		return length - 1
	}
	return i
}
