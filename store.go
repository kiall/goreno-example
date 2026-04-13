package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

// Item represents a single todo entry.
type Item struct {
	Text     string `json:"text"`
	Done     bool   `json:"done"`
	Priority int    `json:"priority"`
}

// Store persists todo items to a JSON file.
type Store struct {
	path string
}

// NewStore returns a store backed by the given file path.
func NewStore(path string) *Store {
	return &Store{path: path}
}

// Add appends a new item with the given priority (0 = normal).
func (s *Store) Add(text string, priority int) {
	items := s.load()
	items = append(items, Item{Text: text, Priority: priority})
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

// Remove deletes the item at position n (1-based).
func (s *Store) Remove(n int) error {
	items := s.load()
	if n < 1 || n > len(items) {
		return fmt.Errorf("no item %d", n)
	}
	items = append(items[:n-1], items[n:]...)
	s.save(items)
	return nil
}

// Search prints items containing the query string (case-insensitive).
func (s *Store) Search(query string) {
	items := s.load()
	q := strings.ToLower(query)
	found := 0
	for i, it := range items {
		if strings.Contains(strings.ToLower(it.Text), q) {
			mark := " "
			if it.Done {
				mark = "x"
			}
			fmt.Printf("[%s] %d. %s\n", mark, i+1, it.Text)
			found++
		}
	}
	if found == 0 {
		fmt.Printf("No items matching %q.\n", query)
	}
}

// List prints all items to stdout, sorted by priority (highest first).
func (s *Store) List() {
	items := s.load()
	if len(items) == 0 {
		fmt.Println("No todos yet.")
		return
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].Priority > items[j].Priority
	})

	for i, it := range items {
		mark := " "
		if it.Done {
			mark = "x"
		}
		pri := ""
		if it.Priority > 0 {
			pri = fmt.Sprintf(" (priority: %d)", it.Priority)
		}
		fmt.Printf("[%s] %d. %s%s\n", mark, i+1, it.Text, pri)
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
