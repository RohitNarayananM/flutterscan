# Flutterscan Detailed Architecture

## Overview

Flutterscan is a comprehensive security analysis tool for Flutter and Dart applications. It provides both a CLI tool and a GitHub Action for automated security scanning.

## System Architecture

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                                Flutterscan Ecosystem                            │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  ┌─────────────────┐    ┌─────────────────┐
│  │   CLI Tool      │    │  GitHub Action  │
│  │   (Go)          │    │  (Composite)    │
│  └─────────────────┘    └─────────────────┘
│           │                       │
│           │                       │
│           ▼                       ▼
│  ┌─────────────--────┐   ┌─────────────────┐
│  │  Opengrep Engine  │   │  Security Rules │
│  │ (Static Analysis) │   │  (YAML Rules)   │
│  └────────────-──-───┘   └─────────────────┘
│           │                       │
│           │                       │
│           ▼                       ▼
│  ┌─────────────────┐    ┌─────────────────┐
│  │  Formatters     │    │  Configuration  │
│  │  (JSON/SARIF/   │    │  Analysis       │
│  │   HTML/YAML)    │    │  (YAML/XML)     │
│  └─────────────────┘    └─────────────────┘
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

## Core Components

### 1. CLI Tool (Go Application)

**Location**: `/main.go`, `/cmd/root.go`

**Purpose**: Main command-line interface for security analysis

**Key Features**:
- Beautiful terminal UI using Charm's Bubble Tea and Lip Gloss
- Real-time progress indicators
- Multiple output formats (JSON, SARIF, YAML, HTML, GitHub comments)
- Configuration file analysis (YAML, AndroidManifest.xml)
- Ignore comments support (`flutterscan_ignore`)

**Architecture**:
```
main.go
├── cmd/root.go (Cobra CLI framework)
├── internal/runner/analysis.go (Core analysis logic)
├── internal/formatters/ (Output formatters)
└── internal/types/ (Data structures)
```

### 2. Analysis Engine

**Location**: `/internal/runner/analysis.go`

**Purpose**: Orchestrates security analysis using Opengrep

**Key Responsibilities**:
- Validates environment (Opengrep installation, rules directory)
- Executes Opengrep with Flutter security rules
- Parses JSON output from Opengrep
- Performs additional configuration analysis:
  - YAML files (pubspec.yaml, Firebase configs, Docker configs)
  - AndroidManifest.xml files
- Filters findings based on ignore comments
- Combines all findings into unified results

**Analysis Flow**:
1. Environment validation
2. Opengrep execution with custom rules
3. JSON result parsing
4. YAML configuration analysis (if enabled)
5. Android manifest analysis (if enabled)
6. Ignore comment filtering
7. Result aggregation

### 3. Security Rules Engine

**Location**: `/flutter-rules/`

**Purpose**: Defines security patterns and vulnerabilities to detect

**Rule Categories**:
- **M1 - Insecure Credential Storage**: SharedPreferences, file storage
- **M2 - Inadequate Supply Chain Security**: Dependency vulnerabilities
- **M8 - Security Misconfiguration**: Debug settings, permissions
- **M9 - Insecure Data Storage**: Unencrypted data storage
- **M10 - Insecure Cryptography**: Weak encryption, deprecated algorithms

**Rule Structure** (YAML):
```yaml
rules:
  - id: rule-identifier
    languages: [dart]
    message: "Description of the issue"
    severity: HIGH|MEDIUM|LOW|CRITICAL
    metadata:
      category: security
      technology: dart|android
      owasp: "M1-Insecure Credential Management"
      confidence: HIGH|MEDIUM|LOW
      impact: HIGH|MEDIUM|LOW
      cwe_id: "CWE-922"
      remediation: "How to fix the issue"
      references: [url1, url2]
    patterns:
      - pattern: |
          $PREF = await SharedPreferences.getInstance();
          $PREF.$METHOD($KEY, $VAL);
```

### 4. Output Formatters

**Location**: `/internal/formatters/`

**Supported Formats**:
- **Terminal**: Beautiful console output with colors and formatting
- **JSON**: Machine-readable structured data
- **SARIF**: Standard for static analysis results (CI/CD integration)
- **YAML**: Human-readable structured data
- **HTML**: Professional reports with syntax highlighting
- **GitHub Comments**: Markdown formatted for PR comments

### 5. GitHub Action

**Location**: `/action.yml`

**Purpose**: Automated security scanning in CI/CD pipelines

**Features**:
- Composite action that can be used in GitHub workflows
- Automatic Opengrep installation
- PR comment generation
- Configurable input paths and output files

**Usage Example**:
```yaml
- name: Flutterscan Security Scan
  uses: flutterscan/flutterscan@v1
  with:
    input_path: "."
    output_file: "security-results.md"
```

## Data Flow

### 1. CLI Analysis Flow
```
User Input → CLI Tool → Opengrep Engine → Security Rules → Results → Formatters → Output
```

### 2. GitHub Action Flow
```
PR Event → GitHub Action → Flutterscan CLI → Security Analysis → PR Comment
```

## Configuration Analysis

### YAML Analysis
- **pubspec.yaml**: Dependency security analysis
- **Firebase configs**: Security rules validation
- **Docker configs**: Container security issues
- **Generic YAML**: Hardcoded secrets detection

### Android Manifest Analysis
- **Permissions**: Dangerous permission detection
- **Application settings**: Debug mode, backup settings
- **Component exposure**: Exported activities, services, providers
- **Network security**: Cleartext traffic detection

## Security Features

### 1. Ignore Comments
```dart
String apiKey = "hardcoded-key"; // flutterscan_ignore
```

### 2. Multiple Severity Levels
- **CRITICAL**: Immediate security threats
- **HIGH**: Significant security issues
- **MEDIUM**: Moderate security concerns
- **LOW**: Minor security observations

### 3. OWASP Mobile Top 10 Coverage
- M1: Insecure Credential Management
- M2: Inadequate Supply Chain Security
- M5: Insecure Cryptography
- M6: Insecure Communication
- M7: Client Code Quality
- M8: Security Misconfiguration
- M9: Insecure Data Storage

## Deployment

### Local Development
```bash
go build -o flutterscan .
./flutterscan -i ./path/to/project
```

## Dependencies

### Core Dependencies
- **Go 1.21+**: Main application language
- **Opengrep**: Static analysis engine
- **Cobra**: CLI framework
- **Bubble Tea**: Terminal UI
- **Lip Gloss**: Terminal styling

## Monitoring and Observability

### Logging
- **Structured logging** in the CLI application for debugging purposes.


## Security Considerations

### 1. Data Protection
- The tool runs locally and does not transmit data to any external services unless explicitly configured to do so.

### 2. Access Control
- The tool runs with the permissions of the user who executes it.

### 3. Compliance
- OWASP Mobile Top 10 alignment
- CWE (Common Weakness Enumeration) mapping
- Industry-standard security practices

## Extensibility

### Adding New Rules
1. Create YAML rule file in `/flutter-rules/`
2. Define patterns using Opengrep syntax
3. Add metadata (OWASP, CWE, remediation)
4. Test with sample code

### Custom Formatters
1. Implement formatter interface in `/internal/formatters/`
2. Add format option to CLI
3. Register in formatter factory

### Additional Analysis Types
1. Extend `AnalysisRunner` in `/internal/runner/`
2. Add new file type detection
3. Implement analysis logic
4. Integrate with existing flow

This architecture provides a comprehensive, scalable, and maintainable security analysis platform for Flutter and Dart applications.