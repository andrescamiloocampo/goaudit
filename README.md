# goaudit — Code Quality & Security Auditor

> A Go CLI tool for auditing Java source code against SOC2 and OWASP standards

## Overview

`goaudit` is a command-line tool that analyzes Java source code for compliance violations and security vulnerabilities. It generates self-contained HTML reports with findings, severity levels, and remediation suggestions.

### Features

- **SOC2 Quality Audit** — Detect code quality issues related to SOC2 compliance (CC6.1, CC6.7, CC7.2)
- **OWASP Security Audit** — Detect security vulnerabilities from OWASP Top 10 (2021)
- **HTML Reports** — Self-contained, responsive reports with inline CSS/JS (no external dependencies)
- **Severity Filtering** — Filter findings by minimum severity level
- **Enrich Suggestions** — Optional integration with documentation for remediation guidance

---

## Installation

```bash
# Clone the repository
git clone https://github.com/yourorg/goaudit.git
cd goaudit

# Build the binary
go build -o goaudit ./cmd/goaudit

# Or install globally
go install ./cmd/goaudit
```

---

## Usage

### SOC2 Quality Audit

```bash
# Analyze current directory
goaudit quality ./src

# Generate custom report
goaudit quality ./src --output=quality-report.html

# Filter by severity (CRITICAL, HIGH, MEDIUM, LOW, INFO)
goaudit quality ./src --severity=HIGH

# Enrich with documentation suggestions
goaudit quality ./src --enrich-suggestions
```

### OWASP Security Audit

```bash
# Analyze current directory
goaudit security ./src

# Generate custom report
goaudit security ./src --output=security-report.html

# Filter by severity
goaudit security ./src --severity=CRITICAL

# Enrich with remediation suggestions
goaudit security ./src --enrich-suggestions
```

---

## Architecture

The project follows **Hexagonal Architecture** (Ports & Adapters) with strict dependency rules:

```
┌─────────────────────────────────────────────────────────────┐
│                        CLI (Cobra)                          │
│                    cmd/goaudit/main.go                       │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                    Application Layer                         │
│           internal/app/{quality,security}/                   │
│                  QualityAuditService                         │
│                  SecurityAuditService                        │
└─────────────────────────────────────────────────────────────┘
          │                    │                    │
          ▼                    ▼                    ▼
┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐
│    Analyzer     │  │    Reporter     │  │   DocsScraper   │
│   (Port)       │  │    (Port)       │  │    (Port)       │
└────────┬────────┘  └────────┬────────┘  └────────┬────────┘
         │                    │                    │
         ▼                    ▼                    ▼
┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐
│  SOC2/OWASP    │  │  HTML Renderer  │  │  (Optional)     │
│  Analyzer      │  │                 │  │  Web Scraper    │
└─────────────────┘  └─────────────────┘  └─────────────────┘
```

### Dependency Rules

| Layer | Can Import | Cannot Import |
|-------|------------|----------------|
| `domain` | Nothing (zero dependencies) | adapters, app |
| `app` | domain, ports | adapters |
| `adapters` | domain, ports | — |
| `cmd` | All layers | — |

---

## Project Structure

```
goaudit/
├── cmd/goaudit/
│   └── main.go                  # CLI entry point, Cobra commands
│
├── internal/
│   ├── app/
│   │   ├── quality/
│   │   │   └── service.go       # QualityAuditService
│   │   └── security/
│   │       └── service.go       # SecurityAuditService
│   │
│   ├── domain/                  # Core business logic (no dependencies)
│   │   ├── finding.go           # Finding, Severity, Category types
│   │   └── report.go            # Report, ReportSection types
│   │
│   ├── adapters/                # Infrastructure implementations
│   │   ├── analyzer/
│   │   │   ├── soc2/
│   │   │   │   └── analyzer.go  # SOC2 static analyzer
│   │   │   └── owasp/
│   │   │       ├── analyzer.go  # OWASP analyzer
│   │   │       └── rules.go     # A01-A10 rule definitions
│   │   └── reporter/html/
│   │       ├── renderer.go       # HTML report generator
│   │       └── templates/       # HTML templates
│   │
│   └── ports/                   # Interface definitions
│       ├── analyzer.go          # Analyzer interface
│       ├── reporter.go          # Reporter interface
│       └── scraper.go           # DocsScraper interface
│
├── pkg/
│   ├── logger/
│   │   └── logger.go           # Structured logging
│   └── errors/
│       └── errors.go           # Typed error definitions
│
├── go.mod
└── README.md
```

---

## Domain Models

### Finding

Represents a single audit finding with:

```go
type Finding struct {
    RuleID      string    // Rule identifier (e.g., "CC6.1-001", "A01-Injection")
    Title       string    // Brief title
    Description string    // Detailed description
    Severity    Severity  // CRITICAL, HIGH, MEDIUM, LOW, INFO
    File        string    // Source file path
    Line        int       // Line number
    Column      int       // Column number
    Snippet     string    // Code context
    Suggestion  string    // Remediation suggestion
    CWE         string    // CWE identifier (OWASP only)
    Standard    string    // "SOC2" or "OWASP"
}
```

### Severity Levels

```go
const (
    SeverityCritical Severity = "CRITICAL"
    SeverityHigh     Severity = "HIGH"
    SeverityMedium   Severity = "MEDIUM"
    SeverityLow      Severity = "LOW"
    SeverityInfo     Severity = "INFO"
)
```

---

## Ports (Interfaces)

### Analyzer Port

```go
type Analyzer interface {
    Analyze(ctx context.Context, targetPath string) ([]domain.Finding, error)
    Standard() string // Returns "SOC2" or "OWASP"
}
```

### Reporter Port

```go
type Reporter interface {
    Render(ctx context.Context, report domain.Report, outputPath string) error
}
```

### DocsScraper Port

```go
type DocsScraper interface {
    Enrich(ctx context.Context, findings []domain.Finding) ([]domain.Finding, error)
}
```

---

## SOC2 Rules Implementation

The SOC2 analyzer implements three core control families:

| Control | Description | Patterns Detected |
|---------|-------------|-------------------|
| **CC6.1** | Access Control | Hardcoded credentials, missing authentication checks |
| **CC6.7** | Encryption | Weak crypto (DES, MD5), missing encryption |
| **CC7.2** | Monitoring | Missing audit logging for sensitive operations |

---

## OWASP Rules Implementation

The OWASP analyzer implements the **Top 10 (2021)**:

| ID | Category | Examples Detected |
|----|----------|-------------------|
| A01:2021 | Broken Access Control | Insecure direct object references |
| A02:2021 | Cryptographic Failures | Weak encryption, hardcoded secrets |
| A03:2021 | Injection | SQL injection, command injection |
| A04:2021 | Insecure Design | Missing input validation |
| A05:2021 | Security Misconfiguration | Default credentials, debug mode |
| A06:2021 | Vulnerable Components | Known vulnerable libraries |
| A07:2021 | Auth Failures | Weak password policies |
| A08:2021 | Data Integrity Failures | Deserialization vulnerabilities |
| A09:2021 | Logging Failures | Missing security logging |
| A10:2021 | SSRF | Server-side request forgery |

---

## HTML Report Generation

Reports are generated using Go's `html/template` package with:

- **Self-contained** — All CSS and JavaScript are inlined (no external CDN)
- **Responsive** — Works on desktop and mobile
- **Printable** — Clean print stylesheet
- **Interactive** — Client-side sorting and filtering

### Report Sections

1. **Summary Dashboard** — Total findings, severity breakdown, scan metadata
2. **Findings Table** — Sortable by severity, file, rule
3. **Finding Details** — Code snippet, description, suggestion

---

## Error Handling

The project uses typed errors with the following categories:

```go
const (
    KindNotFound     Kind = "NOT_FOUND"
    KindInvalidInput Kind = "INVALID_INPUT"
    KindAnalysisFail Kind = "ANALYSIS_FAILED"
    KindRenderFail   Kind = "RENDER_FAILED"
    KindScrapeFail   Kind = "SCRAPE_FAILED"
    KindIO          Kind = "IO_ERROR"
)
```

All errors are wrapped with context using `fmt.Errorf("operation: %w", err)`.

---

## Logging

Structured logging using Go's `log/slog`:

```json
{
  "time": "2026-03-24T15:04:05Z",
  "level": "INFO",
  "message": "SOC2 analysis completed",
  "request_id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
  "service": "soc2-analyzer",
  "findings_count": 12
}
```

---

## Testing

The project follows these testing standards:

- **Unit tests** for all domain logic and app services
- **Interface mocks** using `testify/mock`
- **Table-driven tests** for rule evaluation logic
- **Target coverage**: ≥80% on `internal/app/` and `internal/domain/`

Run tests:

```bash
go test ./...
go test -race ./...    # With race detector
```

---

## Linting

Before committing, run:

```bash
go vet ./...
staticcheck ./...
golangci-lint run ./...
```

---

## Design Patterns Used

| Pattern | Location |
|---------|----------|
| **Strategy** | `Analyzer` port — swappable SOC2 vs OWASP |
| **Template Method** | HTML report structure with overridable sections |
| **Factory** | CLI constructs correct analyzer/reporter |
| **Builder** | `Report` construction using builders |
| **Repository** | `DocsScraper` abstracts external docs |
| **Decorator** | Can wrap analyzers with logging/timing |

---

## CLI Flags Reference

| Flag | Description | Default |
|------|-------------|---------|
| `--output` | Output HTML filename | `quality-report.html` / `security-report.html` |
| `--severity` | Minimum severity to report | `LOW` |
| `--enrich-suggestions` | Fetch doc suggestions | `false` |

---

## Future Enhancements

- [ ] Unit tests for all analyzers
- [ ] DocsScraper implementation for suggestion enrichment
- [ ] Support for additional languages (Python, JavaScript)
- [ ] Config file support (YAML/JSON)
- [ ] JSON report output option
- [ ] CI/CD integration (GitHub Actions, GitLab CI)
- [ ] Real-time vulnerability database integration

---

## Contributing

1. Follow the hexagonal architecture patterns
2. All public APIs must have GoDoc comments
3. Run `go vet` and tests before committing
4. Use commit format: `type(scope): description`

---

## License

MIT License — See LICENSE file for details
