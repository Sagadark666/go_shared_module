package logging

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// Hook define un hook de logging
type Hook interface {
	Process(entry *LogEntry)
}

// HookFunc es un hook funcional
type HookFunc func(entry *LogEntry)

func (f HookFunc) Process(entry *LogEntry) {
	f(entry)
}

// Logger con hooks
type HookedLogger struct {
	*Logger
	hooks []Hook
}

func NewHookedLogger(logger *Logger) *HookedLogger {
	return &HookedLogger{
		Logger: logger,
	}
}

func (l *HookedLogger) AddHook(hook Hook) {
	l.hooks = append(l.hooks, hook)
}

func (l *HookedLogger) log(level Level, msg string, args ...interface{}) {
	// Crear entrada
	_, file, line, ok := runtime.Caller(l.callerDepth)
	if !ok {
		file = "???"
		line = 0
	} else {
		file = filepath.Base(file)
	}

	entry := LogEntry{
		Time:    time.Now(),
		Level:   level,
		Message: fmt.Sprintf(msg, args...),
		File:    file,
		Line:    line,
		Fields:  l.fields,
	}

	// Procesar hooks
	for _, hook := range l.hooks {
		hook.Process(&entry)
	}

	// Formatear y escribir
	l.mu.Lock()
	defer l.mu.Unlock()
	formatted, err := l.formatter.Format(entry)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error formatting log: %v\n", err)
		return
	}

	if _, err := l.out.Write(formatted); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing log: %v\n", err)
	}
}
