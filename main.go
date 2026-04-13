package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	store := NewStore("todos.json")

	switch os.Args[1] {
	case "add":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: todo add <text> [priority]")
			os.Exit(1)
		}
		pri := 0
		if len(os.Args) >= 4 {
			pri, _ = strconv.Atoi(os.Args[3])
		}
		store.Add(os.Args[2], pri)
		fmt.Println("Added.")
	case "list":
		store.List()
	case "done":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: todo done <number>")
			os.Exit(1)
		}
		n, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, "invalid number")
			os.Exit(1)
		}
		if err := store.Done(n); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("Marked as done.")
	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "usage: todo <add|list|done> [args]")
}
