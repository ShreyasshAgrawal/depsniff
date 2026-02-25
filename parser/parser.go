package parser

import (
	"encoding/json"
	"os"
	"strings"
)

type Dependency struct {
	Name      string
	Version   string
	Ecosystem string
}

type packageJSON struct {
	Dependecies    map[string]string `json:"dependencies"`
	DevDependecies map[string]string `json:"devDependencies"`
}

func ParsePackageJson(filepath string) ([]Dependency, error) {

	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}

	var pkg packageJSON
	if err := json.Unmarshal(data, &pkg); err != nil {
		return nil, err
	}

	var deps []Dependency

	for name, version := range pkg.Dependecies {
		deps = append(deps, Dependency{
			Name:      name,
			Version:   cleanVersion(version),
			Ecosystem: "npm",
		})
	}
	for name, version := range pkg.DevDependecies {
		deps = append(deps, Dependency{
			Name:      name,
			Version:   cleanVersion(version),
			Ecosystem: "npm",
		})
	}

	return deps, nil
}

func cleanVersion(version string) string {
	return strings.TrimLeft(version, "^~")
}
