package main

import (
	"fmt"
	"os"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type mode int

const (
	modeNormal mode = iota
	modeAddTask
	modeEditTask
	modeConfirmDeleteTask
	modeAddColumn
	modeRenameColumn
	modeConfirmDeleteColumn
)

type direction int

const (
	moveLeft direction = iota
	moveRight
	moveUp
	moveDown
)

type model struct {
	board     Board
	colIndex  int
	taskIndex int
	mode      mode
	input     textinput.Model
	storePath string
	status    string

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
	board, err := loadBoard(path)
	if err != nil {
		return model{}, err
	}

	return model{
		board:     board,
		colIndex:  0,
		taskIndex: 0,
		mode:      modeNormal,
		input:     ti,
		baseStyle: lipgloss.NewStyle(),
		storePath: path,
	}, nil
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch m.mode {
		case modeNormal:
			return m.updateNormal(msg)
		case modeAddTask, modeEditTask, modeAddColumn, modeRenameColumn:
			return m.updateForm(msg)
		case modeConfirmDeleteTask, modeConfirmDeleteColumn:
			return m.updateConfirmDelete(msg)
		}
	}

	if m.mode != modeNormal {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m model) updateNormal(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	m.status = ""
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit

	// select task
	case "up", "k":
		tasks := m.board.Columns[m.colIndex].Tasks
		if len(tasks) == 0 {
			return m, nil
		}
		if m.taskIndex > 0 {
			m.taskIndex--
		} else {
			m.taskIndex = len(tasks) - 1
		}
	case "down", "j":
		tasks := m.board.Columns[m.colIndex].Tasks
		if len(tasks) == 0 {
			return m, nil
		}
		if m.taskIndex < len(tasks)-1 {
			m.taskIndex++
		} else {
			m.taskIndex = 0
		}
	case "left", "h":
		if m.colIndex > 0 {
			m.colIndex--
		} else {
			m.colIndex = len(m.board.Columns) - 1
		}
		m.taskClampIndex()
	case "right", "l":
		if m.colIndex < len(m.board.Columns)-1 {
			m.colIndex++
		} else {
			m.colIndex = 0
		}
		m.taskClampIndex()

	// move task
	case "L", "shift+right":
		if colIndex, taskIndex, ok := m.board.moveTask(m.colIndex, m.taskIndex, moveRight); ok {
			m.colIndex = colIndex
			m.taskIndex = taskIndex
			m.persist()
		}
	case "H", "shift+left":
		if colIndex, taskIndex, ok := m.board.moveTask(m.colIndex, m.taskIndex, moveLeft); ok {
			m.colIndex = colIndex
			m.taskIndex = taskIndex
			m.persist()
		}
	case "K", "shift+up":
		if colIndex, taskIndex, ok := m.board.moveTask(m.colIndex, m.taskIndex, moveUp); ok {
			m.colIndex = colIndex
			m.taskIndex = taskIndex
			m.persist()
		}
	case "J", "shift+down":
		if colIndex, taskIndex, ok := m.board.moveTask(m.colIndex, m.taskIndex, moveDown); ok {
			m.colIndex = colIndex
			m.taskIndex = taskIndex
			m.persist()
		}

	// add task
	case "a":
		m.mode = modeAddTask
		m.input.SetValue("")
		m.input.Placeholder = "Task title"
		return m, m.input.Focus()

	// edit task
	case "e":
		tasks := m.board.Columns[m.colIndex].Tasks
		if len(tasks) == 0 || m.taskIndex >= len(tasks) {
			return m, nil
		}
		m.mode = modeEditTask
		m.input.SetValue(m.board.Columns[m.colIndex].Tasks[m.taskIndex].Title)
		m.input.Placeholder = "Task title"
		return m, m.input.Focus()

	// delete task (ask for confirmation)
	case "d":
		tasks := m.board.Columns[m.colIndex].Tasks
		if len(tasks) == 0 || m.taskIndex >= len(tasks) {
			return m, nil
		}
		m.mode = modeConfirmDeleteTask
		return m, nil

	// add column
	case "c":
		m.mode = modeAddColumn
		m.input.SetValue("")
		m.input.Placeholder = "Column title"
		return m, m.input.Focus()
	// rename column
	case "r":
		if len(m.board.Columns) == 0 {
			return m, nil
		}
		m.mode = modeRenameColumn
		m.input.SetValue(m.board.Columns[m.colIndex].Title)
		m.input.Placeholder = "Column title"
		return m, m.input.Focus()
	// delete column
	case "D":
		if len(m.board.Columns) <= 1 {
			m.status = "can't delete last column"
			return m, nil
		}
		m.mode = modeConfirmDeleteColumn
		return m, nil
	}
	return m, nil
}

func (m *model) persist() {
	if err := saveBoard(m.storePath, m.board); err != nil {
		m.status = "save failed: " + err.Error()
	} else {
		m.status = ""
	}
}

func (m *model) taskClampIndex() {
	tasks := m.board.Columns[m.colIndex].Tasks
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

func (m model) updateForm(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = modeNormal
		m.input.Blur()
		return m, nil
	case "ctrl+c":
		return m, tea.Quit

	case "enter":
		title := strings.TrimSpace(m.input.Value())
		if title == "" {
			return m, nil
		}

		switch m.mode {
		case modeAddTask:
			if idx := m.board.addTask(title, m.colIndex); idx >= 0 {
				m.taskIndex = idx
				m.persist()
			}

		case modeEditTask:
			if m.board.editTask(title, m.colIndex, m.taskIndex) {
				m.persist()
			}

		case modeAddColumn:
			if idx := m.board.addColumn(title, m.colIndex); idx >= 0 {
				m.colIndex = idx
				m.taskIndex = 0
				m.persist()
			}
		case modeRenameColumn:
			if m.board.renameColumn(title, m.colIndex) {
				m.persist()
			}
		}
		m.mode = modeNormal
		m.input.Blur()
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m model) updateConfirmDelete(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "n":
		m.mode = modeNormal
		return m, nil
	case "ctrl+c":
		return m, tea.Quit

	case "enter", "y":
		switch m.mode {

		case modeConfirmDeleteTask:
			if m.board.deleteTask(m.colIndex, m.taskIndex) {
				m.taskClampIndex()
				m.persist()
			}

		case modeConfirmDeleteColumn:
			if m.board.deleteColumn(m.colIndex) {
				if m.colIndex >= len(m.board.Columns) {
					m.colIndex = len(m.board.Columns) - 1
					m.taskIndex = 0
				}
				m.taskClampIndex()
				m.persist()
			}
		}
		m.mode = modeNormal
		return m, nil
	}
	return m, nil
}

func main() {
	m, err := initialModel()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v", err)
		os.Exit(1)
	}
}
