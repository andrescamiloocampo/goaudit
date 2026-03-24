# Proposal: SOC2 Code Quality Audit

## Intent

Implement the first audit capability in goaudit: SOC2 code quality audit for Java source code. This feature enables users to parse Java files, analyze them against SOC2 compliance rules, and generate self-contained HTML reports with findings, severity levels, and remediation suggestions.

## Scope

### In Scope
- SOC2 analyzer in `internal/adapters/analyzer/soc2/`
- Quality service in `internal/app/quality/`
- HTML reporter in `internal/adapters/reporter/html/`
- Ports: `Analyzer`, `Reporter`, `DocsScraper` interfaces
- Domain models: `Finding`, `Report`, `Severity`, `Rule`
- CLI: `quality` subcommand with `--output`, `--severity`, `--enrich-suggestions` flags
- Default output file: `quality-report.html`

### Out of Scope
- OWASP security audit (separate feature)
- Database persistence
- CI/CD integrations
- Multi-language support (Java only for v1)

## Approach

1. Implement domain models in `internal/domain/` (Finding, Report, Severity, Rule)
2. Define ports in `internal/ports/` (Analyzer, Reporter, DocsScraper interfaces)
3. Build SOC2 analyzer adapter in `internal/adapters/analyzer/soc2/` with static analysis rules
4. Create quality service in `internal/app/quality/` orchestrating analysis and reporting
5. Implement HTML renderer in `internal/adapters/reporter/html/` (self-contained, no CDN)
6. Wire CLI in `cmd/goaudit/main.go` with Cobra commands
7. Add `--output`, `--severity`, `--enrich-suggestions` flags

## Affected Areas

| Area | Impact | Description |
|------|--------|-------------|
| `cmd/goaudit/main.go` | Modified | CLI entry point, command wiring |
| `internal/app/quality/service.go` | New | Quality audit orchestration |
| `internal/adapters/analyzer/soc2/analyzer.go` | New | SOC2 static analysis rules |
| `internal/adapters/reporter/html/renderer.go` | Modified | HTML report generation |
| `internal/ports/analyzer.go` | New | Analyzer interface |
| `internal/ports/reporter.go` | New | Reporter interface |
| `internal/ports/scraper.go` | New | DocsScraper interface |
| `internal/domain/finding.go` | New | Finding, Severity types |
| `internal/domain/report.go` | New | Report, ReportSection types |
| `pkg/logger/logger.go` | Modified | Structured logging |
| `pkg/errors/errors.go` | Modified | Typed error definitions |

## Risks

| Risk | Likelihood | Mitigation |
|------|------------|------------|
| Java parsing complexity | Medium | Use existing Go Java parser library or implement subset |
| Rule coverage gaps | Medium | Start with core SOC2 rules (CC6.1, CC6.7, CC7.2), expand iteratively |
| HTML template maintenance | Low | Keep templates modular and well-documented |

## Rollback Plan

1. Revert `cmd/goaudit/main.go` to previous state
2. Remove `internal/app/quality/`, `internal/adapters/analyzer/soc2/` directories
3. Delete `quality-report.html` template if added
4. Keep domain models and ports as they may be reused for OWASP

## Dependencies

- Go 1.21+
- Cobra, Viper (CLI framework)
- html/template (report generation)

## Success Criteria

- [ ] `goaudit quality ./...` generates `quality-report.html` with SOC2 findings
- [ ] `--output` flag changes the report filename
- [ ] `--severity` flag filters findings by minimum severity
- [ ] `--enrich-suggestions` populates suggestions from docs (when available)
- [ ] All findings have: RuleID, Title, Severity, File, Line, Snippet
- [ ] HTML report is self-contained (no external CDN)
- [ ] go vet, staticcheck, golangci-lint pass