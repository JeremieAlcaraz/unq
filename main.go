package main

import (
	"errors"
	"fmt"
	"os"

	"unq/internal/unq"
)

const (
	exitUsage            = 2
	exitPathNotFound     = 3
	exitInvalidAppBundle = 4
	exitOperationFailed  = 5
)

func main() {
	code := run(os.Args[1:])
	os.Exit(code)
}

func run(args []string) int {
	if len(args) != 1 {
		printUsage()
		return exitUsage
	}

	target := args[0]
	if err := unq.ValidateAppPath(target); err != nil {
		fmt.Fprintf(os.Stderr, "✗ %v\n", err)
		if errors.Is(err, os.ErrNotExist) {
			return exitPathNotFound
		}
		if errors.Is(err, unq.ErrInvalidAppPath) {
			return exitInvalidAppBundle
		}
		return exitUsage
	}

	if err := unq.RemoveQuarantine(target); err != nil {
		fmt.Fprintf(os.Stderr, "✗ impossible de supprimer la quarantaine: %v\n", err)
		return exitOperationFailed
	}

	fmt.Printf("✓ quarantaine supprimée: %s\n", target)
	return 0
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "Usage: unq /path/to/App.app")
}
