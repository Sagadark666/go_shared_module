package logging

import (
	"context"
	"os"
)

type contextKey struct{}

// FromContext obtiene el logger del contexto
func FromContext(ctx context.Context) *Logger {
	if logger, ok := ctx.Value(contextKey{}).(*Logger); ok {
		return logger
	}
	return DefaultLogger
}

// WithContext agrega un logger al contexto
func WithContext(ctx context.Context, logger *Logger) context.Context {
	return context.WithValue(ctx, contextKey{}, logger)
}

// WithFieldsContext crea un nuevo contexto con campos adicionales
func WithFieldsContext(ctx context.Context, fields map[string]interface{}) context.Context {
	logger := FromContext(ctx)
	return WithContext(ctx, logger.WithFields(fields))
}

// Logger global por defecto
var DefaultLogger = New(Config{
	Level:       INFO,
	Output:      os.Stdout,
	Formatter:   &TextFormatter{},
	CallerDepth: 3,
})
