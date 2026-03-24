package domain

import "time"

type Rule struct {
	ID             string
	Name           string
	Description    string
	Category       Category
	Recommendation string
}

type ReportSection struct {
	Title    string
	Findings []Finding
}

type Report struct {
	Title      string
	Timestamp  time.Time
	Summary    ReportSummary
	Sections   []ReportSection
	Metadata   map[string]string
	Standard   string
	TargetPath string
}

type ReportSummary struct {
	Total    int
	Critical int
	High     int
	Medium   int
	Low      int
	Info     int
}

func NewReport(title, standard, targetPath string, metadata map[string]string) *Report {
	return &Report{
		Title:      title,
		Timestamp:  time.Now(),
		Standard:   standard,
		TargetPath: targetPath,
		Metadata:   metadata,
		Sections:   []ReportSection{},
		Summary:    ReportSummary{},
	}
}
