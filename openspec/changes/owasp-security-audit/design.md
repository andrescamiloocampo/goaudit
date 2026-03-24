# Design: OWASP Security Audit

## Technical Approach

Implement OWASP security audit capability by reusing the SOC2 hexagonal architecture. Create an OWASP analyzer adapter implementing the existing `Analyzer` port with OWASP Top 10 (2021) rules. The security service orchestrates analysis and optional documentation enrichment, then delegates HTML rendering to the existing reporter with a security-specific template. This approach maximizes code reuse and maintains consistency with the SOC2 quality audit feature.

## Architecture Decisions

### Decision: Reuse Domain Models and Ports from SOC2

**Choice**: Use existing `domain.Finding`, `domain.Report`, `domain.Severity`, and port interfaces without modification.
**Alternatives considered**: Create parallel security-specific domain models; extend existing types with security-specific fields.
**Rationale**: The existing domain models are sufficiently general (they include `Standard` field for "SOC2" | "OWASP"). Adding parallel models would violate DRY and increase maintenance burden. The hexagonal architecture's port abstraction allows swapping analyzers without service changes.

### Decision: Implement OWASP Top 10 (2021) Rules

**Choice**: Implement rules A01-A10 from OWASP Top 10 (2021) as static analyzer patterns.
**Alternatives considered**: Dynamic analysis with runtime instrumentation; external API-based vulnerability database.
**Rationale**: Static analysis provides deterministic results without runtime dependencies. The 2021 Top 10 represents the most critical web application security risks. Starting with static rules enables offline operation and fast feedback.

### Decision: Include CWE IDs in Findings

**Choice**: Map each OWASP rule to its corresponding Common Weakness Enumeration (CWE) identifier.
**Alternatives considered**: Use only OWASP rule IDs; use CVE identifiers.
**Rationale**: CWE provides a standardized vulnerability classification that integrates with enterprise security tools and CVE databases. OWASP rule IDs (A01-Injection) are user-friendly but CWE IDs (CWE-89) are machine-parseable.

### Decision: Severity Mapping from OWASP to Internal Levels

**Choice**: Map OWASP risk ratings to internal Severity enum: Critical (A01-A02), High (A03-A04), Medium (A05-A07), Low (A08-A10), Info (informational findings).
**Alternatives considered**: Use OWASP Risk Rating methodology with numeric scores; use only three severity levels.
**Rationale**: The five-level internal Severity aligns with SOC2 for consistency. OWASP's risk methodology requires contextual factors (likelihood, impact) not available at static analysis time, so a conservative mapping based on category severity is more actionable.

## Data Flow

```
┌────────────────┐    ┌─────────────────────┐    ┌──────────────────┐
│ CLI (Cobra)    │───▶│ SecurityAuditService│───▶│ OWASP Analyzer   │
│ security cmd   │    │ internal/app/       │    │ A01-A10 rules    │
└────────────────┘    │ security/           │    └────────┬─────────┘
                     └──────────┬────────────┘               │
                                │                            │
                     ┌──────────▼────────────┐    ┌────────▼────────┐
                     │ Optional: DocsScraper │◀───│ Finding[]       │
                     │ enrich-suggestions     │    │ +CWE,DocURL     │
                     └──────────┬────────────┘    └────────┬────────┘
                                │                          │
                     ┌──────────▼──────────────────────────▼──────┐
                     │ HTML Reporter (reuse)                      │
                     │ internal/adapters/reporter/html/           │
                     └──────────┬─────────────────────────────────┘
                                │
                     ┌──────────▼──────────┐
                     │ security-report.html│
                     └─────────────────────┘
```

## File Changes

| File | Action | Description |
|------|--------|-------------|
| `cmd/goaudit/main.go` | Modify | Add `security` subcommand with Cobra, wire OWASP analyzer, HTML reporter, optional scraper |
| `internal/app/security/service.go` | Create | SecurityAuditService implementing primary port, orchestrates analysis → enrichment → reporting |
| `internal/app/security/service_test.go` | Create | Unit tests with mocked analyzer and scraper |
| `internal/adapters/analyzer/owasp/analyzer.go` | Create | OWASP analyzer with A01-A10 rule implementations, implements `ports.Analyzer` |
| `internal/adapters/analyzer/owasp/rules.go` | Create | Rule definitions: patterns, CWE mappings, severity, doc URLs |
| `internal/adapters/analyzer/owasp/analyzer_test.go` | Create | Table-driven tests for each OWASP rule with sample Java code |
| `internal/adapters/reporter/html/templates/security.html.tmpl` | Create | Security-specific HTML template with severity badges, finding sections |
| `internal/domain/rule.go` | Create | Rule interface if not shared from SOC2 (or reuse from SOC2) |

**Reuse from SOC2 (no changes needed):**
- `internal/domain/finding.go` — Finding, Severity types
- `internal/domain/report.go` — Report, ReportSummary, ReportSection types
- `internal/ports/analyzer.go` — Analyzer interface
- `internal/ports/reporter.go` — Reporter interface
- `internal/ports/scraper.go` — DocsScraper interface
- `internal/adapters/reporter/html/renderer.go` — HTML rendering logic

## Interfaces / Contracts

```go
// Reuse from internal/ports/analyzer.go
type Analyzer interface {
    Analyze(ctx context.Context, targetPath string) ([]domain.Finding, error)
    Standard() string // Returns "OWASP"
}

// Reuse from internal/ports/reporter.go
type Reporter interface {
    Render(ctx context.Context, report domain.Report, outputPath string) error
}

// Reuse from internal/ports/scraper.go
type DocsScraper interface {
    FetchSuggestion(ctx context.Context, ruleID string, docURL string) (string, error)
}
```

## Testing Strategy

| Layer | What to Test | Approach |
|-------|-------------|----------|
| Unit | OWASP rule matching logic | Table-driven tests with Java code snippets, expected findings |
| Unit | SecurityAuditService orchestration | Mock analyzer + scraper, verify call sequences |
| Integration | Full CLI security command | Run against sample Java files, verify HTML output |
| Integration | Severity filtering | Verify --severity flag filters findings correctly |

## Migration / Rollout

No migration required. This is a new feature adding parallel functionality to the existing SOC2 quality audit. The feature is gated behind the `goaudit security` subcommand and does not affect existing behavior.

## Open Questions

- [ ] Should OWASP rules be configurable (enable/disable specific A01-A10 categories)?
- [ ] Should rule severity be user-adjustable via config file?
- [ ] None.
