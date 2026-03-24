package soc2

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/org/goaudit/internal/domain"
	"github.com/org/goaudit/internal/ports"
)

type RuleConfig struct {
	ID          string
	Name        string
	Pattern     string
	Severity    domain.Severity
	Category    domain.Category
	Description string
	Suggestion  string
}

type RulesConfig struct {
	CC6_1_AccessControl bool
	CC6_7_Encryption    bool
	CC7_2_Monitoring    bool
}

type SOC2Analyzer struct {
	rules RulesConfig
}

func NewSOC2Analyzer(rules RulesConfig) *SOC2Analyzer {
	if rules.CC6_1_AccessControl && rules.CC6_7_Encryption && rules.CC7_2_Monitoring {
		rules.CC6_1_AccessControl = true
		rules.CC6_7_Encryption = true
		rules.CC7_2_Monitoring = true
	}
	return &SOC2Analyzer{rules: rules}
}

func (a *SOC2Analyzer) Analyze(ctx context.Context, path string) ([]domain.Finding, error) {
	files, err := a.findJavaFiles(path)
	if err != nil {
		return nil, err
	}

	var allFindings []domain.Finding
	for _, file := range files {
		findings, err := a.analyzeFile(file)
		if err != nil {
			continue
		}
		allFindings = append(allFindings, findings...)
	}

	return allFindings, nil
}

func (a *SOC2Analyzer) Standard() string {
	return "SOC2"
}

func (a *SOC2Analyzer) findJavaFiles(path string) ([]string, error) {
	var javaFiles []string
	skipDirs := map[string]bool{
		"test": true, "vendor": true, "build": true, ".git": true, "node_modules": true,
	}

	err := filepath.WalkDir(path, func(fullPath string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := strings.ToLower(d.Name())
			if skipDirs[name] {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(strings.ToLower(d.Name()), ".java") {
			absPath, err := filepath.Abs(fullPath)
			if err != nil {
				return nil
			}
			javaFiles = append(javaFiles, absPath)
		}
		return nil
	})

	return javaFiles, err
}

func (a *SOC2Analyzer) analyzeFile(path string) ([]domain.Finding, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(content), "\n")
	var findings []domain.Finding

	patterns := a.getPatterns()

	for ruleID, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		for i, line := range lines {
			if re.MatchString(line) {
				finding := a.createFinding(ruleID, path, i+1, line, lines, i)
				findings = append(findings, finding)
			}
		}
	}

	return findings, nil
}

func (a *SOC2Analyzer) getPatterns() map[string]string {
	return map[string]string{
		"CC6.1-1": `(?i)(password|passwd|pwd|secret|apikey|token)\s*=\s*["'][^"']+["']`,
		"CC6.1-2": `(?i)(username|user)\s*=\s*["'][^"']+["']`,
		"CC6.7-1": `(?i)(DES|MD5)\s*\.`,
		"CC6.7-2": `(?i)(Cipher\.getInstance)\s*\(\s*["']DES|["']MD5`,
		"CC7.2-1": `(?i)log\.(info|debug|warn|error)\s*\(`,
		"CC7.2-2": `(?i)System\.(out|err)\.print`,
	}
}

func (a *SOC2Analyzer) createFinding(ruleID, file string, line int, matchedLine string, allLines []string, index int) domain.Finding {
	start := index - 2
	if start < 0 {
		start = 0
	}
	end := index + 3
	if end > len(allLines) {
		end = len(allLines)
	}

	snippet := strings.TrimSpace(strings.Join(allLines[start:end], "\n"))

	rule := a.getRuleInfo(ruleID)

	return domain.Finding{
		RuleID:      ruleID,
		Title:       rule.Name,
		Description: rule.Description,
		Severity:    rule.Severity,
		Category:    rule.Category,
		File:        file,
		Line:        line,
		Column:      strings.Index(matchedLine, matchedLine),
		Snippet:     snippet,
		Suggestion:  rule.Suggestion,
		Standard:    "SOC2",
		CWE:         "",
	}
}

func (a *SOC2Analyzer) getRuleInfo(ruleID string) RuleConfig {
	rules := map[string]RuleConfig{
		"CC6.1-1": {
			ID:          "CC6.1-1",
			Name:        "Hardcoded Credentials Detected",
			Severity:    domain.SeverityCritical,
			Category:    domain.CategoryAccessControl,
			Description: "Hardcoded credentials detected in source code",
			Suggestion:  "Use environment variables or secure credential management",
		},
		"CC6.1-2": {
			ID:          "CC6.1-2",
			Name:        "Hardcoded Username",
			Severity:    domain.SeverityHigh,
			Category:    domain.CategoryAccessControl,
			Description: "Hardcoded username detected in source code",
			Suggestion:  "Use secure credential management system",
		},
		"CC6.7-1": {
			ID:          "CC6.7-1",
			Name:        "Weak Cryptographic Algorithm",
			Severity:    domain.SeverityHigh,
			Category:    domain.CategoryEncryption,
			Description: "Use of weak cryptographic algorithm (DES/MD5)",
			Suggestion:  "Use AES-256 or SHA-256 for encryption",
		},
		"CC6.7-2": {
			ID:          "CC6.7-2",
			Name:        "Weak Cipher Configuration",
			Severity:    domain.SeverityHigh,
			Category:    domain.CategoryEncryption,
			Description: "Weak cipher configuration detected",
			Suggestion:  "Use strong cipher algorithms like AES",
		},
		"CC7.2-1": {
			ID:          "CC7.2-1",
			Name:        "Logging Detected",
			Severity:    domain.SeverityInfo,
			Category:    domain.CategoryMonitoring,
			Description: "Logging statement found for monitoring",
			Suggestion:  "Ensure sensitive data is not logged",
		},
		"CC7.2-2": {
			ID:          "CC7.2-2",
			Name:        "System.out Usage",
			Severity:    domain.SeverityMedium,
			Category:    domain.CategoryMonitoring,
			Description: "System.out usage instead of proper logging",
			Suggestion:  "Use proper logging framework",
		},
	}

	if rule, ok := rules[ruleID]; ok {
		return rule
	}
	return RuleConfig{
		ID:          ruleID,
		Name:        "Unknown Rule",
		Severity:    domain.SeverityLow,
		Category:    domain.CategoryMonitoring,
		Description: "Unknown rule",
		Suggestion:  "Review rule configuration",
	}
}

var _ ports.Analyzer = (*SOC2Analyzer)(nil)
