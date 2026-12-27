package main

import (
	"fmt"

	"charm.land/bubbles/v2/key"
	"charm.land/lipgloss/v2"
)

func (k KeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Help, k.Quit}
}

//
// func (k KeyMap) FullHelp() [][]key.Binding {
// 	return [][]key.Binding{
// 		{k.Up, k.Down, k.Left, k.Right, k.JumpColumn}, // first column
// 		{k.MoveTaskUp, k.MoveTaskDown, k.MoveTaskLeft, k.MoveColumnRight, k.AdvanceTask, k.MoveTaskMode},
// 		{k.AddTask, k.EditTask, k.DeleteTask},
// 		{k.AddColumn, k.RenameColumn, k.ToggleCollapse, k.ColorColumn, k.DeleteTask, k.MoveTaskLeft, k.MoveColumnRight},
// 		{k.SetSpaceTarget, k.SetBackspaceTarget, k.SendToSpaceTarget, k.SendToBackspaceTarget},
// 		{k.BoardPicker, k.Help, k.Quit},
// 	}
// }

func (k KeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{
			k.AddTask, k.EditTask, k.DeleteTask,
			k.AdvanceTask, k.MoveTaskMode,
			k.MoveTaskUp, k.MoveTaskDown, k.MoveTaskLeft, k.MoveTaskRight,
		},
		{
			k.AddColumn, k.Rename, k.ToggleCollapse, k.ColorColumn, k.DeleteColumn,
			k.MoveColumnLeft, k.MoveColumnRight,
		},
		{
			k.SetSpaceTarget, k.SetBackspaceTarget,
			k.SendToSpaceTarget, k.SendToBackspaceTarget,
		},
		{
			k.Up, k.Down, k.Left, k.Right,
			k.JumpColumn, k.BoardPicker, k.Help, k.Quit,
		},
	}
}

func mergedHelp(label, desc string, bs ...key.Binding) key.Binding {
	all := make([]string, 0, len(bs))
	for _, b := range bs {
		all = append(all, b.Keys()...)
	}
	return key.NewBinding(key.WithKeys(all...), key.WithHelp(label, desc))
}

func (m model) helpView() string {
	if !m.help.ShowAll {
		return m.help.View(keys)
	}

	row := func(bs ...key.Binding) string { return m.help.ShortHelpView(bs) }
	switch m.mode {
	case modeNormal:
		return lipgloss.JoinVertical(lipgloss.Left,
			"tasks: "+row(
				mergedHelp("a/e/d", "add/edit/delete", keys.AddTask, keys.EditTask, keys.DeleteTask),
				mergedHelp("H/J/K/L", "move task", keys.MoveTaskUp, keys.MoveTaskDown, keys.MoveTaskLeft, keys.MoveTaskRight),
				keys.AdvanceTask, keys.MoveTaskMode,
			),
			"columns: "+row(
				mergedHelp("c/r/x/C/D", "new/rename/collapse/color/delete", keys.AddColumn, keys.Rename, keys.ToggleCollapse, keys.ColorColumn, keys.DeleteColumn),
				mergedHelp("</>", "move column", keys.MoveColumnLeft, keys.MoveColumnRight),
			),
			"targets: "+row(
				keys.SetSpaceTarget, keys.SetBackspaceTarget,
				keys.SendToSpaceTarget, keys.SendToBackspaceTarget,
			),
			row(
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
