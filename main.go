package main

import (
	"fmt"
	"os"

	"depsniff/cmd"

	"github.com/spf13/cobra"
)

func main() {
	// rootCmd is the base command — just running `depsniff` with no subcommands
	rootCmd := &cobra.Command{
		Use:   "depsniff",
		Short: "A dependency vulnerability scanner",
		Long:  "DepSniff scans your dependency files and checks for known vulnerabilities using the OSV database.",
	}

	// Register the scan subcommand
	cmd.AddTo(rootCmd)

	// Execute runs whatever command the user typed
	// If something goes wrong, print the error and exit with code 1
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
