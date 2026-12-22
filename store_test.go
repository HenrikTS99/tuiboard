package main

import (
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func TestTouchRecent(t *testing.T) {
	tests := []struct {
		name string
		// input params
		recent []string
		id     string
		// Expected values
		expect []string
	}{
		{
			name:   "Empty id string",
			recent: []string{"id1", "id2", "id3"},
			id:     "",
			expect: []string{"id1", "id2", "id3"},
		},
		{
			name:   "Update id to be first",
			recent: []string{"id1", "id2", "id3"},
			id:     "id3",
			expect: []string{"id3", "id1", "id2"},
		},
		{
			name:   "Update duplicate first id",
			recent: []string{"id1", "id2", "id3"},
			id:     "id1",
			expect: []string{"id1", "id2", "id3"},
		},
		{
			name:   "Update new id",
			recent: []string{"id1", "id2", "id3"},
			id:     "idNew",
			expect: []string{"idNew", "id1", "id2", "id3"},
		},
		{
			name:   "Update empty slice",
			recent: []string{},
			id:     "idNew",
			expect: []string{"idNew"},
		},
		{
			name:   "Update empty slice with empty id",
			recent: []string{},
			id:     "",
			expect: []string{},
		},
		{
			name:   "Slice caps at recentLimit (5)",
			recent: []string{"id1", "id2", "id3", "id4", "id5"},
			id:     "idNew",
			expect: []string{"idNew", "id1", "id2", "id3", "id4"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recentRes := touchRecent(test.recent, test.id)
			if !slices.Equal(recentRes, test.expect) {
				t.Fatalf("got %v, want %v", recentRes, test.expect)
			}
		})
	}
	// test input mutation
	t.Run("Check no input mutation", func(t *testing.T) {
		input := []string{"id1", "id2", "id3"}
		_ = touchRecent(input, "id3")
		if !slices.Equal(input, []string{"id1", "id2", "id3"}) {
			t.Fatalf("got %v, want %v", input, []string{"id1", "id2", "id3"})
		}
	})
}

func TestRemoveRecent(t *testing.T) {
	tests := []struct {
		name string
		// input params
		recent []string
		id     string
		// Expected values
		expect []string
	}{
		{
			name:   "Empty id string",
			recent: []string{"id1", "id2", "id3"},
			id:     "",
			expect: []string{"id1", "id2", "id3"},
		},
		{
			name:   "Remove first id",
			recent: []string{"id1", "id2", "id3"},
			id:     "id1",
			expect: []string{"id2", "id3"},
		},
		{
			name:   "Remove last id",
			recent: []string{"id1", "id2", "id3"},
			id:     "id3",
			expect: []string{"id1", "id2"},
		},
		{
			name:   "Remove id not in Recent",
			recent: []string{"id1", "id2", "id3"},
			id:     "idNew",
			expect: []string{"id1", "id2", "id3"},
		},
		{
			name:   "Remove from empty slice",
			recent: []string{},
			id:     "idNew",
			expect: []string{},
		},
		{
			name:   "Remove duplicate id",
			recent: []string{"id1", "id1", "id2", "id1"},
			id:     "id1",
			expect: []string{"id2"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recentRes := removeRecent(test.recent, test.id)
			if !slices.Equal(recentRes, test.expect) {
				t.Fatalf("got %v, want %v", recentRes, test.expect)
			}
		})
	}
	// test input mutation
	t.Run("Check no input mutation", func(t *testing.T) {
		input := []string{"id1", "id2", "id3"}
		_ = removeRecent(input, "id3")
		if !slices.Equal(input, []string{"id1", "id2", "id3"}) {
			t.Fatalf("got %v, want %v", input, []string{"id1", "id2", "id3"})
		}
	})
}

func TestNormalizeStore(t *testing.T) {
	t.Run("Empty store returns default store", func(t *testing.T) {
		got := normalizeStore(Store{})
		if len(got.Boards) != 1 {
			t.Fatalf("got board length %d, want %d", len(got.Boards), 1)
		}
		if got.Current != 0 {
			t.Fatalf("got current board index %d, want %d", got.Current, 0)
		}
		if len(got.Recent) != 1 {
			t.Fatalf("got recent board length %d, want %d", len(got.Recent), 1)
		}
		if got.Recent[0] != got.Boards[0].ID {
			t.Fatalf("got recent board id %s, want %s", got.Recent[0], got.Boards[0].ID)
		}
	})

	t.Run("Invalid negative Current clamps to 0", func(t *testing.T) {
		got := normalizeStore(Store{
			Current: -1,
			Recent:  []string{"board1ID"},
			Boards:  []Board{{ID: "board1ID", Title: "Board1"}},
		})
		if got.Current != 0 {
			t.Fatalf("got current board index %d, want %d", got.Current, 0)
		}
	})

	t.Run("Current index out of bounds clamp to 0", func(t *testing.T) {
		got := normalizeStore(Store{
			Current: 5,
			Recent:  []string{"board1ID"},
			Boards: []Board{
				{ID: "board1ID", Title: "Board1"},
				{ID: "board2ID", Title: "Board2"},
			},
		})
		if got.Current != 0 {
			t.Fatalf("got current board index %d, want %d", got.Current, 0)
		}
	})

	// test Recent store normalizing
	tests := []struct {
		name       string
		store      Store
		wantRecent []string
	}{
		{
			name: "Remove duplicates from recent",
			store: Store{
				Current: 0,
				Recent:  []string{"id1", "id2", "id1", "id1"},
				Boards: []Board{
					{ID: "id1", Title: "B1"},
					{ID: "id2", Title: "B2"},
				},
			},
			wantRecent: []string{"id1", "id2"},
		},
		{
			name: "Update active board to be first recent board",
			store: Store{
				Current: 3,
				Recent:  []string{"id1", "id2", "id3", "id4"},
				Boards: []Board{
					{ID: "id1", Title: "B1"},
					{ID: "id2", Title: "B2"},
					{ID: "id3", Title: "B3"},
					{ID: "id4", Title: "B4"},
				},
			},
			wantRecent: []string{"id4", "id1", "id2", "id3"},
		},
		{
			name: "Recent slice is capped at 5",
			store: Store{
				Current: 0,
				Recent:  []string{"id1", "id2", "id3", "id4", "id5", "id6"},
				Boards: []Board{
					{ID: "id1", Title: "B1"},
					{ID: "id2", Title: "B2"},
					{ID: "id3", Title: "B3"},
					{ID: "id4", Title: "B4"},
					{ID: "id5", Title: "B5"},
					{ID: "id6", Title: "B6"},
				},
			},
			wantRecent: []string{"id1", "id2", "id3", "id4", "id5"},
		},
		{
			name: "Remove invalid IDs from recent",
			store: Store{
				Current: 0,
				Recent:  []string{"id1", "id2", "id3", "id4"},
				Boards: []Board{
					{ID: "id1", Title: "B1"},
					{ID: "id2", Title: "B2"},
				},
			},
			wantRecent: []string{"id1", "id2"},
		},
		{
			name: "Remove empty IDs from recent",
			store: Store{
				Current: 0,
				Recent:  []string{"id1", "", "", "", "id2"},
				Boards: []Board{
					{ID: "id1", Title: "B1"},
					{ID: "id2", Title: "B2"},
				},
			},
			wantRecent: []string{"id1", "id2"},
		},
		{
			name: "Active board missing from recent",
			store: Store{
				Current: 1,
				Recent:  []string{"id1"},
				Boards: []Board{
					{ID: "id1", Title: "B1"},
					{ID: "id2", Title: "B2"},
				},
			},
			wantRecent: []string{"id2", "id1"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := normalizeStore(test.store)
			if !slices.Equal(got.Recent, test.wantRecent) {
				t.Fatalf("got %v, want %v", got.Recent, test.wantRecent)
			}
		})
	}
}

func TestSaveStoreRoundTrip(t *testing.T) {
	store := Store{
		Current: 0,
		Recent:  []string{"id1"},
		Boards:  []Board{{ID: "id1", Title: "B1"}},
	}
	dir := t.TempDir()
	filePath := filepath.Join(dir, "nested", "boards.json")
	if err := saveStore(filePath, store); err != nil {
		t.Fatalf("saveStore: %v", err)
	}

	got, err := loadStore(filePath)
	if err != nil {
		t.Fatalf("loadStore: %v", err)
	}

	if !reflect.DeepEqual(store, got) {
		t.Fatalf("got %#v, want %#v", got, store)
	}
}

func TestLoadStoreMissingFile(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "missing.json")
	got, err := loadStore(filePath)
	if err != nil {
		t.Fatalf("loadStore: %v", err)
	}
	if len(got.Boards) != 1 {
		t.Fatalf("loadStore: Expected %d Boards, got %d", 1, len(got.Boards))
	}
	if got.Current != 0 {
		t.Fatalf("loadStore: Expected Current to be %d, got %d", 0, got.Current)
	}
	if len(got.Recent) != 1 {
		t.Fatalf("recent len: got %d, want %d", len(got.Recent), 1)
	}
	if got.Recent[0] != got.Boards[0].ID {
		t.Fatalf("loadStore: Expected Recent to be id %s, got %s", got.Boards[0].ID, got.Recent[0])
	}
}
