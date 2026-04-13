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
			fmt.Fprintln(os.Stderr, "usage: todo add <text> [--priority N]")
			os.Exit(1)
		}
		text, pri := parseAdd(os.Args[2:])
		store.Add(text, pri)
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
	case "remove":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: todo remove <number>")
			os.Exit(1)
		}
		n, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, "invalid number")
			os.Exit(1)
		}
		if err := store.Remove(n); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("Removed.")
	case "search":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: todo search <query>")
			os.Exit(1)
		}
		store.Search(os.Args[2])
	default:
		printUsage()
		os.Exit(1)
	}
}

func parseAdd(args []string) (string, int) {
	text := args[0]
	pri := 0
	for i := 1; i < len(args); i++ {
		if args[i] == "--priority" && i+1 < len(args) {
			pri, _ = strconv.Atoi(args[i+1])
			i++
		}
	}
	return text, pri
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "usage: todo <add|list|done|remove|search> [args]")
}
