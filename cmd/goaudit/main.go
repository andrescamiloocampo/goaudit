package main

import (
	"context"
	"fmt"
	"os"
	"text/template"

	"github.com/spf13/cobra"

	"github.com/org/goaudit/internal/adapters/analyzer/owasp"
	"github.com/org/goaudit/internal/adapters/analyzer/soc2"
	"github.com/org/goaudit/internal/adapters/reporter/html"
	"github.com/org/goaudit/internal/app/quality"
	"github.com/org/goaudit/internal/app/security"
	"github.com/org/goaudit/internal/domain"
)

var (
	output            string
	severity          string
	enrichSuggestions bool
)

var qualityCmd = &cobra.Command{
	Use:   "quality",
	Short: "Run SOC2 quality audit",
	Long:  "Analyzes Java source code for SOC2 compliance issues",
	RunE:  qualityRunE,
}

var securityCmd = &cobra.Command{
	Use:   "security",
	Short: "Run OWASP security audit",
	Long:  "Analyzes Java source code for OWASP Top 10 (2021) security vulnerabilities",
	RunE:  securityRunE,
}

func init() {
	qualityCmd.Flags().StringVarP(&output, "output", "o", "quality-report.html", "Output file path")
	qualityCmd.Flags().StringVarP(&severity, "severity", "s", "LOW", "Minimum severity level (CRITICAL, HIGH, MEDIUM, LOW, INFO)")
	qualityCmd.Flags().BoolVar(&enrichSuggestions, "enrich-suggestions", false, "Enrich findings with suggestions from documentation")

	securityCmd.Flags().StringVarP(&output, "output", "o", "security-report.html", "Output file path")
	securityCmd.Flags().StringVarP(&severity, "severity", "s", "LOW", "Minimum severity level (CRITICAL, HIGH, MEDIUM, LOW, INFO)")
	securityCmd.Flags().BoolVar(&enrichSuggestions, "enrich-suggestions", false, "Enrich findings with suggestions from documentation")
}

func main() {
	rootCmd := &cobra.Command{
		Use:   "goaudit",
		Short: "Audit Tool",
		Long:  "A tool for performing compliance and security audits on Java source code",
	}

	rootCmd.AddCommand(qualityCmd)
	rootCmd.AddCommand(securityCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func qualityRunE(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("path argument is required")
	}

	path := args[0]

	tmpl, err := template.ParseFiles("internal/adapters/reporter/html/templates/quality.html.tmpl")
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	analyzer := soc2.NewSOC2Analyzer(soc2.RulesConfig{
		CC6_1_AccessControl: true,
		CC6_7_Encryption:    true,
		CC7_2_Monitoring:    true,
	})

	reporter := html.NewHTMLRenderer(tmpl)

	service := quality.NewQualityAuditService(analyzer, reporter, nil)

	minSev := domain.Severity(severity)
	report, err := service.Analyze(context.Background(), path, minSev)
	if err != nil {
		return fmt.Errorf("audit failed: %w", err)
	}

	err = service.Render(context.Background(), report, output)
	if err != nil {
		return fmt.Errorf("failed to render report: %w", err)
	}

	fmt.Printf("Audit complete. Report written to: %s\n", output)
	fmt.Printf("Total findings: %d\n", report.Summary.Total)

	return nil
}

func securityRunE(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("path argument is required")
	}

	path := args[0]

	tmpl, err := template.ParseFiles("internal/adapters/reporter/html/templates/security.html.tmpl")
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	analyzer := owasp.NewOWASPAnalyzer()

	reporter := html.NewHTMLRenderer(tmpl)

	service := security.NewSecurityAuditService(analyzer, reporter, nil)

	minSev := domain.Severity(severity)
	report, err := service.Analyze(context.Background(), path, minSev)
	if err != nil {
		return fmt.Errorf("audit failed: %w", err)
	}

	err = service.Render(context.Background(), report, output)
	if err != nil {
		return fmt.Errorf("failed to render report: %w", err)
	}

	fmt.Printf("Security audit complete. Report written to: %s\n", output)
	fmt.Printf("Total findings: %d\n", report.Summary.Total)

	return nil
}
