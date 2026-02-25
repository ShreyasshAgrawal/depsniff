package report

import (
	"depsniff/scanner"
	"fmt"
)

const (
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorReset  = "\033[0m"
	colorBold   = "\033[1m"
)

// Print takes all scan results and prints a formatted table
func Print(results []scanner.Result) {
	fmt.Println()
	// Printf with format verbs: %-30s means left-align, 30 chars wide
	fmt.Printf("%s%-30s %-15s %-12s %s%s\n",
		colorBold, "PACKAGE", "VERSION", "STATUS", "CVEs", colorReset)
	fmt.Println("----------------------------------------------------------------------")

	for _, r := range results {
		// Switch statement in Go — cleaner than if/else chains
		switch {
		case r.Error != nil:
			fmt.Printf("%-30s %-15s %s%-12s%s\n",
				r.Dependency.Name,
				r.Dependency.Version,
				colorYellow, "ERROR", colorReset)

		case r.Vulnerable:
			// Build CVE string by joining them
			cveStr := ""
			for i, cve := range r.CVEs {
				if i > 0 {
					cveStr += ", "
				}
				// Only show first 3 CVEs so it doesn't overflow
				if i >= 3 {
					cveStr += fmt.Sprintf("+%d more", len(r.CVEs)-3)
					break
				}
				cveStr += cve
			}
			fmt.Printf("%-30s %-15s %s%-12s%s %s\n",
				r.Dependency.Name,
				r.Dependency.Version,
				colorRed, "VULNERABLE", colorReset,
				cveStr)

		default:
			fmt.Printf("%-30s %-15s %s%-12s%s\n",
				r.Dependency.Name,
				r.Dependency.Version,
				colorGreen, "CLEAN", colorReset)
		}
	}
}
