package ports

import (
	"context"

	"github.com/org/goaudit/internal/domain"
)

type Reporter interface {
	Render(ctx context.Context, report domain.Report, outputPath string) error
}
