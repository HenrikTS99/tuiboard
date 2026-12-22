package main

import (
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
