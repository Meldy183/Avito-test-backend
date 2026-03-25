package logger

import (
	"context"
	"testing"

	"go.uber.org/zap"
)

func TestNew_Dev(t *testing.T) {
	l := New("dev")
	if l == nil {
		t.Fatal("expected non-nil logger")
	}
	ctx := context.Background()
	l.Debug(ctx, "debug msg")
	l.Info(ctx, "info msg")
	l.Warn(ctx, "warn msg")
	l.Error(ctx, "error msg")
}

func TestNew_Prod(t *testing.T) {
	l := New("prod")
	if l == nil {
		t.Fatal("expected non-nil logger")
	}
}

func TestNew_DefaultEnv(t *testing.T) {
	l := New("unknown")
	if l == nil {
		t.Fatal("expected non-nil logger")
	}
}

func TestWith(t *testing.T) {
	l := New("dev")
	l2 := l.With(zap.String("key", "value"))
	if l2 == nil {
		t.Fatal("With returned nil")
	}
}

func TestWithLogger_FromContext(t *testing.T) {
	l := New("dev")
	ctx := WithLogger(context.Background(), l)
	got := FromContext(ctx)
	if got == nil {
		t.Fatal("FromContext returned nil")
	}
}

func TestFromContext_Nop(t *testing.T) {
	got := FromContext(context.Background())
	if got == nil {
		t.Fatal("expected nop logger, got nil")
	}
	// nop logger не должен паниковать
	ctx := context.Background()
	got.Info(ctx, "test")
}

func TestWithFields(t *testing.T) {
	ctx := context.Background()
	ctx2 := WithFields(ctx, zap.String("req_id", "abc"))
	ctx3 := WithFields(ctx2, zap.String("user_id", "xyz"))

	// проверяем что поля накапливаются
	fields := fieldsFromContext(ctx3)
	if len(fields) != 2 {
		t.Errorf("expected 2 fields, got %d", len(fields))
	}
}
