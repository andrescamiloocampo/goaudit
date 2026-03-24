# Specification: OWASP Security Audit

## Purpose

This specification defines the OWASP security audit feature for goaudit, enabling users to analyze Java source code against OWASP Top 10 vulnerabilities and generate self-contained HTML reports with findings, severity levels, code snippets, and remediation suggestions.

## Requirements

### 1. Analyzer Interface

The system MUST implement an Analyzer port that:
- Accepts a target path (file or directory) as input
- Recursively traverses Java source files
- Returns a list of Finding structs

```go
type Analyzer interface {
    Analyze(path string) ([]Finding, error)
}
```

### 2. Finding Structure

Each finding MUST contain:
- RuleID (string): OWASP rule identifier (e.g., A01-Injection)
- Title (string): Brief finding title
- Description (string): Detailed finding description
- Severity (Severity): CRITICAL, HIGH, MEDIUM, LOW, or INFO
- File (string): Source file path
- Line (int): Line number of the finding
- Column (int): Column number
- Snippet (string): Code context around the finding
- CWEID (string): Common Weakness Enumeration identifier
- DocURL (string): Link to OWASP documentation

### 3. Severity Levels

The system SHALL support the following severity levels:
- CRITICAL: Immediate security risk
- HIGH: Significant security risk
- MEDIUM: Moderate security risk
- LOW: Minor security risk
- INFO: Informational finding

### 4. OWASP Rules

The analyzer SHOULD implement OWASP Top 10 (2021) rules:
- A01:2021 - Broken Access Control
- A02:2021 - Cryptographic Failures
- A03:2021 - Injection
- A04:2021 - Insecure Design
- A05:2021 - Security Misconfiguration
- A06:2021 - Vulnerable Components
- A07:2021 - Auth Failures
- A08:2021 - Data Integrity Failures
- A09:2021 - Logging Failures
- A10:2021 - SSRF

### 5. Reporter Interface

The system MUST implement a Reporter port that:
- Accepts findings and metadata
- Renders reports to HTML format

```go
type Reporter interface {
    Generate(finding []Finding, config ReportConfig) ([]byte, error)
}
```

### 6. HTML Output

The generated report MUST:
- Be self-contained with zero external CDN dependencies
- Include embedded CSS and JavaScript
- Display findings grouped by severity
- Show code snippets with syntax highlighting
- Include filter controls for severity levels

### 7. CLI Flags

The security command MUST support:
- `--output`: Specify custom output filename (default: security-report.html)
- `--severity`: Filter findings by minimum severity (default: INFO)
- `--enrich-suggestions`: Populate remediation suggestions from docs

## Scenarios

### Scenario: Generate security report

- **GIVEN** a valid Java source path
- **WHEN** the user runs `goaudit security ./src`
- **THEN** a `security-report.html` file is generated with all OWASP findings

### Scenario: Filter by severity

- **GIVEN** multiple findings with different severities
- **WHEN** the user runs with `--severity=HIGH`
- **THEN** only CRITICAL and HIGH findings are reported

### Scenario: Custom output path

- **GIVEN** the user specifies `--output=security-custom.html`
- **WHEN** the analysis completes successfully
- **THEN** the report is written to `security-custom.html`

### Scenario: Enrich with suggestions

- **GIVEN** findings without remediation suggestions
- **WHEN** `--enrich-suggestions` flag is provided
- **THEN** each finding is populated with remediation suggestions from OWASP docs
- **AND** graceful degradation occurs if suggestions are unavailable (field remains empty)

## Edge Cases

1. **Empty Java files**: Files with no content SHALL be skipped
2. **Non-Java files**: Files with extensions other than `.java` SHALL be ignored
3. **Invalid paths**: Non-existent or inaccessible paths SHALL return an appropriate error
4. **Unknown rules**: Unknown or unrecognized OWASP rules SHALL be logged and skipped
5. **Large files**: Files exceeding 10MB SHOULD be skipped with a warning
6. **Binary content**: Files containing binary data SHALL be detected and skipped
