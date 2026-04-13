package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// Item represents a single todo entry.
type Item struct {
	Text string `json:"text"`
	Done bool   `json:"done"`
}

// Store persists todo items to a JSON file.
type Store struct {
	path string
}

// NewStore returns a store backed by the given file path.
func NewStore(path string) *Store {
	return &Store{path: path}
}

// Add appends a new item.
func (s *Store) Add(text string) {
	items := s.load()
	items = append(items, Item{Text: text})
	s.save(items)
}

// Done marks the item at position n (1-based) as completed.
func (s *Store) Done(n int) error {
	items := s.load()
	if n < 1 || n > len(items) {
		return fmt.Errorf("no item %d", n)
	}
	items[n-1].Done = true
	s.save(items)
	return nil
}

// List prints all items to stdout.
func (s *Store) List() {
	items := s.load()
	if len(items) == 0 {
		fmt.Println("No todos yet.")
		return
	}
	for i, it := range items {
		mark := " "
		if it.Done {
			mark = "x"
		}
		fmt.Printf("[%s] %d. %s\n", mark, i+1, it.Text)
	}
}

func (s *Store) load() []Item {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return nil
	}
	var items []Item
	if err := json.Unmarshal(data, &items); err != nil {
		return nil
	}
	return items
}

func (s *Store) save(items []Item) {
	data, _ := json.MarshalIndent(items, "", "  ")
	os.WriteFile(s.path, data, 0o644)
}
