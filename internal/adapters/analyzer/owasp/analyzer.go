package owasp

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/org/goaudit/internal/domain"
	"github.com/org/goaudit/internal/ports"
)

type OWASPAnalyzer struct {
	rules []RuleConfig
}

func NewOWASPAnalyzer() *OWASPAnalyzer {
	return &OWASPAnalyzer{
		rules: OWASPRules,
	}
}

func (a *OWASPAnalyzer) Analyze(ctx context.Context, path string) ([]domain.Finding, error) {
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

func (a *OWASPAnalyzer) Standard() string {
	return "OWASP"
}

func (a *OWASPAnalyzer) findJavaFiles(path string) ([]string, error) {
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

func (a *OWASPAnalyzer) analyzeFile(path string) ([]domain.Finding, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(content), "\n")
	var findings []domain.Finding

	for _, rule := range a.rules {
		re := regexp.MustCompile(rule.Pattern)
		for i, line := range lines {
			if re.MatchString(line) {
				finding := a.createFinding(rule, path, i+1, line, lines, i)
				findings = append(findings, finding)
			}
		}
	}

	return findings, nil
}

func (a *OWASPAnalyzer) createFinding(rule RuleConfig, file string, line int, matchedLine string, allLines []string, index int) domain.Finding {
	start := index - 2
	if start < 0 {
		start = 0
	}
	end := index + 3
	if end > len(allLines) {
		end = len(allLines)
	}

	snippet := strings.TrimSpace(strings.Join(allLines[start:end], "\n"))

	return domain.Finding{
		RuleID:      rule.ID,
		Title:       rule.Name,
		Description: rule.Description,
		Severity:    rule.Severity,
		Category:    domain.Category(rule.Category),
		File:        file,
		Line:        line,
		Column:      strings.Index(matchedLine, matchedLine),
		Snippet:     snippet,
		Suggestion:  rule.Suggestion,
		Standard:    "OWASP",
		CWE:         rule.CWE,
	}
}

var _ ports.Analyzer = (*OWASPAnalyzer)(nil)
