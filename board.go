package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"slices"
	"time"
)

type Board struct {
	ID       string `json:"id"`
	Title    string
	Columns  []Column
	Archived bool
}

type Column struct {
	Title     string
	Tasks     []Task
	Collapsed bool       `json:"collapsed,omitempty"`
	Role      columnRole `json:"role,omitempty"` // "mark": move task here on space, "park": move task on backspace
}

type Task struct {
	Title,
	Description string
}

type columnRole string

const (
	roleMark columnRole = "mark"
	rolePark columnRole = "park"
	roleNone columnRole = ""
)

func createBoard(title string) Board {
	return Board{
		ID:    newBoardID(),
		Title: title,
		Columns: []Column{
			{Title: "Not Now", Role: rolePark, Collapsed: true},
			createColumn("Todo"),
			createColumn("In Progress"),
			{Title: "Done", Role: roleMark, Collapsed: true},
		},
	}
}

func newBoardID() string {
	var b [8]byte
	// add random bytes in b
	if _, err := rand.Read(b[:]); err != nil {
		// fallback: nanoseconds timestamp
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:]) // convert random bytes to 16-char hex string
}

func (b *Board) rename(title string) {
	b.Title = title
}

func (b *Board) taskCount() int {
	tasks := 0
	for _, col := range b.Columns {
		tasks += len(col.Tasks)
	}
	return tasks
}

func createColumn(title string) Column {
	return Column{Title: title}
}

// tasks
func (b *Board) moveTask(colIndex, taskIndex int, dir direction) (newCol, newTask int, ok bool) {
	if !b.validTaskIndex(colIndex, taskIndex) {
		return 0, 0, false
	}
	tasks := b.Columns[colIndex].Tasks
	last := len(tasks) - 1

	switch dir {
	case moveLeft, moveRight:
		destCol := colIndex - 1
		if dir == moveRight {
			destCol = colIndex + 1
		}
		if destCol < 0 {
			destCol = len(b.Columns) - 1
		} else if destCol >= len(b.Columns) {
			destCol = 0
		}
		if destCol == colIndex {
			return 0, 0, false
		}

		task := tasks[taskIndex]
		b.Columns[destCol].Tasks = append(b.Columns[destCol].Tasks, task)
		b.deleteTask(colIndex, taskIndex)
		return destCol, len(b.Columns[destCol].Tasks) - 1, true

	case moveUp:
		if len(tasks) <= 1 {
			return 0, 0, false
		}
		if taskIndex == 0 {
			b.Columns[colIndex].Tasks = append(tasks[1:], tasks[0])
			return colIndex, last, true
		}
		// switch pos, go reads both values before writing: no temp var needed
		tasks[taskIndex], tasks[taskIndex-1] = tasks[taskIndex-1], tasks[taskIndex]
		return colIndex, taskIndex - 1, true

	case moveDown:
		if len(tasks) <= 1 {
			return 0, 0, false
		}
		if taskIndex == last {
			// wraps last task to the front of the column
			b.Columns[colIndex].Tasks = append([]Task{tasks[last]}, tasks[:last]...)
			return colIndex, 0, true
		}
		// switch pos
		tasks[taskIndex], tasks[taskIndex+1] = tasks[taskIndex+1], tasks[taskIndex]
		return colIndex, taskIndex + 1, true

	}
	return 0, 0, false
}

func (b *Board) moveTaskToColumn(colIndex, taskIndex, targetCol int) (newCol, newTask int, ok bool) {
	if !b.validTaskIndex(colIndex, taskIndex) || colIndex == targetCol {
		return 0, 0, false
	}
	if targetCol < 0 || targetCol >= len(b.Columns) {
		return 0, 0, false
	}
	task := b.Columns[colIndex].Tasks[taskIndex]
	b.Columns[targetCol].Tasks = append(b.Columns[targetCol].Tasks, task)
	b.deleteTask(colIndex, taskIndex)
	return targetCol, len(b.Columns[targetCol].Tasks) - 1, true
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

func (b *Board) addTask(title string, colIndex int) int {
	if colIndex < 0 || colIndex >= len(b.Columns) {
		return -1
	}

	task := Task{
		Title:       title,
		Description: "desc",
	}
	b.Columns[colIndex].Tasks = append(b.Columns[colIndex].Tasks, task)
	return len(b.Columns[colIndex].Tasks) - 1
}

func (b *Board) editTask(title string, colIndex, taskIndex int) bool {
	if !b.validTaskIndex(colIndex, taskIndex) || title == "" {
		return false
	}
	b.Columns[colIndex].Tasks[taskIndex].Title = title
	return true
}

func (b *Board) deleteTask(colIndex, taskIndex int) bool {
	if !b.validTaskIndex(colIndex, taskIndex) {
		return false
	}
	tasks := b.Columns[colIndex].Tasks
	// delete task in taskIndex
	b.Columns[colIndex].Tasks = append(tasks[:taskIndex], tasks[taskIndex+1:]...)
	return true
}

func (b *Board) validTaskIndex(colIndex, taskIndex int) bool {
	if colIndex < 0 || colIndex >= len(b.Columns) {
		return false
	}
	tasks := b.Columns[colIndex].Tasks
	return taskIndex >= 0 && taskIndex < len(tasks)
}

// columns
func (b *Board) addColumn(title string, colIndex int) int {
	if colIndex < 0 || colIndex >= len(b.Columns) {
		return -1
	}
	column := Column{
		Title: title,
	}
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

func (b *Board) deleteColumn(colIndex int) bool {
	if colIndex < 0 || colIndex >= len(b.Columns) {
		return false
	}
	b.Columns = append(b.Columns[:colIndex], b.Columns[colIndex+1:]...)
	return true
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
