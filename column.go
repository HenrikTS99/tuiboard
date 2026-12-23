package main

import (
	"slices"
)

type Column struct {
	Title     string
	Tasks     []Task
	Collapsed bool       `json:"collapsed,omitempty"`
	Role      columnRole `json:"role,omitempty"` // "mark": move task here on space, "park": move task on backspace
	Color     string
}

type columnRole string

const (
	roleMark columnRole = "mark"
	rolePark columnRole = "park"
	roleNone columnRole = ""
)

func createColumn(title, color string) Column {
	return Column{Title: title, Color: color}
}

func (b *Board) addColumn(title string, colIndex int) int {
	if colIndex < 0 || colIndex >= len(b.Columns) {
		return -1
	}
	colorCode := b.getColorCode(colIndex)
	column := createColumn(title, colorCode)
	b.Columns = slices.Insert(b.Columns, colIndex+1, column)
	return colIndex + 1
}

func (b *Board) renameColumn(title string, colIndex int) bool {
	if colIndex < 0 || colIndex >= len(b.Columns) {
		return false
	}
	b.Columns[colIndex].Title = title
	return true
}

func (b *Board) colorColumn(colorIndex, colIndex int) {
	b.Columns[colIndex].Color = columnColors[colorIndex]
}

func (b *Board) deleteColumn(colIndex int) bool {
	if colIndex < 0 || colIndex >= len(b.Columns) {
		return false
	}
	b.Columns = append(b.Columns[:colIndex], b.Columns[colIndex+1:]...)
	return true
}

func (b *Board) moveColumn(colIndex int, dir direction) (newCol int, ok bool) {
	if colIndex < 0 || colIndex >= len(b.Columns) {
		return 0, false
	}

	columns := b.Columns
	destCol := colIndex - 1
	if dir == moveRight {
		destCol = colIndex + 1
	}
	if destCol < 0 || destCol >= len(columns) {
		return 0, false
	}
	columns[colIndex], columns[destCol] = columns[destCol], columns[colIndex]
	return destCol, true
}

func (b *Board) setRole(colIndex int, role columnRole) bool {
	if colIndex < 0 || colIndex >= len(b.Columns) {
		return false
	}
	// role already applied
	if b.Columns[colIndex].Role == role {
		return false
	}
	for i := range b.Columns {
		if i != colIndex && b.Columns[i].Role == role {
			b.Columns[i].Role = roleNone
		}
	}
	b.Columns[colIndex].Role = role
	return true
}

func (b *Board) columnIndexByRole(role columnRole) (int, bool) {
	for i, col := range b.Columns {
		if col.Role == role {
			return i, true
		}
	}
	return -1, false
}

func (b *Board) firstExpandedColumnIndex() int {
	for i := range b.Columns {
		if !b.Columns[i].Collapsed {
			return i
		}
	}
	return -1
}
