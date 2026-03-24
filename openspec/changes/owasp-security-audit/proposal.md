# Proposal: OWASP Security Audit

## Intent

Implement OWASP security audit capability for Java source code in goaudit. This feature enables users to parse Java files, analyze them against OWASP Top 10+ vulnerabilities, and generate self-contained HTML reports with findings, severity levels (CRITICAL, HIGH, MEDIUM, LOW, INFO), code snippets, and remediation suggestions.

## Scope

### In Scope
- OWASP analyzer in `internal/adapters/analyzer/owasp/`
- Security service in `internal/app/security/`
- HTML reporter (reuse from `internal/adapters/reporter/html/`)
- Ports: reuse existing `Analyzer`, `Reporter`, `DocsScraper` interfaces
- Domain models: reuse `Finding`, `Report`, `Severity`, `Rule` from SOC2
- CLI: `security` subcommand with `--output`, `--severity`, `--enrich-suggestions` flags
- Default output file: `security-report.html`

### Out of Scope
- Real-time vulnerability database updates (static rules only for v1)
- Integration with external security tools (SAST)
- Database persistence
- CI/CD integrations

## Approach

1. Reuse domain models and ports from SOC2 (no changes needed)
2. Build OWASP analyzer adapter in `internal/adapters/analyzer/owasp/` with OWASP Top 10 rules
3. Create security service in `internal/app/security/` orchestrating analysis and reporting
4. Wire CLI in `cmd/goaudit/main.go` with Cobra `security` command
5. Reuse HTML renderer with security-specific templates
6. Add flags: `--output`, `--severity`, `--enrich-suggestions`

## Affected Areas

| Area | Impact | Description |
|------|--------|-------------|
| `cmd/goaudit/main.go` | Modified | Add `security` subcommand |
| `internal/app/security/service.go` | New | Security audit orchestration |
| `internal/adapters/analyzer/owasp/analyzer.go` | New | OWASP vulnerability rules |
| `internal/adapters/reporter/html/` | Modified | Reuse with security templates |
| `internal/ports/` | Modified | Reuse existing interfaces |
| `internal/domain/` | Modified | Reuse existing models |

## Risks

| Risk | Likelihood | Mitigation |
|------|------------|------------|
| OWASP rule coverage | Medium | Start with Top 10 (A01-A10), expand iteratively |
| False positives | Medium | Implement confidence levels, allow suppression |
| Java parsing edge cases | Low | Test with diverse Java codebase samples |

## Rollback Plan

1. Revert `cmd/goaudit/main.go` to remove `security` command
2. Remove `internal/app/security/`, `internal/adapters/analyzer/owasp/` directories
3. Keep domain models and ports as they are shared with SOC2
4. No database or persistent state to clean up

## Dependencies

- Go 1.21+
- Cobra, Viper (CLI framework)
- Existing domain models and ports from SOC2
- html/template (report generation)

## Success Criteria

- [ ] `goaudit security ./...` generates `security-report.html` with OWASP findings
- [ ] `--output` flag changes the report filename
- [ ] `--severity` flag filters findings by minimum severity
- [ ] `--enrich-suggestions` populates remediation suggestions from docs
- [ ] All findings have: RuleID, Title, Severity, File, Line, Snippet, CWE ID
- [ ] Severity levels: CRITICAL, HIGH, MEDIUM, LOW, INFO
- [ ] HTML report is self-contained (no external CDN)
- [ ] go vet, staticcheck, golangci-lint pass
