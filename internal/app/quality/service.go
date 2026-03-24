package quality

import (
	"context"
	"fmt"

	"github.com/org/goaudit/internal/domain"
	"github.com/org/goaudit/internal/ports"
)

type QualityAuditService struct {
	analyzer    ports.Analyzer
	reporter    ports.Reporter
	docsScraper ports.DocsScraper
}

func NewQualityAuditService(analyzer ports.Analyzer, reporter ports.Reporter, scraper ports.DocsScraper) *QualityAuditService {
	return &QualityAuditService{
		analyzer:    analyzer,
		reporter:    reporter,
		docsScraper: scraper,
	}
}

func (s *QualityAuditService) Analyze(ctx context.Context, path string, minSeverity domain.Severity) (*domain.Report, error) {
	findings, err := s.analyzer.Analyze(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("analysis failed: %w", err)
	}

	if s.docsScraper != nil {
		findings, err = s.docsScraper.Enrich(ctx, findings)
		if err != nil {
			return nil, fmt.Errorf("enrichment failed: %w", err)
		}
	}

	filteredFindings := s.FilterBySeverity(findings, minSeverity)

	report := domain.NewReport(
		"SOC2 Quality Audit Report",
		s.analyzer.Standard(),
		path,
		map[string]string{},
	)

	report.Summary = s.calculateSummary(filteredFindings)

	report.Sections = []domain.ReportSection{
		{
			Title:    "SOC2 Compliance Findings",
			Findings: filteredFindings,
		},
	}

	return report, nil
}

func (s *QualityAuditService) FilterBySeverity(findings []domain.Finding, minSeverity domain.Severity) []domain.Finding {
	minLevel := s.severityLevel(minSeverity)
	var filtered []domain.Finding

	for _, f := range findings {
		if s.severityLevel(f.Severity) >= minLevel {
			filtered = append(filtered, f)
		}
	}

	return filtered
}

func (s *QualityAuditService) severityLevel(sev domain.Severity) int {
	levels := map[domain.Severity]int{
		domain.SeverityCritical: 5,
		domain.SeverityHigh:     4,
		domain.SeverityMedium:   3,
		domain.SeverityLow:      2,
		domain.SeverityInfo:     1,
	}
	return levels[sev]
}

func (s *QualityAuditService) calculateSummary(findings []domain.Finding) domain.ReportSummary {
	summary := domain.ReportSummary{Total: len(findings)}

	for _, f := range findings {
		switch f.Severity {
		case domain.SeverityCritical:
			summary.Critical++
		case domain.SeverityHigh:
			summary.High++
		case domain.SeverityMedium:
			summary.Medium++
		case domain.SeverityLow:
			summary.Low++
		case domain.SeverityInfo:
			summary.Info++
		}
	}

	return summary
}

func (s *QualityAuditService) Render(ctx context.Context, report *domain.Report, outputPath string) error {
	return s.reporter.Render(ctx, *report, outputPath)
}
