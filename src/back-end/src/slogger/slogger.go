package slogger

import (
	"context"
	"fmt"
	"log/slog"
	"os"
)

type contextKey string

const slogFieldsKey contextKey = "slog_fields"

// TODO: only in here to avoid a cyclic dependency, we should move into the utils package??
const ENV_KEY_LOG_LEVEL = "LOG_LEVEL"

// ContextHandler wraps another handler and extracts fields from context
type ContextHandler struct {
	slog.Handler
}

// Handle extracts attributes from the context and adds them to the record.
func (h *ContextHandler) Handle(ctx context.Context, r slog.Record) error {
	if attrs, ok := ctx.Value(slogFieldsKey).([]slog.Attr); ok {
		for _, attr := range attrs {
			r.AddAttrs(attr)
		}
	}
	return h.Handler.Handle(ctx, r)
}

// Enabled delegates to the wrapped handler.
func (h *ContextHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.Handler.Enabled(ctx, level)
}

// WithAttrs delegates to the wrapped handler and returns a new ContextHandler.
func (h *ContextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &ContextHandler{Handler: h.Handler.WithAttrs(attrs)}
}

// WithGroup delegates to the wrapped handler and returns a new ContextHandler.
func (h *ContextHandler) WithGroup(name string) slog.Handler {
	return &ContextHandler{Handler: h.Handler.WithGroup(name)}
}

// AppendContextFields adds attributes to the context that ContextHandler will pick up.
// It uses a copy-on-write strategy to ensure thread safety across goroutines.
func AppendContextFields(ctx context.Context, attrs ...slog.Attr) context.Context {
	existing, _ := ctx.Value(slogFieldsKey).([]slog.Attr)

	newAttrs := make([]slog.Attr, len(existing), len(existing)+len(attrs))
	copy(newAttrs, existing)
	newAttrs = append(newAttrs, attrs...)

	return context.WithValue(ctx, slogFieldsKey, newAttrs)
}

func GetLogLevel() slog.Leveler {
	logLevel := os.Getenv(ENV_KEY_LOG_LEVEL)

	switch logLevel {
	case "DEBUG":
		return slog.LevelDebug
	case "WARN":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func InitLogger() {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     GetLogLevel(),
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.SourceKey {
				source, ok := a.Value.Any().(*slog.Source)
				if ok {
					return slog.String(a.Key, fmt.Sprintf("%v:%v", source.File, source.Line))
				}
			}
			return a
		},
	})

	logger := slog.New(&ContextHandler{Handler: handler})
	slog.SetDefault(logger)
}
