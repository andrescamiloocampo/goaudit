# Quality Audit Specification

## Purpose

This spec defines SOC2 code quality audit functionality for Java source code. The system analyzes Java files against SOC2 compliance rules and generates self-contained HTML reports with findings, severity levels, and remediation suggestions.

## Requirements

### Requirement: Analyzer Port

The system MUST implement an Analyzer port that accepts a target path and returns findings.

- **MUST**: Accept a filesystem path as input
- **MUST**: Return slice of Finding structs
- **MUST**: Support recursive directory traversal

#### Scenario: Analyze Java source path

- GIVEN a valid Java source directory path
- WHEN the analyzer processes the path
- THEN findings are returned for all SOC2 violations detected

### Requirement: Finding Structure

Each finding MUST contain: RuleID, Title, Description, Severity, File, Line, Column, Snippet.

- **MUST**: Include all eight fields
- **MUST**: Provide code snippet from the violating line
- **MUST**: Include actionable title and description

#### Scenario: Generate finding with full details

- GIVEN Java code violating CC6.1
- WHEN analyzer processes the file
- THEN a finding includes RuleID "CC6.1-001", Title, Description, Severity, File path, Line number, Column, and code Snippet

### Requirement: Severity Levels

The system SHALL support CRITICAL, HIGH, MEDIUM, LOW, INFO severity levels.

- **SHALL**: Define Severity type with five levels
- **SHALL**: Support severity-based filtering

#### Scenario: Filter findings by severity

- GIVEN multiple findings with different severities
- WHEN user runs with `--severity=HIGH`
- THEN only CRITICAL and HIGH findings are reported

### Requirement: SOC2 Rules

The analyzer SHOULD implement core SOC2 rules (CC6.1 Access Control, CC6.7 Encryption, CC7.2 Monitoring).

- **SHOULD**: Implement CC6.1 for access control checks
- **SHOULD**: Implement CC6.7 for encryption/decryption usage
- **SHOULD**: Implement CC7.2 for logging/monitoring patterns

### Requirement: Reporter Port

The system MUST implement a Reporter port that renders reports to HTML.

- **MUST**: Accept Report struct as input
- **MUST**: Output valid HTML 5 document

#### Scenario: Generate HTML report

- GIVEN a Report with findings
- WHEN reporter renders the report
- THEN a complete HTML file is produced

### Requirement: HTML Output

The report MUST be self-contained with no external CDN dependencies.

- **MUST**: Inline all CSS styles
- **MUST**: Inline all JavaScript
- **MUST NOT**: Reference external fonts or libraries

### Requirement: CLI Flags

The quality command MUST support --output, --severity, --enrich-suggestions flags.

- **MUST**: `--output` specifies report filename (default: quality-report.html)
- **MUST**: `--severity` filters by minimum severity level
- **MUST**: `--enrich-suggestions` populates remediation suggestions

#### Scenario: Custom output path

- GIVEN user specifies `--output=custom-report.html`
- WHEN command executes
- THEN report is written to custom-report.html

#### Scenario: Enrich with suggestions

- GIVEN findings without suggestions
- WHEN `--enrich-suggestions` flag is provided
- THEN each finding is populated with remediation suggestions (graceful degradation if unavailable)

## Edge Cases

### Scenario: Empty Java files

- GIVEN an empty Java file
- WHEN analyzer processes the file
- THEN the file is skipped with no findings

### Scenario: Non-Java files ignored

- GIVEN files with non-Java extensions
- WHEN analyzer traverses the path
- THEN non-Java files are ignored

### Scenario: Invalid path handling

- GIVEN an invalid or non-existent path
- WHEN analyzer is invoked
- THEN an appropriate error is returned
