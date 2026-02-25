package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"depsniff/parser"
	"depsniff/report"
	"depsniff/scanner"

	"github.com/spf13/cobra"
)

var scanCmd = &cobra.Command{
	Use:   "scan [file]",
	Short: "Scan a dependency file for vulnerabilities",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		filePath := args[0]

		// Check if file actually exists before doing anything
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			return fmt.Errorf("file not found: %s", filePath)
		}

		// filepath.Base gets just the filename from a full path
		// e.g., "/home/user/project/package.json" → "package.json"
		fileName := filepath.Base(filePath)

		fmt.Printf(" Scanning %s...\n", fileName)

		// Parse the file into dependencies
		var deps []parser.Dependency
		var err error

		// We use the filename to decide which parser to use
		switch fileName {
		case "package.json":
			deps, err = parser.ParsePackageJson(filePath)
		default:
			return fmt.Errorf("unsupported file type: %s", fileName)
		}

		if err != nil {
			return fmt.Errorf("failed to parse file: %s", err)
		}

		if len(deps) == 0 {
			fmt.Println("No dependencies found.")
			return nil
		}

		fmt.Printf("Found %d dependencies. Checking vulnerabilities concurrently...\n", len(deps))

		// time.Now() records the current time so we can measure duration
		start := time.Now()

		// This is where all the goroutine magic happens
		results := scanner.ScanAll(deps)

		// time.Since gives us how long it took
		duration := time.Since(start).Seconds()

		// Print the full report table
		report.Print(results)

		// Print the summary line
		scanner.PrintSummary(results, duration)

		return nil
	},
}

// AddTo registers this command with the root command
// This is how Cobra knows scan is a subcommand of depsniff
func AddTo(root *cobra.Command) {
	root.AddCommand(scanCmd)
}
