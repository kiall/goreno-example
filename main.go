package main

import (
	"fmt"
	"os"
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
			fmt.Fprintln(os.Stderr, "usage: todo add <text>")
			os.Exit(1)
		}
		store.Add(os.Args[2])
		fmt.Println("Added.")
	case "list":
		store.List()
	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "usage: todo <add|list> [args]")
}
