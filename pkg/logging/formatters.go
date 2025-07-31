package logging

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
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

// ✅ PrettyJSONFormatter - JSON pero legible para debugging en producción
type PrettyJSONFormatter struct {
	Indent bool
}

func (f *PrettyJSONFormatter) Format(entry LogEntry) ([]byte, error) {
	logData := map[string]interface{}{
		"timestamp": entry.Time.Format(time.RFC3339),
		"level":     strings.ToLower(levelNames[entry.Level]),
		"message":   entry.Message,
		"file":      fmt.Sprintf("%s:%d", entry.File, entry.Line),
	}

	// Agregar campos adicionales
	for k, v := range entry.Fields {
		logData[k] = v
	}

	if f.Indent {
		// JSON con indentación para debugging
		data, err := json.MarshalIndent(logData, "", "  ")
		if err != nil {
			return nil, err
		}
		return append(data, '\n'), nil
	}

	// JSON compacto para producción
	return json.Marshal(logData)
}

// ✅ DevelopmentFormatter - Formato amigable para desarrollo
type DevelopmentFormatter struct {
	EnableColors bool
	CompactMode  bool
}

func (f *DevelopmentFormatter) Format(entry LogEntry) ([]byte, error) {
	var output strings.Builder

	// Timestamp más legible
	timestamp := entry.Time.Format("15:04:05.000")

	// Level con colores y emojis
	levelStr := f.formatLevel(entry.Level)

	// Información básica en una línea
	output.WriteString(fmt.Sprintf("%s %s %s\n",
		timestamp, levelStr, f.formatFileInfo(entry.File, entry.Line)))

	// Mensaje principal con emoji
	output.WriteString(fmt.Sprintf("  📝 %s\n", entry.Message))

	// Campos organizados y legibles
	if len(entry.Fields) > 0 {
		if f.CompactMode {
			output.WriteString(f.formatFieldsCompact(entry.Fields))
		} else {
			output.WriteString(f.formatFieldsExpanded(entry.Fields))
		}
	}

	output.WriteString("\n") // Línea en blanco para separar entries

	return []byte(output.String()), nil
}

func (f *DevelopmentFormatter) formatLevel(level Level) string {
	if !f.EnableColors {
		return f.getLevelEmoji(level) + " [" + levelNames[level] + "]"
	}

	// Colores ANSI
	var color string
	switch level {
	case DEBUG:
		color = "\033[36m" // Cyan
	case INFO:
		color = "\033[32m" // Verde
	case WARN:
		color = "\033[33m" // Amarillo
	case ERROR:
		color = "\033[31m" // Rojo
	case FATAL:
		color = "\033[35m" // Magenta
	default:
		color = "\033[0m" // Reset
	}

	reset := "\033[0m"
	return color + f.getLevelEmoji(level) + " [" + levelNames[level] + "]" + reset
}

func (f *DevelopmentFormatter) getLevelEmoji(level Level) string {
	switch level {
	case DEBUG:
		return "🔍"
	case INFO:
		return "ℹ️"
	case WARN:
		return "⚠️"
	case ERROR:
		return "❌"
	case FATAL:
		return "💀"
	default:
		return "📝"
	}
}

func (f *DevelopmentFormatter) formatFileInfo(file string, line int) string {
	// Extraer solo el nombre del archivo
	parts := strings.Split(file, "/")
	if len(parts) > 0 {
		file = parts[len(parts)-1]
	}

	if f.EnableColors {
		return fmt.Sprintf("\033[90m%s:%d\033[0m", file, line) // Gris
	}
	return fmt.Sprintf("%s:%d", file, line)
}

func (f *DevelopmentFormatter) formatFieldsCompact(fields map[string]interface{}) string {
	if len(fields) == 0 {
		return ""
	}

	var parts []string

	// Ordenar campos para consistencia
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		v := fields[k]
		parts = append(parts, fmt.Sprintf("%s: %v", k, v))
	}

	return fmt.Sprintf("  🔍 %s\n", strings.Join(parts, " • "))
}

func (f *DevelopmentFormatter) formatFieldsExpanded(fields map[string]interface{}) string {
	if len(fields) == 0 {
		return ""
	}

	var output strings.Builder
	output.WriteString("  🔍 Fields:\n")

	// Ordenar campos para consistencia
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Campos importantes primero
	priorityOrder := []string{"operation", "key", "duration", "error", "component", "service"}
	var priorityKeys []string
	var otherKeys []string

	for _, priority := range priorityOrder {
		for _, k := range keys {
			if k == priority {
				priorityKeys = append(priorityKeys, k)
				break
			}
		}
	}

	for _, k := range keys {
		found := false
		for _, p := range priorityKeys {
			if k == p {
				found = true
				break
			}
		}
		if !found {
			otherKeys = append(otherKeys, k)
		}
	}

	// Mostrar campos prioritarios primero
	allKeys := append(priorityKeys, otherKeys...)

	for _, k := range allKeys {
		v := fields[k]
		emoji := f.getFieldEmoji(k)
		output.WriteString(fmt.Sprintf("     %s %s: %v\n", emoji, k, v))
	}

	return output.String()
}

func (f *DevelopmentFormatter) getFieldEmoji(fieldName string) string {
	switch fieldName {
	case "operation":
		return "⚡"
	case "key":
		return "🔑"
	case "duration", "duration_ms":
		return "⏱️"
	case "error":
		return "❌"
	case "component":
		return "🧩"
	case "service":
		return "🚀"
	case "database", "connection_name":
		return "🗄️"
	case "query":
		return "📝"
	case "user_id", "session_id":
		return "👤"
	case "args_count":
		return "📊"
	default:
		return "•"
	}
}

// ✅ SmartFormatter - Selecciona automáticamente el formato según el entorno
type SmartFormatter struct {
	ProductionFormatter  Formatter
	DevelopmentFormatter Formatter
	DebuggingFormatter   Formatter
}

func NewSmartFormatter() *SmartFormatter {
	return &SmartFormatter{
		ProductionFormatter: &JSONFormatter{}, // JSON compacto para herramientas
		DevelopmentFormatter: &DevelopmentFormatter{
			EnableColors: isTerminal(),
			CompactMode:  os.Getenv("LOG_COMPACT") == "true",
		},
		DebuggingFormatter: &PrettyJSONFormatter{
			Indent: true, // JSON legible para debugging en producción
		},
	}
}

func (f *SmartFormatter) Format(entry LogEntry) ([]byte, error) {
	// 1. Override manual explícito
	if format := os.Getenv("LOG_FORMAT"); format != "" {
		switch strings.ToLower(format) {
		case "pretty", "dev", "development":
			return f.DevelopmentFormatter.Format(entry)
		case "json":
			return f.ProductionFormatter.Format(entry)
		case "json-pretty", "debug":
			return f.DebuggingFormatter.Format(entry)
		}
	}

	// 2. JSON legible si está habilitado explícitamente
	if os.Getenv("LOG_PRETTY") == "true" {
		return f.DebuggingFormatter.Format(entry)
	}

	// 3. Detección automática inteligente
	switch getEnvironmentContext() {
	case EnvironmentDevelopment:
		return f.DevelopmentFormatter.Format(entry)
	case EnvironmentProduction:
		return f.ProductionFormatter.Format(entry)
	case EnvironmentDebugging:
		return f.DebuggingFormatter.Format(entry)
	default:
		return f.DevelopmentFormatter.Format(entry) // Default amigable
	}
}

// ✅ Tipos de contexto de entorno
type EnvironmentContext int

const (
	EnvironmentDevelopment EnvironmentContext = iota
	EnvironmentProduction
	EnvironmentDebugging
)

// ✅ Detección inteligente del contexto de entorno
func getEnvironmentContext() EnvironmentContext {
	// 1. Variables de entorno explícitas de producción
	env := strings.ToLower(os.Getenv("ENV"))
	if env == "" {
		env = strings.ToLower(os.Getenv("ENVIRONMENT"))
	}
	if env == "" {
		env = strings.ToLower(os.Getenv("GO_ENV"))
	}

	// Producción explícita
	if env == "production" || env == "prod" || env == "live" {
		return EnvironmentProduction
	}

	// Staging/Testing (usar JSON legible)
	if env == "staging" || env == "test" || env == "testing" {
		return EnvironmentDebugging
	}

	// Desarrollo explícito
	if env == "development" || env == "dev" || env == "local" {
		return EnvironmentDevelopment
	}

	// 2. Detectar herramientas de observabilidad (usar JSON compacto)
	if hasObservabilityTools() {
		return EnvironmentProduction
	}

	// 3. Detectar contenedores/Kubernetes (usar JSON compacto)
	if isInContainer() {
		return EnvironmentProduction
	}

	// 4. Detectar CI/CD (usar JSON legible para debugging)
	if isInCI() {
		return EnvironmentDebugging
	}

	// 5. Por defecto: desarrollo (máximo user-friendly)
	return EnvironmentDevelopment
}

// ✅ Detectar herramientas de observabilidad
func hasObservabilityTools() bool {
	observabilityVars := []string{
		"DD_API_KEY",                  // DataDog
		"SPLUNK_TOKEN",                // Splunk
		"ELASTIC_APM_SERVER_URL",      // Elastic APM
		"NEW_RELIC_LICENSE_KEY",       // New Relic
		"HONEYCOMB_API_KEY",           // Honeycomb
		"GRAFANA_CLOUD_API_KEY",       // Grafana Cloud
		"JAEGER_ENDPOINT",             // Jaeger
		"ZIPKIN_ENDPOINT",             // Zipkin
		"OTEL_EXPORTER_OTLP_ENDPOINT", // OpenTelemetry
	}

	for _, envVar := range observabilityVars {
		if os.Getenv(envVar) != "" {
			return true
		}
	}
	return false
}

// ✅ Detectar contenedores/Kubernetes
func isInContainer() bool {
	// Kubernetes
	if os.Getenv("KUBERNETES_SERVICE_HOST") != "" {
		return true
	}

	// Docker
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return true
	}

	// Container runtime
	if os.Getenv("CONTAINER") == "true" {
		return true
	}

	// Podman
	if os.Getenv("PODMAN_USERNS") != "" {
		return true
	}

	return false
}

// ✅ Detectar CI/CD
func isInCI() bool {
	ciVars := []string{
		"CI",                     // General CI indicator
		"CONTINUOUS_INTEGRATION", // General CI
		"GITHUB_ACTIONS",         // GitHub Actions
		"GITLAB_CI",              // GitLab CI
		"JENKINS_URL",            // Jenkins
		"AZURE_HTTP_USER_AGENT",  // Azure DevOps
		"TEAMCITY_VERSION",       // TeamCity
		"CIRCLECI",               // CircleCI
		"TRAVIS",                 // Travis CI
		"BUILDKITE",              // Buildkite
	}

	for _, envVar := range ciVars {
		if os.Getenv(envVar) != "" {
			return true
		}
	}
	return false
}

// ✅ Detectar si estamos en una terminal (para colores)
func isTerminal() bool {
	// Verificar si estamos en una terminal real
	if os.Getenv("TERM") != "" && os.Getenv("TERM") != "dumb" {
		return true
	}

	// En Windows, verificar si tenemos ConEmu o similares
	if os.Getenv("ConEmuPID") != "" || os.Getenv("WT_SESSION") != "" {
		return true
	}

	// Verificar NO_COLOR environment variable
	if os.Getenv("NO_COLOR") != "" {
		return false
	}

	return false
}

// ✅ DEPRECATED: Usar getEnvironmentContext() en su lugar
// Mantenido para compatibilidad hacia atrás
func isDevelopmentEnvironment() bool {
	return getEnvironmentContext() == EnvironmentDevelopment
}
