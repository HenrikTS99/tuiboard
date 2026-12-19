package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

type Board struct {
	ID       string `json:"id"`
	Title    string
	Columns  []Column
	Archived bool
}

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
