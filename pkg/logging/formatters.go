package logging

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Formatter define la interfaz para formatear logs
type Formatter interface {
	Format(LogEntry) ([]byte, error)
}

// TextFormatter formatea logs en texto plano
type TextFormatter struct{}

func (f *TextFormatter) Format(entry LogEntry) ([]byte, error) {
	timestamp := entry.Time.Format("2006-01-02T15:04:05.000Z07:00")
	level := levelNames[entry.Level]

	msg := fmt.Sprintf("%s [%s] %s:%d - %s",
		timestamp, level, entry.File, entry.Line, entry.Message)

	// Agregar campos adicionales
	if len(entry.Fields) > 0 {
		var fields []string
		for k, v := range entry.Fields {
			fields = append(fields, fmt.Sprintf("%s=%v", k, v))
		}
		msg += " | " + strings.Join(fields, " ")
	}

	return []byte(msg + "\n"), nil
}

// JSONFormatter formatea logs en JSON
type JSONFormatter struct{}

func (f *JSONFormatter) Format(entry LogEntry) ([]byte, error) {
	logData := map[string]interface{}{
		"timestamp": entry.Time.Format(time.RFC3339Nano),
		"level":     strings.ToLower(levelNames[entry.Level]),
		"message":   entry.Message,
		"file":      fmt.Sprintf("%s:%d", entry.File, entry.Line),
	}

	// Agregar campos adicionales
	for k, v := range entry.Fields {
		logData[k] = v
	}

	return json.Marshal(logData)
}
