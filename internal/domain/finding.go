package domain

type Severity string

const (
	SeverityCritical Severity = "CRITICAL"
	SeverityHigh     Severity = "HIGH"
	SeverityMedium   Severity = "MEDIUM"
	SeverityLow      Severity = "LOW"
	SeverityInfo     Severity = "INFO"
)

type Category string

const (
	CategoryAccessControl            Category = "AccessControl"
	CategoryEncryption               Category = "Encryption"
	CategoryMonitoring               Category = "Monitoring"
	CategoryBrokenAccessControl      Category = "BrokenAccessControl"
	CategoryCryptographicFailures    Category = "CryptographicFailures"
	CategoryInjection                Category = "Injection"
	CategoryInsecureDesign           Category = "InsecureDesign"
	CategorySecurityMisconfiguration Category = "SecurityMisconfiguration"
	CategoryVulnerableComponents     Category = "VulnerableComponents"
	CategoryIdentificationAuth       Category = "IdentificationAuthentication"
	CategorySoftwareIntegrity        Category = "SoftwareIntegrity"
	CategorySecurityLogging          Category = "SecurityLogging"
	CategorySSRF                     Category = "SSRF"
)

type Finding struct {
	RuleID      string
	Title       string
	Description string
	Severity    Severity
	File        string
	Line        int
	Column      int
	Snippet     string
	Suggestion  string
	Category    Category
	Standard    string
	CWE         string
}

func CompareSeverity(a, b Severity) int {
	order := map[Severity]int{
		SeverityCritical: 5,
		SeverityHigh:     4,
		SeverityMedium:   3,
		SeverityLow:      2,
		SeverityInfo:     1,
	}
	return order[a] - order[b]
}
