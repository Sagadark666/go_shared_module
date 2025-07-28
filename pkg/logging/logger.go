package logging

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

// Level representa el nivel de log
type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
	FATAL
)

var levelNames = []string{
	"DEBUG",
	"INFO",
	"WARN",
	"ERROR",
	"FATAL",
}

// Logger es la estructura principal
type Logger struct {
	mu          sync.Mutex
	level       Level
	out         io.Writer
	formatter   Formatter
	fields      map[string]interface{}
	callerDepth int
}

// Config configuración del logger
type Config struct {
	Level       Level
	Output      io.Writer
	Formatter   Formatter
	CallerDepth int // Profundidad para obtener información del llamador
}

// New crea un nuevo logger
func New(config Config) *Logger {
	if config.Output == nil {
		config.Output = os.Stdout
	}
	if config.Formatter == nil {
		config.Formatter = &TextFormatter{}
	}
	if config.CallerDepth == 0 {
		config.CallerDepth = 3
	}

	return &Logger{
		level:       config.Level,
		out:         config.Output,
		formatter:   config.Formatter,
		callerDepth: config.CallerDepth,
	}
}

// WithFields crea un nuevo logger con campos adicionales
func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	newFields := make(map[string]interface{})
	for k, v := range l.fields {
		newFields[k] = v
	}
	for k, v := range fields {
		newFields[k] = v
	}

	return &Logger{
		level:       l.level,
		out:         l.out,
		formatter:   l.formatter,
		fields:      newFields,
		callerDepth: l.callerDepth,
	}
}

// SetLevel cambia el nivel de log
func (l *Logger) SetLevel(level Level) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.level = level
}

// Log registra un mensaje
func (l *Logger) log(level Level, msg string, args ...interface{}) {
	if level < l.level {
		return
	}

	// Obtener información del llamador
	_, file, line, ok := runtime.Caller(l.callerDepth)
	if !ok {
		file = "???"
		line = 0
	} else {
		file = filepath.Base(file)
	}

	// Construir entrada
	entry := LogEntry{
		Time:    time.Now(),
		Level:   level,
		Message: fmt.Sprintf(msg, args...),
		File:    file,
		Line:    line,
		Fields:  l.fields,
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

// Métodos para cada nivel
func (l *Logger) Debug(msg string, args ...interface{}) {
	l.log(DEBUG, msg, args...)
}

func (l *Logger) Info(msg string, args ...interface{}) {
	l.log(INFO, msg, args...)
}

func (l *Logger) Warn(msg string, args ...interface{}) {
	l.log(WARN, msg, args...)
}

func (l *Logger) Error(msg string, args ...interface{}) {
	l.log(ERROR, msg, args...)
}

func (l *Logger) Fatal(msg string, args ...interface{}) {
	l.log(FATAL, msg, args...)
	os.Exit(1)
}

// LogEntry representa una entrada de log
type LogEntry struct {
	Time    time.Time
	Level   Level
	Message string
	File    string
	Line    int
	Fields  map[string]interface{}
}
