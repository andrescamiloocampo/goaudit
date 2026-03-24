package ports

import (
	"context"

	"github.com/org/goaudit/internal/domain"
)

type DocsScraper interface {
	Enrich(ctx context.Context, findings []domain.Finding) ([]domain.Finding, error)
}
