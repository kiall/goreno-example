package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// Item represents a single todo entry.
type Item struct {
	Text string `json:"text"`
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

// List prints all items to stdout.
func (s *Store) List() {
	items := s.load()
	if len(items) == 0 {
		fmt.Println("No todos yet.")
		return
	}
	for i, it := range items {
		fmt.Printf("%d. %s\n", i+1, it.Text)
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
