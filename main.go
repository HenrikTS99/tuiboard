package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type model struct {
	board     Board
	colIndex  int
	taskIndex int

	baseStyle lipgloss.Style
}

func initialModel() model {
	return model{
		board:     initialBoard(),
		colIndex:  0,
		taskIndex: 0,
		baseStyle: lipgloss.NewStyle(),
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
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
		}
	}
	return m, nil
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v", err)
		os.Exit(1)
	}
}
