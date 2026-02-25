# DepSniff 🔍

Fast dependency scanner and vulnerability detector for software projects.

## Features

- ✅ Scans package.json, go.mod, requirements.txt
- ✅ Detects vulnerabilities using GitHub Advisory Database
- ✅ Fast concurrent scanning with goroutines
- ✅ Color-coded CLI output

## Installation
```bash
git clone https://github.com/YOUR_USERNAME/depsniff.git
cd depsniff
go build -o depsniff
```

## Usage
```bash
./depsniff scan package.json
```

## Example Output
```
PACKAGE         VERSION    STATUS         CVEs
────────────────────────────────────────────────────
axios           1.21.0     VULNERABLE     GHSA-43fc...
node-fetch      2.6.0      VULNERABLE     GHSA-r683...
react           18.2.0     CLEAN

Scanned 11 dependencies in 0.87s
5 vulnerabilities found
```

## Tech Stack

- Go 1.21+
- GitHub Advisory Database API

## Roadmap

- [ ] REST API
- [ ] Web dashboard  
- [ ] More package managers
- [ ] SBOM generation

## Author

Shreyassh Agrawal

