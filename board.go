package main

import (
	crand "crypto/rand"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"slices"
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
			{Title: "Not Now", Role: rolePark, Collapsed: true, Color: columnColors[0]},
			createColumn("Todo", columnColors[1]),
			createColumn("In Progress", columnColors[2]),
			{Title: "Done", Role: roleMark, Collapsed: true, Color: columnColors[3]},
		},
	}
}

func newBoardID() string {
	var b [8]byte
	// add random bytes in b
	if _, err := crand.Read(b[:]); err != nil {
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

func (b *Board) getColorCode(colIndex int) string {
	// get slice with colors used in columns in board
	existingColorCodes := []string{}
	for _, col := range b.Columns {
		if !slices.Contains(existingColorCodes, col.Color) {
			existingColorCodes = append(existingColorCodes, col.Color)
		}
	}
	// get slice with colors not yet used in columns in board
	availableColorCodes := []string{}
	for _, color := range columnColors {
		if !slices.Contains(existingColorCodes, color) {
			availableColorCodes = append(availableColorCodes, color)
		}
	}
	// all colors used, use random color that is not neighbour color.
	neighbourColors := []string{}
	if len(availableColorCodes) == 0 {
		if colIndex-1 >= 0 {
			neighbourColors = append(neighbourColors, b.Columns[colIndex-1].Color)
		}
		if colIndex+1 < len(b.Columns) {
			neighbourColors = append(neighbourColors, b.Columns[colIndex+1].Color)
		}
		availableColorCodes = []string{}
		for _, color := range columnColors {
			if !slices.Contains(neighbourColors, color) {
				availableColorCodes = append(availableColorCodes, color)
			}
		}
	}
	return availableColorCodes[rand.IntN(len(availableColorCodes))]
}
