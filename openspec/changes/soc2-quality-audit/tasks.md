# Task Breakdown: soc2-quality-audit

## Overview

Implement SOC2 code quality audit for Java source code using hexagonal architecture. The feature analyzes Java files against SOC2 compliance rules and generates self-contained HTML reports.

## Phase 1: Foundation

Domain models, ports, and utilities establishing the core architecture.

### 1.1 Create pkg/errors/errors.go with typed errors
- [x] Define typed error variables: `ErrInvalidPath`, `ErrAnalysis`, `ErrRendering`, `ErrFileNotFound`
- [x] Implement `Is` method for error wrapping
- [x] Add `Error()` string method to each error type
- [x] Export errors for external consumption

### 1.2 Create pkg/logger/logger.go with structured logging
- [x] Create `Logger` interface with `Info`, `Warn`, `Error`, `Debug` methods
- [x] Implement default logger using `log/slog` or `zap` (verify existing dependency)
- [x] Add structured logging with key-value pairs
- [x] Support JSON and text output formats

### 1.3 Create internal/domain/finding.go with Finding, Severity types
- [x] Define `Severity` type as string constant
- [x] Define severity levels: `SeverityCritical`, `SeverityHigh`, `SeverityMedium`, `SeverityLow`, `SeverityInfo`
- [x] Define `Finding` struct with fields: RuleID, Title, Description, Severity, File, Line, Column, Snippet, Suggestion
- [x] Add `Category` type for rule categorization (AccessControl, Encryption, Monitoring)
- [x] Add `CompareSeverity` helper to compare severity levels

### 1.4 Create internal/domain/report.go with Report, ReportSection types
- [x] Define `Rule` struct with: ID, Name, Description, Category, Recommendation
- [x] Define `ReportSection` struct with: Title, Findings []Finding
- [x] Define `Report` struct with: Title, Timestamp, Summary, Sections []ReportSection, Metadata map[string]string
- [x] Add `NewReport` constructor function

### 1.5 Create internal/ports/analyzer.go with Analyzer interface
- [x] Define `Analyzer` interface with `Analyze(ctx context.Context, path string) ([]domain.Finding, error)` method
- [x] Add documentation for interface contract
- [x] Include example usage in godoc

### 1.6 Create internal/ports/reporter.go with Reporter interface
- [x] Define `Reporter` interface with `Render(ctx context.Context, report domain.Report, outputPath string) error` method
- [x] Document output format requirements

### 1.7 Create internal/ports/scraper.go with DocsScraper interface
- [x] Define `DocsScraper` interface with `Enrich(ctx context.Context, findings []domain.Finding) ([]domain.Finding, error)` method
- [x] Document graceful degradation behavior

## Phase 2: Core Implementation

Analyzers, services, file traversal, and pattern matching.

### 2.1 Create internal/adapters/analyzer/soc2/analyzer.go with SOC2 rules
- [ ] Create `SOC2Analyzer` struct implementing `Analyzer` interface
- [ ] Implement CC6.1 (Access Control) rule: detect hardcoded credentials, missing authentication checks
- [ ] Implement CC6.7 (Encryption) rule: detect use of weak algorithms (DES, MD5), missing encryption
- [ ] Implement CC7.2 (Monitoring) rule: detect missing logging for sensitive operations
- [ ] Add `Rules` field to store active rules configuration
- [ ] Implement `Analyze` method with rule evaluation

### 2.2 Create internal/app/quality/service.go with QualityAuditService
- [ ] Create `QualityAuditService` struct with Analyzer, Reporter, optional DocsScraper
- [ ] Implement `Analyze(ctx, path, minSeverity) (*domain.Report, error)` method
- [ ] Implement severity filtering logic
- [ ] Orchestrate: analyzer → optional enricher → filter → reporter
- [ ] Handle errors at each stage, return meaningful error messages

### 2.3 Implement file traversal for Java source files
- [ ] Add private `findJavaFiles(path string) ([]string, error)` method in analyzer
- [ ] Implement recursive directory traversal using `filepath.Walk`
- [ ] Filter for `.java` extension only
- [ ] Skip directories: `test`, `vendor`, `build`, `.git`, `node_modules`
- [ ] Return absolute paths for files

### 2.4 Implement pattern matching for SOC2 rules
- [ ] Add private `analyzeFile(path string) ([]domain.Finding, error)` method
- [ ] Read file content with `os.ReadFile`
- [ ] Split into lines for line-by-line analysis
- [ ] Apply regex patterns for each SOC2 rule
- [ ] Extract code snippets (5 lines context: 2 before, current, 2 after)
- [ ] Capture line number and column for each finding

## Phase 3: Reporter

HTML generation with self-contained templates.

### 3.1 Create internal/adapters/reporter/html/renderer.go
- [ ] Create `HTMLRenderer` struct implementing `Reporter` interface
- [ ] Implement `Render(ctx, report, outputPath)` method
- [ ] Load template from embedded or file system
- [ ] Execute template with Report data
- [ ] Write output to specified path
- [ ] Handle template execution errors

### 3.2 Create internal/adapters/reporter/html/templates/quality.html.tmpl
- [ ] Create HTML5 template with doctype
- [ ] Add inline CSS: table styles, severity badges, responsive layout
- [ ] Implement sections: summary, findings table, rule details
- [ ] Add severity color coding: CRITICAL=red, HIGH=orange, MEDIUM=yellow, LOW=blue, INFO=gray
- [ ] Ensure no external CDN links (inline all styles)
- [ ] Add JavaScript for sorting/filtering (inline)

### 3.3 Implement severity filtering in service layer
- [ ] Add `FilterBySeverity(findings []domain.Finding, minSeverity domain.Severity) []domain.Finding` method
- [ ] Convert string severity to comparable value
- [ ] Filter findings >= minSeverity threshold
- [ ] Return filtered slice

## Phase 4: CLI Integration

Cobra commands and flags.

### 4.1 Create cmd/goaudit/main.go with quality command
- [ ] Add `quality` subcommand to root cobra command
- [ ] Add `qualityRunE` function as command handler
- [ ] Wire dependencies: SOC2Analyzer, HTMLRenderer, QualityAuditService
- [ ] Execute audit flow and handle errors

### 4.2 Add --output flag (default: quality-report.html)
- [ ] Add `output` flag to quality command
- [ ] Set default value to "quality-report.html"
- [ ] Use flag value in service call
- [ ] Validate output path is writable

### 4.3 Add --severity flag (default: LOW)
- [ ] Add `severity` flag to quality command
- [ ] Define allowed values: CRITICAL, HIGH, MEDIUM, LOW, INFO
- [ ] Set default value to "LOW"
- [ ] Parse and validate severity input
- [ ] Pass parsed severity to service

### 4.4 Add --enrich-suggestions flag
- [ ] Add `enrichSuggestions` boolean flag
- [ ] Initialize DocsScraper only when flag is true
- [ ] Pass enricher to service if flag enabled
- [ ] Handle graceful degradation if scraper unavailable

## Phase 5: Testing

Unit tests, integration tests, and test fixtures.

### 5.1 Write unit tests for domain models
- [ ] Test `Severity` constants exist and have correct string values
- [ ] Test `Finding` struct initialization
- [ ] Test `CompareSeverity` comparison logic
- [ ] Test `Report` and `ReportSection` creation
- [ ] Use table-driven tests for validation

### 5.2 Write table-driven tests for SOC2 analyzer rules
- [ ] Create test table with sample Java code and expected findings
- [ ] Test CC6.1 patterns: hardcoded passwords, missing auth checks
- [ ] Test CC6.7 patterns: weak crypto (DES, MD5), missing encryption
- [ ] Test CC7.2 patterns: missing audit logging
- [ ] Test edge cases: empty files, non-matching code

### 5.3 Write unit tests for QualityAuditService with mocked ports
- [ ] Create mock Analyzer returning predefined findings
- [ ] Create mock Reporter capturing report data
- [ ] Test full audit flow with mock dependencies
- [ ] Test severity filtering behavior
- [ ] Test error propagation from analyzer/reporter

### 5.4 Write integration test for HTML report generation
- [ ] Create golden file test for HTML output
- [ ] Generate report with known findings
- [ ] Compare output to expected golden file
- [ ] Test report structure: header, summary, findings table

## Phase 6: Verification

Code quality checks and end-to-end validation.

### 6.1 Run go vet, staticcheck, golangci-lint
- [ ] Run `go vet ./...` and fix any warnings
- [ ] Run `staticcheck ./...` and address issues
- [ ] Run `golangci-lint run ./...` and resolve findings
- [ ] Ensure all linters pass without errors

### 6.2 Test CLI with sample Java files
- [ ] Create sample Java files with known SOC2 violations
- [ ] Run `go run cmd/goaudit/main.go quality ./...`
- [ ] Verify report is generated with expected findings
- [ ] Test --output flag with custom filename
- --severity flag filtering behavior
- --enrich-suggestions flag behavior (may be no-op if scraper unavailable)

### 6.3 Verify HTML report is self-contained
- [ ] Open generated report in browser
- [ ] Check network tab for external requests
- [ ] Verify no CDN references in HTML source
- [ ] Confirm inline CSS and JS are present