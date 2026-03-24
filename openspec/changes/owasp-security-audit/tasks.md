# Tasks: OWASP Security Audit

**Project:** goaudit  
**Change:** owasp-security-audit  
**Mode:** openspec

This feature reuses domain models and ports from SOC2. Tasks focus on NEW components only.

---

## Phase 1: OWASP Analyzer

### 1.1 Create rule definitions
- [ ] **Task:** Create `internal/adapters/analyzer/owasp/rules.go`
- [ ] **Description:** Define OWASP Top 10 (2021) rule structs with: RuleID, Title, Description, CWEID, Severity, Pattern (regex), DocURL
- [ ] **Rules:** A01 Broken Access Control, A02 Cryptographic Failures, A03 Injection, A04 Insecure Design, A05 Security Misconfiguration, A06 Vulnerable Components, A07 Auth Failures, A08 Data Integrity Failures, A09 Logging Failures, A10 SSRF

### 1.2 Create analyzer adapter
- [ ] **Task:** Create `internal/adapters/analyzer/owasp/analyzer.go`
- [ ] **Description:** Implement `ports.Analyzer` interface with `Analyze(ctx, targetPath)` returning `[]domain.Finding`
- [ ] **Dependencies:** Reuse `ports.Analyzer`, `domain.Finding`, `domain.Severity` from SOC2

### 1.3 Implement A01:2021 Broken Access Control
- [ ] **Task:** Implement detection for A01 rules
- [ ] **Patterns:** Missing access modifiers, exposed serialization endpoints, directory traversal, SSRF
- [ ] **CWE:** CWE-284, CWE-285, CWE-639

### 1.4 Implement A02:2021 Cryptographic Failures
- [ ] **Task:** Implement detection for A02 rules
- [ ] **Patterns:** Weak hashing (MD5, SHA1), hardcoded keys, weak SSL, missing encryption
- [ ] **CWE:** CWE-310, CWE-311, CWE-312

### 1.5 Implement A03:2021 Injection
- [ ] **Task:** Implement detection for A03 rules
- [ ] **Patterns:** SQL injection, XSS, command injection, LDAP injection, XML injection
- [ ] **CWE:** CWE-89, CWE-79, CWE-78

### 1.6 Implement A04-A10 remaining rules
- [ ] **Task:** Implement detection for A04-A10
- [ ] **A04 Insecure Design:** Missing validation, hardcoded credentials in config
- [ ] **A05 Security Misconfiguration:** Debug enabled, default credentials, missing headers
- [ ] **A06 Vulnerable Components:** Known CVE detection (skip for v1)
- [ ] **A07 Auth Failures:** Weak password, session fixation, missing lockout
- [ ] **A08 Data Integrity Failures:** Missing integrity check, insecure deserialization
- [ ] **A09 Logging Failures:** Sensitive data in logs, missing logging
- [ ] **A10 SSRF:** URL injection, missing validation

---

## Phase 2: Security Service

### 2.1 Create SecurityAuditService
- [ ] **Task:** Create `internal/app/security/service.go`
- [ ] **Description:** Implement service struct with: analyzer (port Analyzer), scraper (port DocsScraper), reporter (port Reporter)
- [ ] **Methods:**
  - `RunSecurityAudit(ctx, targetPath, outputPath, minSeverity, enrichSuggestions) error`
  - Orchestrates: analyze -> filter by severity -> optionally enrich -> report

### 2.2 Service orchestration
- [ ] **Task:** Implement service logic
- [ ] **Flow:** Call analyzer.Analyze() → filter findings by severity → if enrichSuggestions, call scraper → call reporter.Render()

---

## Phase 3: Security Reporter

### 3.1 Create security HTML template
- [ ] **Task:** Create `internal/adapters/reporter/html/templates/security.html.tmpl`
- [ ] **Description:** Create template reusing base structure from SOC2 but with security-specific sections

### 3.2 Customize template
- [ ] **Task:** Add security-specific UI elements
- [ ] **Elements:** CWE badges, severity color coding (CRITICAL=red, HIGH=orange, MEDIUM=yellow, LOW=blue, INFO=gray), finding cards with code snippets

---

## Phase 4: CLI Integration

### 4.1 Add security subcommand
- [ ] **Task:** Modify `cmd/goaudit/main.go`
- [ ] **Description:** Add `security` command to root Cobra CLI

### 4.2 Add --output flag
- [ ] **Task:** Implement output flag
- [ ] **Default:** security-report.html

### 4.3 Add --severity flag
- [ ] **Task:** Implement severity filter flag
- [ ] **Default:** INFO (show all)
- **Options:** CRITICAL, HIGH, MEDIUM, LOW, INFO

### 4.4 Add --enrich-suggestions flag
- [ ] **Task:** Implement enrichment flag
- [ ] **Description:** Enable fetching remediation suggestions from docs

---

## Phase 5: Testing

### 5.1 OWASP analyzer tests
- [ ] **Task:** Create `internal/adapters/analyzer/owasp/analyzer_test.go`
- [ ] **Approach:** Table-driven tests with Java code snippets and expected findings
- [ ] **Coverage:** At least 3 test cases per OWASP rule (A01-A10)

### 5.2 Security service tests
- [ ] **Task:** Create `internal/app/security/service_test.go`
- [ ] **Approach:** Unit tests with mocked analyzer, scraper, reporter ports

### 5.3 Integration test for HTML report
- [ ] **Task:** Create integration test for full security report generation
- [ ] **Approach:** Run CLI against sample Java files, verify HTML output contains findings

---

## Phase 6: Verification

### 6.1 Lint verification
- [ ] **Task:** Run `go vet`, `staticcheck`, `golangci-lint`
- [ ] **Expected:** All pass with no warnings

### 6.2 CLI functional test
- [ ] **Task:** Run `goaudit security` against sample Java files containing vulnerabilities
- [ ] **Verify:** Report generated with correct findings

### 6.3 CWE ID verification
- [ ] **Task:** Verify all findings include CWE IDs
- [ ] **Expected:** Each finding has CWEID field populated

### 6.4 HTML self-contained verification
- [ ] **Task:** Verify HTML report has no external CDN dependencies
- [ ] **Expected:** All CSS and JS embedded inline

---

## Dependencies

- Domain models: `internal/domain/finding.go`, `internal/domain/report.go` (reused from SOC2)
- Ports: `internal/ports/analyzer.go`, `internal/ports/reporter.go`, `internal/ports/scraper.go` (reused from SOC2)
- HTML renderer: `internal/adapters/reporter/html/renderer.go` (reused from SOC2)

## Notes

- Tasks assume SOC2 domain models and ports are already available
- Phase order reflects implementation dependency (analyzer before service, service before CLI)
- Testing can begin after Phase 1 (analyzer exists)
- Verification runs after all implementation phases complete