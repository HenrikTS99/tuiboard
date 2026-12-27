package main

import (
	"fmt"

	"charm.land/bubbles/v2/key"
	"charm.land/lipgloss/v2"
)

func mergedHelp(label, desc string, bs ...key.Binding) key.Binding {
	all := make([]string, 0, len(bs))
	for _, b := range bs {
		all = append(all, b.Keys()...)
	}
	return key.NewBinding(key.WithKeys(all...), key.WithHelp(label, desc))
}

func (m model) helpView() string {
	row := func(bs ...key.Binding) string { return m.help.ShortHelpView(bs) }
	if !m.help.ShowAll {
		return row(keys.Help, keys.Quit)
	}

	switch m.mode {
	case modeNormal:
		categoryStr := func(label string) string { return categoryStyle.Render(label) }
		return lipgloss.JoinVertical(lipgloss.Left,
			categoryStr("tasks:")+row(
				mergedHelp("a/e/d", "add/edit/delete", keys.AddTask, keys.EditTask, keys.DeleteTask),
				mergedHelp("H/J/K/L", "move task", keys.MoveTaskUp, keys.MoveTaskDown, keys.MoveTaskLeft, keys.MoveTaskRight),
				keys.AdvanceTask, keys.MoveTaskMode,
			),
			categoryStr("columns:")+row(
				mergedHelp("c/r/x/C/D", "new/rename/collapse/color/delete", keys.AddColumn, keys.Rename, keys.ToggleCollapse, keys.ColorColumn, keys.DeleteColumn),
				mergedHelp("</>", "move column", keys.MoveColumnLeft, keys.MoveColumnRight),
			),
			categoryStr("targets:")+row(
				keys.SetSpaceTarget, keys.SetBackspaceTarget,
				keys.SendToSpaceTarget, keys.SendToBackspaceTarget,
			),
			categoryStr("nav:")+row(
				mergedHelp("h/j/k/l", "move", keys.Up, keys.Down, keys.Left, keys.Right),
				keys.JumpColumn, keys.BoardPicker, keys.Help, keys.Quit,
			),
		)
	case modeColorColumn:
		return lipgloss.JoinVertical(lipgloss.Left,
			row(
				mergedHelp("j/k", "move", keys.Up, keys.Down),
				keys.Cancel, keys.Confirm,
			),
			row(
				keys.Help, keys.Quit,
			),
		)
	case modeBoardPicker:
		return lipgloss.JoinVertical(lipgloss.Left,
			row(
				mergedHelp("j/k", "move", keys.Up, keys.Down),
				mergedHelp(
					fmt.Sprintf("1-%d/enter", min(len(m.recentBoardIndexes()), recentLimit)),
					"select", keys.SelectRecentBoard, keys.Confirm),
				keys.ToggleArchive, keys.ToggleShowArchived,
			),
			row(
				keys.AddBoard, keys.Rename, keys.DeleteBoard,
				mergedHelp("esc", "close", keys.Cancel),
			),
			row(keys.Help, keys.Quit),
		)
	}
	return ""
}

// help message builders
func promptFooter(label, help string) string {
	return labelStyle.Render(label) + "\n\n" + help
}

func (m model) formFooter(label string) string {
	return labelStyle.Render(label) + "\n" +
		m.input.View() + "\n\n" +
		m.help.ShortHelpView([]key.Binding{
			keys.Confirm, keys.Cancel, keys.ForceQuit,
		})
}

func (m model) confirmFooter(label string) string {
	return promptFooter(label, m.help.ShortHelpView([]key.Binding{
		keys.ConfirmDelete, keys.CancelDelete, keys.Quit,
	}))
}

func (m model) moveTaskFooter() string {
	limit := min(len(m.board().Columns), 9)
	taskName := m.board().Columns[m.colIndex].Tasks[m.taskIndex].Title
	return promptFooter(
		fmt.Sprintf("Move task '%s' to column 1-%d", taskName, limit),
		m.help.ShortHelpView([]key.Binding{
			mergedHelp(fmt.Sprintf("1-%d", limit), "move", keys.JumpColumn),
			keys.Cancel,
			keys.Quit,
		}),
	)
}
