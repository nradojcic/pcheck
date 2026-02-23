# Port Check (`pcheck`)

[![Go Version](https://img.shields.io/github/go-mod/go-version/nradojcic/pcheck)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**Port Check** is a high-performance CLI tool built in Go for network administrators and developers. It provides a fast and efficient way to perform TCP port scans and connectivity checks on a list of target hosts.

Designed for speed and reliability, `pcheck` leverages Go's concurrency to handle large-scale port scans swiftly while offering flexible host management and multiple output formats.

## Visual Showcase

### Scan Ports
![Scan Ports Screenshot](assets/pcheck_scan.png)

_Concurrent scan of multiple hosts with custom port ranges._

### Scan Ports (CSV)
![Scan Ports (CSV) Screenshot](assets/pcheck_scan_csv.png)

_Structured CSV output for spreadsheet integration or shell piping._

### Scan Ports (JSON)
![Scan Ports (JSON) Screenshot](assets/pcheck_scan_json.png)

_JSON-formatted telemetry for consumption by external APIs or dashboards._

## Technical Highlights

- **Concurrency via Worker Pool**: Designed a scalable worker-pool pattern using Go channels and sync.WaitGroup. This limits resource consumption (max 1000 concurrent workers) to avoid OS file descriptor limits while maintaining high throughput.
- **Configuration Hierarchy**: Implemented a multi-layered configuration system using Viper, supporting a precedence order of: **CLI Flags > Environment Variables > Config Files > Defaults**.
- **Modular Architecture**: Separated CLI orchestration from core scanning logic. This decoupled design allowed for 90%+ test coverage in core packages, and ensures the scanning engine is independent of the CLI implementation.

## Key Features

- **Fast TCP Scanning**: Rapidly check the status of multiple TCP ports.
- **Concurrent Execution**: High-speed processing using Go routines and configurable worker pools.
- **Host Management**: Add, delete, and list target hosts easily from a local persistent file.
- **Flexible Configuration**: Manage settings via command-line flags, environment variables, or YAML config files.
- **Multiple Output Formats**: Export scan results in Text, JSON, or CSV for easy post-processing.
- **Port Range Support**: Specify target ports using individual numbers or ranges (e.g., `80,443,8000-8080`).

## Getting Started

### Prerequisites

- [Go](https://golang.org/doc/install) (1.25 or later recommended)
- Make (for building and testing)

### Installation

Clone the repository and build the binary:

```bash
git clone https://github.com/nradojcic/pcheck.git
cd pcheck
make build
```

The executable will be available in the local `bin/` directory. You can add it to your PATH:

```bash
cp bin/pcheck /usr/local/bin/
```

## Usage

`pcheck` provides a clean, intuitive CLI interface powered by Cobra.

### 1. Managing Hosts

Add hosts to your scan list:

```bash
# Add a single host
pcheck hosts add example.com

# Add multiple hosts
pcheck hosts add 192.168.1.1 192.168.1.2 example2.com

# List current hosts
pcheck hosts list

# Delete a host
pcheck hosts delete example.com
```

### 2. Running a Scan

Execute a port scan on all managed hosts:

```bash
# Scan default ports (20-25, 80, 443)
pcheck scan

# Scan specific ports and ranges
pcheck scan --ports 80,443,8000-8080

# Output results in JSON format
pcheck scan -o json > results.json
```

### Flags

**scan command flags:**

- `-c, --concurrency int`: Number of concurrent scans (default 100).
- `-o, --output string`: Output format (text, json, csv) (default "text").
- `-p, --ports string`: Ports to scan (default "20-25,80,443").
- `-t, --timeout duration`: Timeout for each port scan (default 1s).

**hosts add command flags:**

- No specific flags for this command. Uses global flags.

**hosts delete command flags:**

- No specific flags for this command. Uses global flags.

**hosts list command flags:**

- No specific flags for this command. Uses global flags.

**docs command flags:**

- `-d, --dir string`: Destination directory for docs (default "docs").

**Global Flags:**

- `--config string`: Config file (default is $HOME/.pcheck.yaml).
- `-f, --hosts-file string`: pcheck hosts file (default "pcheck.hosts").

## Configuration

`pcheck` uses Viper for flexible configuration. It looks for a `.pcheck.yaml` file in the current directory or your home folder.

Example `.pcheck.yaml`:

```yaml
ports: "80,443,22,3306"      # default ports to scan
output: "text"               # output format: text, json, or csv
timeout: "2s"                # timeout per connection
concurrency: 50              # number of concurrent workers
hosts-file: "my_hosts.txt"   # custom hosts file name
```

## Tech Stack

- **[Go](https://golang.org/)**: The core language, chosen for its performance and concurrency model.
- **[Cobra](https://github.com/spf13/cobra)**: CLI framework for modern command-line interfaces.
- **[Viper](https://github.com/spf13/viper)**: Configuration management for Go applications.
- **Standard Library**: Used for networking (`net`), encoding (JSON, CSV), and concurrency.

## Test Results

`pcheck` maintains a high standard of code quality with comprehensive testing across all core packages.

### Test Coverage Summary

![Port Check Test Coverage Screenshot](assets/pcheck_coverage.png)

_Summary of code coverage across different packages, highlighting high testability._

### Test Summary:

- **internal/scan**: 94.7% coverage

To create the visual line-by-line coverage report:

```bash
make coverage
```

- The report will be generated as `coverage.out` and `coverage.html` in the project root.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
