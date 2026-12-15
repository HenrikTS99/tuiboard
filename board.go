package main

type Board struct {
	Title   string
	Columns []Column
}

type Column struct {
	Title string
	Tasks []Task
}

type Task struct {
	Title,
	Description string
}

func initialBoard() Board {
	return Board{
		Title: "Board1",
		Columns: []Column{
			createColumn("Todo"),
			createColumn("In Progress"),
			createColumn("Done"),
		},
	}
}

func createColumn(title string) Column {
	return Column{
		Title: title,
		Tasks: []Task{
			createTask(title + ": task1"),
			createTask(title + ": task2"),
			createTask(title + ": task3"),
		},
	}
}

func createTask(title string) Task {
	return Task{
		Title:       title,
		Description: "desc",
	}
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
