# Design: SOC2 Code Quality Audit

## Technical Approach

Implement SOC2 code quality audit for Java using hexagonal architecture. The analyzer performs static analysis on Java source files against SOC2 compliance rules (CC6.1, CC6.7, CC7.2), returning findings that flow through the service layer to an HTML reporter. The architecture follows strict dependency rules: domain has zero external dependencies, app depends only on domain and ports, adapters implement port interfaces.

## Architecture Decisions

### Decision: Static Analysis

**Choice**: Use static analysis (regex-based pattern matching on AST)
**Alternatives**: Dynamic analysis (runtime instrumentation), SAST tools
**Rationale**: No runtime dependencies, fast execution, CI-friendly. Dynamic analysis requires JVM and instrumentation agents, adding complexity. SOC2 rules primarily check code patterns detectable statically.

### Decision: HTML Templates

**Choice**: Use `html/template` package for report generation
**Alternatives**: External template engines (Go templates, Mustache), Pre-rendered HTML
**Rationale**: Standard library, auto-escaping prevents XSS, familiar Go pattern. No external dependencies reduces supply-chain risk, important for SOC2 compliance tools.

### Decision: In-Memory Caching for Doc Scraping

**Choice**: Cache scraped documentation in memory during execution
**Alternatives**: Persistent cache (Redis, SQLite), No caching
**Rationale**: Single-run CLI tool—persistence unnecessary. In-memory prevents redundant HTTP calls when enriching multiple findings. Graceful degradation if docs unavailable.

### Decision: Severity Filtering at Service Layer

**Choice**: Filter findings by minimum severity in QualityAuditService
**Alternatives**: Filter in analyzer, Filter in reporter
**Rationale**: Analyzer should return all findings for audit completeness. Service layer is the orchestration point—appropriate place for filtering logic. Reporter receives pre-filtered data, simplifying rendering.

## Data Flow

```
CLI (Cobra)
    │
    ▼
QualityAuditService.Analyze()
    │
    ├──► SOC2Analyzer.Analyze(path) ──► []Finding
    │         │
    │         └──► File traversal → Pattern matching → Findings
    │
    ├──► (optional) DocsScraper.Enrich(findings) ──► []Finding with suggestions
    │         │
    │         └──► HTTP fetch → Parse → Cache in memory
    │
    ▼
Severity Filter (minSeverity)
    │
    ▼
Report Builder
    │
    ▼
HTMLReporter.Render(report) ──► quality-report.html
```

## File Changes

| File | Action | Description |
|------|--------|-------------|
| `cmd/goaudit/main.go` | Modify | Add `quality` subcommand, wire dependencies |
| `internal/domain/finding.go` | Create | Finding, Severity, Category types |
| `internal/domain/report.go` | Create | Report, ReportSection, Rule types |
| `internal/ports/analyzer.go` | Create | Analyzer interface with Analyze method |
| `internal/ports/reporter.go` | Create | Reporter interface with Render method |
| `internal/ports/scraper.go` | Create | DocsScraper interface with Enrich method |
| `internal/app/quality/service.go` | Create | QualityAuditService orchestrating analysis |
| `internal/adapters/analyzer/soc2/analyzer.go` | Create | SOC2 static analyzer implementing Analyzer port |
| `internal/adapters/reporter/html/renderer.go` | Create | HTML report renderer implementing Reporter port |
| `internal/adapters/reporter/html/templates/quality.html.tmpl` | Create | HTML template with inline CSS |
| `pkg/logger/logger.go` | Modify | Add structured logging support |
| `pkg/errors/errors.go` | Modify | Add typed errors (ErrInvalidPath, ErrAnalysis) |

## Interfaces / Contracts

```go
// internal/ports/analyzer.go
type Analyzer interface {
    Analyze(ctx context.Context, path string) ([]domain.Finding, error)
}
```

```go
// internal/ports/reporter.go
type Reporter interface {
    Render(ctx context.Context, report domain.Report, outputPath string) error
}
```

```go
// internal/ports/scraper.go
type DocsScraper interface {
    Enrich(ctx context.Context, findings []domain.Finding) ([]domain.Finding, error)
}
```

```go
// internal/domain/finding.go
type Severity string

const (
    SeverityCritical Severity = "CRITICAL"
    SeverityHigh      Severity = "HIGH"
    SeverityMedium    Severity = "MEDIUM"
    SeverityLow       Severity = "LOW"
    SeverityInfo      Severity = "INFO"
)

type Finding struct {
    RuleID     string
    Title      string
    Description string
    Severity   Severity
    File       string
    Line       int
    Column     int
    Snippet    string
    Suggestion string
}
```

## Testing Strategy

| Layer | What to Test | Approach |
|-------|-------------|----------|
| Unit | Domain models (Finding, Severity) | Table-driven validation tests |
| Unit | SOC2 analyzer rules | Table-driven rule tests with sample Java code |
| Unit | Service orchestration | Mock ports, verify call sequences |
| Integration | HTML rendering | Golden file tests comparing output |

## Migration / Rollout

No migration required. This is a net-new feature with no data persistence. Domain models and ports are designed for reuse by future OWASP audit feature.
