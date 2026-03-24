package ports

import (
	"context"

	"github.com/org/goaudit/internal/domain"
)

type Analyzer interface {
	Analyze(ctx context.Context, path string) ([]domain.Finding, error)
	Standard() string
}
