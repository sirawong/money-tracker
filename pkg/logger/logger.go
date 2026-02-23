package logger

import (
	"context"
	"log/slog"
	"os"
	"strings"
	"sync"
)

type loggerKey struct{}

type Logger struct {
	baseLogger *slog.Logger
}

var (
	globalLogger *Logger
	once         sync.Once
)

func NewLogger(level string) *Logger {
	var logLevel slog.Level

	switch strings.ToLower(level) {
	case "debug":
		logLevel = slog.LevelDebug
	case "info":
		logLevel = slog.LevelInfo
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	})
	base := slog.New(handler)
	return &Logger{baseLogger: base}
}

func ProvideGlobalLogger() *Logger {
	once.Do(func() {
		level := os.Getenv("LOG_LEVEL")
		if level == "" {
			level = "info"
		}
		globalLogger = NewLogger(level)
	})
	return globalLogger
}

func GetGlobalLogger() *Logger {
	if globalLogger == nil {
		ProvideGlobalLogger()
	}
	return globalLogger
}

func (l *Logger) Context(ctx context.Context) *slog.Logger {
	if lg, ok := ctx.Value(loggerKey{}).(*slog.Logger); ok {
		return lg
	}
	return l.baseLogger
}

func (l *Logger) WithContext(ctx context.Context, fields ...any) context.Context {
	logger := l.baseLogger.With(fields...)
	return context.WithValue(ctx, loggerKey{}, logger)
}

func (l *Logger) Info(msg string, args ...any) {
	l.baseLogger.Info(msg, args...)
}

func (l *Logger) Debug(msg string, args ...any) {
	l.baseLogger.Debug(msg, args...)
}

func (l *Logger) Warn(msg string, args ...any) {
	l.baseLogger.Warn(msg, args...)
}

func (l *Logger) Error(msg string, err error, args ...any) {
	allArgs := append(args, "error", err)
	l.baseLogger.Error(msg, allArgs...)
}

func (l *Logger) InfoContext(ctx context.Context, msg string, args ...any) {
	l.Context(ctx).Info(msg, args...)
}

func (l *Logger) DebugContext(ctx context.Context, msg string, args ...any) {
	l.Context(ctx).Debug(msg, args...)
}

func (l *Logger) WarnContext(ctx context.Context, msg string, args ...any) {
	l.Context(ctx).Warn(msg, args...)
}

func (l *Logger) ErrorContext(ctx context.Context, err error, args ...any) {
	allArgs := append(args, "error", err)
	l.Context(ctx).Error(err.Error(), allArgs...)
}

func Info(msg string, args ...any) {
	GetGlobalLogger().Info(msg, args...)
}

func Debug(msg string, args ...any) {
	GetGlobalLogger().Debug(msg, args...)
}

func Warn(msg string, args ...any) {
	GetGlobalLogger().Warn(msg, args...)
}

func Error(msg string, err error, args ...any) {
	GetGlobalLogger().Error(msg, err, args...)
}

func InfoContext(ctx context.Context, msg string, args ...any) {
	GetGlobalLogger().InfoContext(ctx, msg, args...)
}

func DebugContext(ctx context.Context, msg string, args ...any) {
	GetGlobalLogger().DebugContext(ctx, msg, args...)
}

func WarnContext(ctx context.Context, msg string, args ...any) {
	GetGlobalLogger().WarnContext(ctx, msg, args...)
}

func ErrorContext(ctx context.Context, err error, args ...any) {
	GetGlobalLogger().ErrorContext(ctx, err, args...)
}

func (l *Logger) ErrorContextWithMsg(ctx context.Context, msg string, err error, args ...any) {
	allArgs := append(args, "error", err)
	l.Context(ctx).Error(msg, allArgs...)
}

func ErrorContextWithMsg(ctx context.Context, msg string, err error, args ...any) {
	GetGlobalLogger().ErrorContextWithMsg(ctx, msg, err, args...)
}

func WithFields(ctx context.Context, fields ...any) context.Context {
	return GetGlobalLogger().WithContext(ctx, fields...)
}
