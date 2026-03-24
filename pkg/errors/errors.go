package errors

import "fmt"

type Kind string

const (
	KindInvalidPath  Kind = "INVALID_PATH"
	KindAnalysis     Kind = "ANALYSIS_ERROR"
	KindRendering    Kind = "RENDERING_ERROR"
	KindFileNotFound Kind = "FILE_NOT_FOUND"
)

type AppError struct {
	Kind    Kind
	Message string
	Cause   error
}

func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Kind, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%s] %s", e.Kind, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Cause
}

func (e *AppError) Is(target error) bool {
	if t, ok := target.(*AppError); ok {
		return e.Kind == t.Kind
	}
	return false
}

func New(kind Kind, message string, cause error) *AppError {
	return &AppError{Kind: kind, Message: message, Cause: cause}
}

var (
	ErrInvalidPath  = New(KindInvalidPath, "invalid path provided", nil)
	ErrAnalysis     = New(KindAnalysis, "analysis failed", nil)
	ErrRendering    = New(KindRendering, "rendering failed", nil)
	ErrFileNotFound = New(KindFileNotFound, "file not found", nil)
)
