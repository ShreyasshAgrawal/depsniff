package scanner

import (
	"bytes"
	"depsniff/parser"
	"encoding/json"
	"fmt"
	"net/http"
)

type Result struct {
	Dependency parser.Dependency
	Vulnerable bool
	CVEs       []string
	Error      error
}

type osvrequest struct {
	Version string     `json:"version"`
	Package osvPackage `json:"package"`
}

type osvPackage struct {
	Name      string `json:"name"`
	Ecosystem string `json:"ecosystem"`
}

type osvResponse struct {
	Vulns []struct {
		ID string `json:"id"`
	} `json:"vulns"`
}

func checkdependency(dep parser.Dependency) Result {
	reqBody := osvrequest{
		Version: dep.Version,
		Package: osvPackage{
			Name:      dep.Name,
			Ecosystem: dep.Ecosystem,
		},
	}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return Result{Dependency: dep, Error: err}
	}

	resp, err := http.Post(
		"https://api.osv.dev/v1/query",
		"application/json",
		bytes.NewReader(bodyBytes),
	)
	if err != nil {
		return Result{Dependency: dep, Error: err}
	}
	defer resp.Body.Close()

	var osvresp osvResponse
	if err := json.NewDecoder(resp.Body).Decode(&osvresp); err != nil {
		return Result{
			Dependency: dep,
			Error:      err,
		}
	}

	var cves []string
	for _, v := range osvresp.Vulns {
		cves = append(cves, v.ID)
	}
	return Result{
		Dependency: dep,
		Vulnerable: len(cves) > 0,
		CVEs:       cves,
	}

}

func ScanAll(deps []parser.Dependency) []Result {
	results := make(chan Result, len(deps))
	for _, dep := range deps {
		dep := dep
		go func() {
			results <- checkdependency(dep)
		}()
	}
	var allresults []Result
	for i := 0; i < len(deps); i++ {
		allresults = append(allresults, <-results)
	}
	return allresults
}

func FormatEcosystem(fileType string) string {
	ecosystems := map[string]string{
		"package.json":     "npm",
		"requirements.txt": "PyPI",
		"go.mod":           "Go",
	}
	if eco, ok := ecosystems[fileType]; ok {
		return eco
	}
	return "npm"
}

func PrintSummary(results []Result, duration float64) {
	vulnCount := 0
	for _, r := range results {
		if r.Vulnerable {
			vulnCount++
		}
	}
	fmt.Printf("\nScanned %d dependencies in %.2fs\n", len(results), duration)
	if vulnCount > 0 {
		fmt.Printf("%d vulnerabilities found\n", vulnCount)
	} else {
		fmt.Println("✓ No vulnerabilities found")
	}
}
