package main

import "charm.land/bubbles/v2/key"

type KeyMap struct {
	Quit, ForceQuit, Up, Down, Left, Right,
	MoveTaskUp, MoveTaskDown, MoveTaskLeft, MoveTaskRight, JumpColumn,
	AdvanceTask, MoveTaskMode,
	MoveColumnLeft, MoveColumnRight,
	AddTask, EditTask, DeleteTask,
	AddColumn, Rename, ToggleCollapse, ColorColumn, DeleteColumn,
	SetSpaceTarget, SetBackspaceTarget,
	SendToSpaceTarget, SendToBackspaceTarget,
	BoardPicker,
	Help,
	Cancel, Confirm,
	CancelDelete, ConfirmDelete,
	AddBoard, DeleteBoard, SelectRecentBoard, ToggleArchive, ToggleShowArchived key.Binding
}

var keys = KeyMap{
	// common
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q/ctrl+c", "quit"),
	),
	ForceQuit: key.NewBinding(
		key.WithKeys("ctrl+c"),
		key.WithHelp("ctrl+c", "quit"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "help"),
	),

	// select task
	Up: key.NewBinding(
		key.WithKeys("k", "up"),
		key.WithHelp("k", "move up"),
	),
	Down: key.NewBinding(
		key.WithKeys("j", "down"),
		key.WithHelp("j", "move down"),
	),
	Left: key.NewBinding(
		key.WithKeys("h", "left"),
		key.WithHelp("h", "left"),
	),
	Right: key.NewBinding(
		key.WithKeys("l", "right"),
		key.WithHelp("l", "right"),
	),
	// move task
	MoveTaskUp: key.NewBinding(
		key.WithKeys("K", "shift+up"),
		key.WithHelp("K", "move task up"),
	),
	MoveTaskDown: key.NewBinding(
		key.WithKeys("J", "shift+down"),
		key.WithHelp("J", "move task down"),
	),
	MoveTaskLeft: key.NewBinding(
		key.WithKeys("H", "shift+left"),
		key.WithHelp("H", "move task left"),
	),
	MoveTaskRight: key.NewBinding(
		key.WithKeys("L", "shift+right"),
		key.WithHelp("L", "move task right"),
	),
	AdvanceTask: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "advance task"),
	),
	MoveTaskMode: key.NewBinding(
		key.WithKeys("m"),
		key.WithHelp("m", "move task mode"),
	),
	JumpColumn: key.NewBinding(
		key.WithKeys("1", "2", "3", "4", "5", "6", "7", "8", "9"),
		key.WithHelp("1-9", "jump to column"),
	),

	// move column
	MoveColumnLeft: key.NewBinding(
		key.WithKeys("<"),
		key.WithHelp("<", "move column left"),
	),
	MoveColumnRight: key.NewBinding(
		key.WithKeys(">"),
		key.WithHelp(">", "move column right"),
	),

	// add, edit, delete tasks
	AddTask: key.NewBinding(
		key.WithKeys("a"),
		key.WithHelp("a", "add task"),
	),
	EditTask: key.NewBinding(
		key.WithKeys("e"),
		key.WithHelp("e", "edit task"),
	),
	DeleteTask: key.NewBinding(
		key.WithKeys("d"),
		key.WithHelp("d", "delete task"),
	),

	// add, rename, collapse, delete columns
	AddColumn: key.NewBinding(
		key.WithKeys("c"),
		key.WithHelp("c", "add column"),
	),
	Rename: key.NewBinding(
		key.WithKeys("r"),
		key.WithHelp("r", "rename"),
	),
	ToggleCollapse: key.NewBinding(
		key.WithKeys("x"),
		key.WithHelp("x", "collapse column"),
	),
	ColorColumn: key.NewBinding(
		key.WithKeys("C"),
		key.WithHelp("C", "color column"),
	),
	DeleteColumn: key.NewBinding(
		key.WithKeys("D"),
		key.WithHelp("D", "delete column"),
	),

	// targets
	SetSpaceTarget: key.NewBinding(
		key.WithKeys("M"),
		key.WithHelp("M", "set space target"),
	),
	SetBackspaceTarget: key.NewBinding(
		key.WithKeys("P"),
		key.WithHelp("P", "set backspace target"),
	),
	SendToSpaceTarget: key.NewBinding(
		key.WithKeys("space"),
		key.WithHelp("space", "send task"),
	),
	SendToBackspaceTarget: key.NewBinding(
		key.WithKeys("backspace"),
		key.WithHelp("backspace", "send task"),
	),

	// board picker
	BoardPicker: key.NewBinding(
		key.WithKeys("b"),
		key.WithHelp("b", "boards"),
	),

	// color picker
	Confirm: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "confirm"),
	),
	Cancel: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "cancel"),
	),
	ConfirmDelete: key.NewBinding(
		key.WithKeys("enter", "y", "Y"),
		key.WithHelp("y/enter", "delete"),
	),
	CancelDelete: key.NewBinding(
		key.WithKeys("esc", "n", "N"),
		key.WithHelp("n/esc", "cancel"),
	),

	// board picker
	AddBoard: key.NewBinding(
		key.WithKeys("a"),
		key.WithHelp("a", "add board"),
	),
	DeleteBoard: key.NewBinding(
		key.WithKeys("d"),
		key.WithHelp("d", "delete board"),
	),
	ToggleArchive: key.NewBinding(
		key.WithKeys("x"),
		key.WithHelp("x", "toggle archive"),
	),
	ToggleShowArchived: key.NewBinding(
		key.WithKeys("v"),
		key.WithHelp("v", "show archived"),
	),
	SelectRecentBoard: key.NewBinding(
		key.WithKeys("1", "2", "3", "4", "5"),
		key.WithHelp("1-5", "select board"),
	),
}
