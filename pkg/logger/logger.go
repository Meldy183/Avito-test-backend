package logger

import (
	"context"
	"fmt"
	"os"

	"go.uber.org/zap"
)

type contextKey struct{}
type loggerKey struct{}

type Logger interface {
	Debug(ctx context.Context, msg string, fields ...zap.Field)
	Info(ctx context.Context, msg string, fields ...zap.Field)
	Warn(ctx context.Context, msg string, fields ...zap.Field)
	Error(ctx context.Context, msg string, fields ...zap.Field)
	With(fields ...zap.Field) Logger
}

type L struct {
	z *zap.Logger
}

func New(env string) Logger {
	var cfg zap.Config
	switch env {
	case "dev":
		cfg = zap.NewDevelopmentConfig()
	case "prod":
		cfg = zap.NewProductionConfig()
	default:
		fmt.Fprintln(os.Stderr, "No logger env sent; default dev used")
		cfg = zap.NewDevelopmentConfig()
	}
	logger, err := cfg.Build()
	if err != nil {
		panic(err)
	}
	return &L{z: logger}
}

func (l *L) With(fields ...zap.Field) Logger {
	return &L{z: l.z.With(fields...)}
}

func (l *L) Debug(ctx context.Context, msg string, fields ...zap.Field) {
	l.z.Debug(msg, append(fields, fieldsFromContext(ctx)...)...)
}

func (l *L) Info(ctx context.Context, msg string, fields ...zap.Field) {
	l.z.Info(msg, append(fields, fieldsFromContext(ctx)...)...)
}

func (l *L) Warn(ctx context.Context, msg string, fields ...zap.Field) {
	l.z.Warn(msg, append(fields, fieldsFromContext(ctx)...)...)
}

func (l *L) Error(ctx context.Context, msg string, fields ...zap.Field) {
	l.z.Error(msg, append(fields, fieldsFromContext(ctx)...)...)
}

func fieldsFromContext(ctx context.Context) []zap.Field {
	fields, _ := ctx.Value(contextKey{}).([]zap.Field)
	return fields
}

// WithFields добавляет поля в контекст — они автоматически попадут в каждый лог-вызов.
func WithFields(ctx context.Context, fields ...zap.Field) context.Context {
	existing, _ := ctx.Value(contextKey{}).([]zap.Field)
	merged := make([]zap.Field, len(existing)+len(fields))
	copy(merged, existing)
	copy(merged[len(existing):], fields)
	return context.WithValue(ctx, contextKey{}, merged)
}

func WithLogger(ctx context.Context, l Logger) context.Context {
	return context.WithValue(ctx, loggerKey{}, l)
}

// FromContext возвращает nop-логгер если в контексте ничего нет.
func FromContext(ctx context.Context) Logger {
	l, ok := ctx.Value(loggerKey{}).(Logger)
	if !ok {
		return &L{z: zap.NewNop()}
	}
	return l
}
