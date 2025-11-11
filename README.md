# Flutterscan: Mobile App Security SAST Framework for Flutter

A powerful CLI tool and GitHub Action for comprehensive security analysis of Flutter and Dart projects. Identify vulnerabilities early in your development cycle with beautiful terminal UI and multiple output formats.

## Features

- **Beautiful Terminal UI**: Interactive command-line interface with real-time progress
- **Multiple Output Formats**: JSON, SARIF, HTML, YAML, and GitHub comments
- **OWASP Mobile Top 10**: Comprehensive security rules for Flutter/Dart
- **Configuration Analysis**: Scans AndroidManifest.xml, pubspec.yaml, and YAML configs
- **Smart Ignore Comments**: Skip findings with `flutterscan_ignore` comments
- **Fast & Efficient**: Optimized performance with robust error handling
- **CI/CD Ready**: GitHub Action for automated security scanning

| Terminal UI                            | Github Comment                                     |
| -------------------------------------- | -------------------------------------------------- |
| ![Terminal UI Demo](images/termUI.png) | ![Github Comment Demo](images/github-comment.jpeg) |

## Architecture

```mermaid
graph TB
    %% User Interface
    subgraph "User Interface"
        CLI[CLI Tool]
        GHA[GitHub Action]
    end

    %% Core Analysis
    subgraph "Core Analysis"
        RUNNER[Analysis Runner]
        OPENGREP[Opengrep Engine]
        RULES[Security Rules]
    end

    %% Configuration Analysis
    subgraph "Configuration Analysis"
        YAML[YAML Analyzer]
        XML[Android Manifest Analyzer]
    end

    %% Output Formatters
    subgraph "Output Formatters"
        TERM[Terminal]
        JSON[JSON]
        SARIF[SARIF]
        HTML[HTML]
        GITHUB[GitHub Comments]
    end

    %% File Inputs
    subgraph "Input Files"
        DART[Dart Files]
        CONFIG[Config Files]
    end

    %% Flow
    CLI --> RUNNER
    GHA --> RUNNER
    RUNNER --> OPENGREP
    RUNNER --> RULES
    RUNNER --> YAML
    RUNNER --> XML

    OPENGREP --> JSON
    YAML --> JSON
    XML --> JSON

    JSON --> TERM
    JSON --> SARIF
    JSON --> HTML
    JSON --> GITHUB

    DART --> OPENGREP
    CONFIG --> YAML
    CONFIG --> XML

    %% Styling
    classDef interface fill:#1e88e5,stroke:#90caf9,color:#ffffff,stroke-width:2px
    classDef analysis fill:#2e7d32,stroke:#a5d6a7,color:#ffffff,stroke-width:2px
    classDef config fill:#ef6c00,stroke:#ffcc80,color:#ffffff,stroke-width:2px
    classDef output fill:#00695c,stroke:#80cbc4,color:#ffffff,stroke-width:2px
    classDef input fill:#827717,stroke:#f0f4c3,color:#ffffff,stroke-width:2px

    class CLI,GHA interface
    class RUNNER,OPENGREP,RULES analysis
    class YAML,XML config
    class TERM,JSON,SARIF,HTML,GITHUB output
    class DART,CONFIG input
```

[📖 Detailed Architecture Documentation](docs/Architecture.md)

## Quick Start

### Prerequisites

1. **Go 1.21+**: Install Go from [golang.org](https://golang.org)
2. **Opengrep**: Install the static analysis engine
   ```bash
   # See GitHub Action section for CI install; for local, use your platform package manager
   # or the official installer when available.
   ```

### Installation

```bash
# Clone and build
git clone https://github.com/RohitNarayananM/flutterscan.git
cd flutterscan
go build -o flutterscan .
```

### Usage

![Usage](images/demo.gif)

## GitHub Action

Integrate Flutterscan into your CI/CD pipeline:

```yaml
- name: Install opengrep
  run: curl -fsSL https://raw.githubusercontent.com/opengrep/opengrep/main/install.sh | bash

- name: Flutterscan Security Scan
  uses: flutterscan/flutterscan@v1
  with:
    input_path: "."
    output_file: "security-results.md"
```

[📖 GitHub Action Setup Guide](docs/Adding-to-Your-Repo.md)

## 📋 Command Line Options

| Flag                             | Description                                              |
| -------------------------------- | -------------------------------------------------------- |
| `--input <path>`                 | Input path (file or directory)                           |
| `--output-json <file>`           | Output JSON to specified file                            |
| `--output-sarif <file>`          | Output SARIF to specified file                           |
| `--output-html <file>`           | Output HTML to specified file                            |
| `--output-github-comment <file>` | Output GitHub comment to specified file                  |
| `--ignore-comments`              | Enable ignoring lines with `flutterscan_ignore` comments |
| `--scan-yaml`                    | Scan YAML files for security issues (default: true)      |
| `--scan-xml`                     | Scan AndroidManifest.xml files (default: true)           |
| `--quiet`                        | Suppress terminal output                                 |
| `--rules <dir>`                  | Directory containing Flutter security rules              |

## Security Rules

Flutterscan includes comprehensive security rules covering:

- **M1**: Insecure Credential Storage (SharedPreferences, file storage)
- **M2**: Supply Chain Security (dependency vulnerabilities)
- **M5**: Insecure Cryptography (weak encryption, deprecated algorithms)
- **M6**: Insecure Communication (SSL/TLS issues)
- **M8**: Security Misconfiguration (debug settings, permissions)
- **M9**: Insecure Data Storage (unencrypted storage)
- **M10**: Insecure Cryptography (crypto best practices)

## Ignore Comments

Skip specific findings with inline comments:

```dart
String apiKey = "hardcoded-key"; // flutterscan_ignore
print("Debug info: $sensitiveData"); // flutterscan_ignore
```

## Configuration Analysis

Automatically scans configuration files:

- **YAML Files**: pubspec.yaml, Firebase configs, Docker configs
- **Android Manifest**: Permissions, debug settings, component exposure
- **Generic YAML**: Hardcoded secrets, insecure protocols

## Development

- **[Developer Guide](docs/Developer.md)**: Project structure and contribution guide
- **[Architecture](docs/Architecture.md)**: Detailed technical architecture

## Acknowledgments

- [Flutter](https://flutter.dev) for the amazing framework
- [Charm](https://charm.sh) for beautiful terminal UI libraries
- [Cobra](https://cobra.dev) for the CLI framework
- [Opengrep](https://github.com/opengrep/opengrep) for the static analysis engine
