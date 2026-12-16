package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Store struct {
	Current int     `json:"current"`
	Boards  []Board `json:"boards"`
}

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
	return filepath.Join(dir, "tuiboard", "boards.json"), nil
}

// If no board saved, create standard KanBan board
func defaultStore() Store {
	return Store{
		Current: 0,
		Boards:  []Board{initialBoard("Board 1")},
	}
}

func loadStore(path string) (Store, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return defaultStore(), nil
		}
		return Store{}, err
	}

	var store Store
	if err := json.Unmarshal(data, &store); err != nil {
		return Store{}, err
	}

	return normalizeStore(store), nil
}

func normalizeStore(s Store) Store {
	if len(s.Boards) == 0 {
		s = defaultStore()
	}
	if s.Current < 0 || s.Current >= len(s.Boards) {
		s.Current = 0
	}
	return s
}

func saveStore(path string, s Store) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
