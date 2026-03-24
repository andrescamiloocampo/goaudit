package logger

import (
	"context"
	"log/slog"
	"os"
)

type contextKey string

const (
	keyRequestID contextKey = "request_id"
	keyUserID    contextKey = "user_id"
	keyService   contextKey = "service"
)

var global *slog.Logger

type Logger interface {
	Info(ctx context.Context, msg string, args ...any)
	Warn(ctx context.Context, msg string, args ...any)
	Error(ctx context.Context, msg string, args ...any)
	Debug(ctx context.Context, msg string, args ...any)
}

func Init(level slog.Level, format string) {
	var handler slog.Handler
	opts := &slog.HandlerOptions{Level: level}

	if format == "text" {
		handler = slog.NewTextHandler(os.Stdout, opts)
	} else {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	}
	global = slog.New(handler)
}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, keyRequestID, id)
}

func WithUserID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, keyUserID, id)
}

func WithService(ctx context.Context, svc string) context.Context {
	return context.WithValue(ctx, keyService, svc)
}

func fromContext(ctx context.Context) []any {
	var attrs []any
	if v, ok := ctx.Value(keyRequestID).(string); ok && v != "" {
		attrs = append(attrs, slog.String("request_id", v))
	}
	if v, ok := ctx.Value(keyUserID).(string); ok && v != "" {
		attrs = append(attrs, slog.String("user_id", v))
	}
	if v, ok := ctx.Value(keyService).(string); ok && v != "" {
		attrs = append(attrs, slog.String("service", v))
	}
	return attrs
}

type defaultLogger struct{}

func (d *defaultLogger) Info(ctx context.Context, msg string, args ...any) {
	global.InfoContext(ctx, msg, append(fromContext(ctx), args...)...)
}

func (d *defaultLogger) Warn(ctx context.Context, msg string, args ...any) {
	global.WarnContext(ctx, msg, append(fromContext(ctx), args...)...)
}

func (d *defaultLogger) Error(ctx context.Context, msg string, args ...any) {
	global.ErrorContext(ctx, msg, append(fromContext(ctx), args...)...)
}

func (d *defaultLogger) Debug(ctx context.Context, msg string, args ...any) {
	global.DebugContext(ctx, msg, append(fromContext(ctx), args...)...)
}

func New() Logger {
	return &defaultLogger{}
}
