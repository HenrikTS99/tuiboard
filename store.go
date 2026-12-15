package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// returns the path used to persist app data
// Uses $XDG_DATA_HOME if set, else back to ~/.local/share
func dataFilePath() (string, error) {
	dir := os.Getenv("XDG_DATA_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(dir, "tuiboard", "board.json"), nil
}

func loadBoard(path string) (Board, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return initialBoard(), nil
		}
		return Board{}, err
	}
	var board Board
	if err := json.Unmarshal(data, &board); err != nil {
		return Board{}, err
	}
	return board, nil
}

func saveBoard(path string, b Board) error {
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
