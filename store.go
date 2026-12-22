package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
)

const recentLimit = 5

type Store struct {
	Current int      `json:"current"`
	Recent  []string `json:"recent"`
	Boards  []Board  `json:"boards"`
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

// If no boards saved, create standard KanBan board
func defaultStore() Store {
	board := createBoard("Board 1")
	return Store{
		Current: 0,
		Recent:  []string{board.ID},
		Boards:  []Board{board},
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
	// if no board, initialize default store
	if len(s.Boards) == 0 {
		s = defaultStore()
	}
	if s.Current < 0 || s.Current >= len(s.Boards) {
		s.Current = 0
	}

	// map of valid IDs
	valid := map[string]bool{}
	for _, b := range s.Boards {
		valid[b.ID] = true
	}
	recent := make([]string, 0, len(s.Recent))
	// add valid IDs to recent (remove duplicates, empty IDs)
	for _, id := range s.Recent {
		if id != "" && valid[id] && !slices.Contains(recent, id) {
			recent = append(recent, id)
		}
	}
	s.Recent = recent
	// active board must always be first recent board
	s.Recent = touchRecent(s.Recent, s.Boards[s.Current].ID)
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

func touchRecent(recent []string, id string) []string {
	if id == "" {
		return recent
	}

	recent = slices.Clone(recent)

	// first remove id if in recent
	if i := slices.Index(recent, id); i != -1 {
		recent = slices.Delete(recent, i, i+1)
	}
	// add id to beginning of slice
	recent = append([]string{id}, recent...)
	// trim if bigger than max
	if len(recent) > recentLimit {
		recent = recent[:recentLimit]
	}
	return recent
}

func removeRecent(recent []string, id string) []string {
	recent = slices.Clone(recent)
	return slices.DeleteFunc(recent, func(v string) bool {
		return v == id // remove elements where true
	})
}
