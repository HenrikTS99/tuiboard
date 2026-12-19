package main

import (
	"slices"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type mode int

const (
	modeNormal mode = iota
	modeAddTask
	modeEditTask
	modeMoveTask
	modeConfirmDeleteTask
	modeAddColumn
	modeRenameColumn
	modeConfirmDeleteColumn
	modeBoardPicker
	modeAddBoard
	modeRenameBoard
	modeConfirmDeleteBoard
)

type direction int

const (
	moveLeft direction = iota
	moveRight
	moveUp
	moveDown
)

type model struct {
	recent       []string
	boards       []Board
	boardIndex   int
	showArchived bool
	pickerIndex  int // index for boardPicker
	colIndex     int
	taskIndex    int
	mode         mode
	input        textinput.Model
	storePath    string
	status       string
	statusError  bool

	baseStyle lipgloss.Style
}

func initialModel() (model, error) {
	ti := textinput.New()
	ti.Placeholder = "Task title"
	ti.CharLimit = 120
	ti.Prompt = "> "

	path, err := dataFilePath()
	if err != nil {
		return model{}, err
	}
	store, err := loadStore(path)
	if err != nil {
		return model{}, err
	}

	m := model{
		recent:      store.Recent,
		boards:      store.Boards,
		boardIndex:  store.Current,
		pickerIndex: store.Current,
		colIndex:    0,
		taskIndex:   0,
		mode:        modeNormal,
		input:       ti,
		baseStyle:   lipgloss.NewStyle(),
		storePath:   path,
	}
	m.focusFirstExpandedColumn()
	return m, nil
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m *model) persist() {
	s := Store{Current: m.boardIndex, Recent: m.recent, Boards: m.boards}
	if err := saveStore(m.storePath, s); err != nil {
		m.setError("save failed: " + err.Error())
	} else {
		m.clearStatus()
	}
}

func (m *model) board() *Board {
	return &m.boards[m.boardIndex]
}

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

// check if any visible board exists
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

// helper if view is in board picker
func (m model) inBoardPicker() bool {
	return m.mode == modeBoardPicker || m.mode == modeAddBoard || m.mode == modeRenameBoard || m.mode == modeConfirmDeleteBoard
}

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

// clamp picker selection when only viewing non-archived boards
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

func (m *model) openInput(mode mode, value, placeholder string) tea.Cmd {
	m.mode = mode
	m.input.SetValue(value)
	m.input.Placeholder = placeholder
	return m.input.Focus()
}

func (m *model) setStatus(msg string) {
	m.status = msg
	m.statusError = false
}

func (m *model) setError(msg string) {
	m.status = msg
	m.statusError = true
}

func (m *model) clearStatus() {
	m.status, m.statusError = "", false
}
