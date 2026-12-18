package main

import (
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
	boards      []Board
	boardIndex  int
	pickerIndex int // index for boardPicker
	colIndex    int
	taskIndex   int
	mode        mode
	input       textinput.Model
	storePath   string
	status      string
	statusError bool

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
	s := Store{Current: m.boardIndex, Boards: m.boards}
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
	m.focusFirstExpandedColumn()
	return true
}

func (m *model) deleteBoard(boardIndex int) bool {
	if boardIndex < 0 || boardIndex >= len(m.boards) {
		return false
	}
	m.boards = append(m.boards[:boardIndex], m.boards[boardIndex+1:]...)
	return true
}

// helper if view is in board picker
func (m model) inBoardPicker() bool {
	return m.mode == modeBoardPicker || m.mode == modeAddBoard || m.mode == modeRenameBoard || m.mode == modeConfirmDeleteBoard
}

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
