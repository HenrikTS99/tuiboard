package main

import (
	"charm.land/bubbles/v2/help"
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
	modeColorColumn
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
	help         help.Model
	recent       []string
	boards       []Board
	boardIndex   int
	showArchived bool
	pickerIndex  int // index for boardPicker
	colorIndex   int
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
		help:        help.New(),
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

// helper if view is in board picker
func (m model) inBoardPicker() bool {
	return m.mode == modeBoardPicker || m.mode == modeAddBoard || m.mode == modeRenameBoard || m.mode == modeConfirmDeleteBoard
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
