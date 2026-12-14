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
