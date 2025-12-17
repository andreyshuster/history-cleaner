package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	// Define command-line flags
	token := flag.String("token", "", "Token to search for and remove from history")
	filename := flag.String("file", "", "Path to history file (e.g., ~/.bash_history or ~/.zsh_history)")
	backup := flag.Bool("backup", true, "Create backup before modifying (default: true)")
	dryRun := flag.Bool("dry-run", false, "Show what would be removed without making changes")
	flag.Parse()

	// Validate inputs
	if *token == "" {
		fmt.Fprintln(os.Stderr, "Error: token is required")
		flag.Usage()
		os.Exit(1)
	}

	if *filename == "" {
		fmt.Fprintln(os.Stderr, "Error: file is required")
		flag.Usage()
		os.Exit(1)
	}

	// Expand home directory if needed
	if strings.HasPrefix(*filename, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting home directory: %v\n", err)
			os.Exit(1)
		}
		*filename = strings.Replace(*filename, "~", home, 1)
	}

	// Check if file exists
	if _, err := os.Stat(*filename); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "Error: file does not exist: %s\n", *filename)
		os.Exit(1)
	}

	// Create backup if requested (skip in dry-run mode)
	if *backup && !*dryRun {
		backupPath := *filename + ".bak"
		if err := copyFile(*filename, backupPath); err != nil {
			fmt.Fprintf(os.Stderr, "Error creating backup: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Backup created: %s\n", backupPath)
	}

	// Read the file
	file, err := os.Open(*filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	var cleanedLines []string
	removedCount := 0
	scanner := bufio.NewScanner(file)

	// Process each line
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, *token) {
			removedCount++
		} else {
			cleanedLines = append(cleanedLines, line)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	// Write cleaned content back to file (skip in dry-run mode)
	if !*dryRun {
		outFile, err := os.Create(*filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating output file: %v\n", err)
			os.Exit(1)
		}
		defer outFile.Close()

		writer := bufio.NewWriter(outFile)
		for _, line := range cleanedLines {
			fmt.Fprintln(writer, line)
		}
		writer.Flush()
	}

	// Print summary
	if *dryRun {
		fmt.Println("DRY RUN - No changes made")
		fmt.Printf("Would clean: %s\n", *filename)
		fmt.Printf("Would remove %d line(s) containing '%s'\n", removedCount, *token)
		fmt.Printf("Would keep %d line(s)\n", len(cleanedLines))
	} else {
		fmt.Printf("Cleaned %s\n", *filename)
		fmt.Printf("Removed %d line(s) containing '%s'\n", removedCount, *token)
		fmt.Printf("Remaining lines: %d\n", len(cleanedLines))
	}
}

// copyFile creates a copy of the source file at the destination path
func copyFile(src, dst string) error {
	input, err := os.ReadFile(src)
	if err != nil {
		return err
	}

	err = os.WriteFile(dst, input, 0644)
	if err != nil {
		return err
	}

	return nil
}
