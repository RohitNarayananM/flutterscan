# Flutterscan Developer Documentation

This document provides a comprehensive guide for developers interested in understanding, extending, or contributing to the Flutterscan project.

## Project Structure

Flutterscan follows a modular and organized project structure to ensure maintainability and scalability.

```
flutterscan/
├── main.go                    # Application entry point
├── go.mod                     # Go module definition
├── go.sum                     # Go module checksums
├── action.yml                 # GitHub Action definition
├── deploy.sh                  # Deployment script for AWS infrastructure
├── README.md                  # Project README
├── .github/
│   └── workflows/             # GitHub Actions workflows
│       ├── build-and-commit.yml
│       ├── flutterscan.yml
├── cmd/
│   └── root.go                # CLI commands and flags
├── internal/
│   ├── types/
│   │   └── types.go           # Data structures and types (e.g., AnalysisResult, Finding)
│   ├── runner/
│   │   └── analysis.go        # Core logic for running security analysis
│   ├── formatters/
│   │   ├── formatter.go       # Interface for output formatters
│   │   ├── json.go            # JSON output formatter
│   │   ├── sarif.go           # SARIF output formatter
│   │   ├── yaml.go            # YAML output formatter
│   │   ├── html.go            # HTML report generator
│   │   ├── terminal.go        # Terminal UI formatter
│   │   ├── github_comment.go  # Github Comment formatter
│   │   ├── shared.go          # Shared utility functions for formatters
│   │   └── templates/
│   │       └── report.html    # HTML report template
│   ├── config/
│   │   ├── loader.go          # Configuration loading
│   │   └── rules/
│   │       └── security-rules.yaml # Security rules configuration
│   └── ui/
│       └── progress.go        # Terminal UI components
├── flutter-rules/             # Directory containing Flutter security rules (Opengrep format)
│   ├── m10-crypto.yml
│   └── ...
```

## Core Components

### `internal/types`

Defines all the data structures used throughout the application, including:
- `AnalysisResult`: The main structure holding scan findings and errors.
- `Finding`: Represents a single security finding.
- `Error`: Represents a parsing or analysis error.
- `SecurityRulesConfig`: Structure for loading and managing security rules.
- `SARIFReport`: Structures for SARIF output.

### `internal/runner`

Contains the core logic for executing the security analysis.
- `AnalysisRunner`: Orchestrates the scanning process, including:
    - Validating the environment (e.g., Opengrep installation).
    - Running Opengrep scans.
    - Parsing Opengrep's JSON output.
    - Filtering findings based on `flutterscan_ignore` comments.
    - Handling YAML and XML configuration analysis.

### `internal/formatters`

Responsible for transforming the `AnalysisResult` into various output formats.
- `Formatter` interface: Ensures all formatters adhere to a common contract (`Format(result *types.AnalysisResult) error`).
- Each `*.go` file in this directory implements a specific output format (JSON, SARIF, HTML, Terminal, GitHub Comment).
- `formatter.go`: Contains the `NewFormatterWithOptions` factory function to create the appropriate formatter based on user selection.

### `internal/config`

Manages the loading and access of security rules and configuration.
- `SecurityConfigLoader`: Loads security rules from YAML files and provides methods to access specific rule details, dangerous permissions, and common messages.

### `internal/ui`

Holds the interactive terminal user interface.
- `Progress`: Manages the real-time progress display, including spinners and status updates, using `charmbracelet/bubbletea` and `charmbracelet/lipgloss`.

## Adding New Features

### Extending Security Rules

Flutterscan uses Opengrep for its core static analysis. You can extend its capabilities by adding new Opengrep rules:
1.  Create a new `.yml` file in the `flutter-rules/` directory.
2.  Define your Opengrep rules according to the rule syntax.
3.  Ensure your rules are well-tested and cover specific vulnerabilities.

### Adding a New Output Formatter

To support a new output format:
1.  Create a new Go file (e.g., `myformat.go`) in `internal/formatters/`.
2.  Define a struct for your formatter (e.g., `MyFormatter`) and implement the `Formatter` interface.
3.  Implement the `Format` method to convert `types.AnalysisResult` into your desired output.
4.  Add a `NewMyFormatter` constructor function.
5.  Update the `NewFormatterWithOptions` function in `internal/formatters/formatter.go` to include your new formatter.
6.  Add a new flag to `cmd/root.go` for your new format (e.g., `--output-myformat <file>`).
7.  Update the `runAnalysis` function in `cmd/root.go` to handle the new flag.
8.  Update the `README.md` to reflect the new format option.

## Debugging

For verbose output and debugging purposes:

-   **Check Opengrep Installation**: Verify your Opengrep installation and version.
    ```bash
    opengrep --version
    ```
-   **Go Debugger**: Use the Go debugger (`delve`) for step-by-step execution.
    ```bash
    go install github.com/go-delve/delve/cmd/dlv@latest
    dlv debug --headless --listen=:2345 --api-version=2 --log
    # Then connect your IDE (e.g., VS Code) to the debugger.
    ```