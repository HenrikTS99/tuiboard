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
)

type model struct {
	board     Board
	colIndex  int
	taskIndex int
	mode      mode
	input     textinput.Model

	baseStyle lipgloss.Style
}

func initialModel() model {
	ti := textinput.New()
	ti.Placeholder = "Task title"
	ti.CharLimit = 120
	ti.Prompt = "> "

	return model{
		board:     initialBoard(),
		colIndex:  0,
		taskIndex: 0,
		mode:      modeNormal,
		input:     ti,
		baseStyle: lipgloss.NewStyle(),
	}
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
		case modeAddTask, modeEditTask:
			return m.updateForm(msg)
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
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit

	case "up", "k":
		if m.taskIndex > 0 {
			m.taskIndex--
		}
	case "down", "j":
		if m.taskIndex < len(m.board.Columns[m.colIndex].Tasks)-1 {
			m.taskIndex++
		}
	case "left", "h":
		if m.colIndex > 0 {
			m.colIndex--
		}
	case "right", "l":
		if m.colIndex < len(m.board.Columns)-1 {
			m.colIndex++
		}

	case "a":
		m.mode = modeAddTask
		m.input.SetValue("")
		return m, m.input.Focus()

	case "e":
		tasks := m.board.Columns[m.colIndex].Tasks
		if len(tasks) == 0 || m.taskIndex >= len(tasks) {
			return m, nil
		}
		m.mode = modeEditTask
		m.input.SetValue(m.board.Columns[m.colIndex].Tasks[m.taskIndex].Title)
		return m, m.input.Focus()
	}
	return m, nil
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
			}
		case modeEditTask:
			m.board.editTask(title, m.colIndex, m.taskIndex)
		}
		m.mode = modeNormal
		m.input.Blur()
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v", err)
		os.Exit(1)
	}
}
