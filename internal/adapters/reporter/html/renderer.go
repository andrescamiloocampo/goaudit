package html

import (
	"context"
	"fmt"
	"os"
	"strings"
	"text/template"

	"github.com/org/goaudit/internal/domain"
	"github.com/org/goaudit/internal/ports"
)

type HTMLRenderer struct {
	template *template.Template
}

func NewHTMLRenderer(tmpl *template.Template) *HTMLRenderer {
	return &HTMLRenderer{template: tmpl}
}

func (r *HTMLRenderer) Render(ctx context.Context, report domain.Report, outputPath string) error {
	if r.template == nil {
		return fmt.Errorf("template not loaded")
	}

	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer file.Close()

	funcs := template.FuncMap{
		"toLower": strings.ToLower,
	}

	err = r.template.Funcs(funcs).Execute(file, report)
	if err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	return nil
}

var _ ports.Reporter = (*HTMLRenderer)(nil)
