package main

import (
	"context"
	"os"
	"strings"
	"time"

	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/logging"
)

func main() {
	// ✅ ===== DEMO COMPLETO DEL SISTEMA DE LOGGING =====
	println("🎨 DEMO COMPLETO - Sistema de Logging con SmartFormatter")
	println("═══════════════════════════════════════════════════════════")
	println("Este demo muestra todas las capacidades del sistema de logging:")
	println("• SmartFormatter con detección automática de entorno")
	println("• Diferentes formatos según el contexto")
	println("• Logging estructurado y hooks")
	println("• Rotación de archivos")
	println("")

	// ✅ ===== PARTE 1: DEMO DE SMARTFORMATTER =====
	demoSmartFormatter()

	println("\n" + strings.Repeat("═", 60))
	println("")

	// ✅ ===== PARTE 2: DEMO DE CARACTERÍSTICAS AVANZADAS =====
	demoAdvancedFeatures()
}

func demoSmartFormatter() {
	println("🎯 PARTE 1: SmartFormatter - Detección Automática de Formato")
	println("═══════════════════════════════════════════════════════════")

	// ✅ 1. MODO DESARROLLO (por defecto)
	println("🔧 1. MODO DESARROLLO (ENV no definido - formato amigable)")
	println("───────────────────────────────────────────────────────")
	demoLogging()
	println("")

	// ✅ 2. MODO PRODUCCIÓN (JSON compacto)
	println("🚀 2. MODO PRODUCCIÓN (ENV=production - JSON para herramientas)")
	println("─────────────────────────────────────────────────────────────")
	os.Setenv("ENV", "production")
	demoLogging()
	os.Unsetenv("ENV")
	println("")

	// ✅ 3. MODO DEBUGGING (JSON legible)
	println("🔍 3. MODO DEBUGGING (LOG_PRETTY=true - JSON legible)")
	println("─────────────────────────────────────────────────────")
	os.Setenv("LOG_PRETTY", "true")
	demoLogging()
	os.Unsetenv("LOG_PRETTY")
	println("")

	// ✅ 4. MODO COMPACTO (desarrollo compacto)
	println("📦 4. MODO COMPACTO (LOG_COMPACT=true)")
	println("─────────────────────────────────────────")
	os.Setenv("LOG_COMPACT", "true")
	demoLogging()
	os.Unsetenv("LOG_COMPACT")
	println("")

	// ✅ 5. DETECTAR KUBERNETES (simulado)
	println("☸️ 5. KUBERNETES DETECTADO (automático a JSON)")
	println("────────────────────────────────────────────")
	os.Setenv("KUBERNETES_SERVICE_HOST", "10.0.0.1")
	demoLogging()
	os.Unsetenv("KUBERNETES_SERVICE_HOST")
	println("")

	// ✅ 6. OVERRIDE MANUAL
	println("⚙️ 6. OVERRIDE MANUAL (LOG_FORMAT=json-pretty)")
	println("─────────────────────────────────────────────")
	os.Setenv("LOG_FORMAT", "json-pretty")
	demoLogging()
	os.Unsetenv("LOG_FORMAT")
}

func demoLogging() {
	// Crear logger con SmartFormatter
	logger := logging.New(logging.Config{
		Level:     logging.DEBUG,
		Output:    os.Stdout,
		Formatter: logging.NewSmartFormatter(),
	})

	// Simular diferentes tipos de logs
	logger.Info("🚀 Starting application with SmartFormatter")

	logger.WithFields(map[string]interface{}{
		"operation": "SET",
		"key":       "user:123",
		"component": "cache",
		"service":   "user-service",
	}).Debug("Executing cache operation")

	logger.WithFields(map[string]interface{}{
		"operation":   "SET",
		"key":         "user:123",
		"duration":    "2.5ms",
		"duration_ms": 2,
		"component":   "cache",
		"service":     "user-service",
	}).Debug("Cache operation completed successfully")

	logger.WithFields(map[string]interface{}{
		"operation": "GET",
		"key":       "nonexistent:key",
		"duration":  "15ms",
		"error":     "key not found",
		"component": "cache",
		"service":   "user-service",
	}).Error("Cache operation failed")

	logger.WithFields(map[string]interface{}{
		"operation":   "SET_JSON",
		"key":         "complex:data",
		"duration":    "150ms",
		"duration_ms": 150,
		"component":   "cache",
		"service":     "user-service",
	}).Warn("Slow cache operation detected")
}

func demoAdvancedFeatures() {
	println("🛠️ PARTE 2: Características Avanzadas del Sistema de Logging")
	println("═══════════════════════════════════════════════════════════")

	// ✅ 1. DIFERENTES FORMATTERS
	println("📝 1. Comparación de Formatters Disponibles")
	println("─────────────────────────────────────────")
	demoFormatters()
	println("")

	// ✅ 2. LOGGING ESTRUCTURADO
	println("🏗️ 2. Logging Estructurado con Campos")
	println("─────────────────────────────────────")
	demoStructuredLogging()
	println("")

	// ✅ 3. CONTEXT LOGGING
	println("🔗 3. Context Logging")
	println("────────────────────")
	demoContextLogging()
	println("")

	// ✅ 4. HOOKS
	println("🪝 4. Hooks y Procesamiento Personalizado")
	println("────────────────────────────────────────")
	demoHooks()
	println("")

	// ✅ 5. FILE ROTATION
	println("📁 5. Rotación de Archivos")
	println("─────────────────────────")
	demoFileRotation()
}

func demoFormatters() {
	// TextFormatter
	println("   📄 TextFormatter:")
	textLogger := logging.New(logging.Config{
		Level:     logging.INFO,
		Output:    os.Stdout,
		Formatter: &logging.TextFormatter{},
	})
	textLogger.WithFields(map[string]interface{}{
		"user_id": 123,
		"action":  "login",
	}).Info("User logged in successfully")

	// JSONFormatter
	println("\n   📊 JSONFormatter:")
	jsonLogger := logging.New(logging.Config{
		Level:     logging.INFO,
		Output:    os.Stdout,
		Formatter: &logging.JSONFormatter{},
	})
	jsonLogger.WithFields(map[string]interface{}{
		"user_id": 123,
		"action":  "login",
	}).Info("User logged in successfully")

	// DevelopmentFormatter
	println("\n   🎨 DevelopmentFormatter:")
	devLogger := logging.New(logging.Config{
		Level:  logging.INFO,
		Output: os.Stdout,
		Formatter: &logging.DevelopmentFormatter{
			EnableColors: true,
			CompactMode:  false,
		},
	})
	devLogger.WithFields(map[string]interface{}{
		"user_id": 123,
		"action":  "login",
	}).Info("User logged in successfully")
}

func demoStructuredLogging() {
	logger := logging.New(logging.Config{
		Level:     logging.DEBUG,
		Output:    os.Stdout,
		Formatter: logging.NewSmartFormatter(),
	})

	// Diferentes niveles de log
	logger.Debug("Debug: Variable value", "debug_value", 42)
	logger.Info("Info: Service started at %s", time.Now().Format(time.RFC3339))
	logger.Warn("Warning: High memory usage detected")
	logger.Error("Error: Failed to connect to database")

	// Structured fields
	logger.WithFields(map[string]interface{}{
		"user_id":    123,
		"action":     "purchase",
		"product_id": 456,
		"amount":     99.99,
		"currency":   "USD",
	}).Info("Transaction completed")

	// Anidado de campos
	baseLogger := logger.WithFields(map[string]interface{}{
		"component": "payment-service",
		"version":   "1.2.3",
	})

	baseLogger.WithFields(map[string]interface{}{
		"transaction_id": "tx_123456",
		"method":         "credit_card",
	}).Info("Payment processing started")

	baseLogger.WithFields(map[string]interface{}{
		"transaction_id": "tx_123456",
		"status":         "completed",
		"duration":       "250ms",
	}).Info("Payment processing completed")
}

func demoContextLogging() {
	// Crear logger base
	logger := logging.New(logging.Config{
		Level:     logging.INFO,
		Output:    os.Stdout,
		Formatter: logging.NewSmartFormatter(),
	})

	// Context básico
	ctx := context.Background()
	ctx = logging.WithContext(ctx, logger)

	// Agregar campos al contexto
	ctx = logging.WithFieldsContext(ctx, map[string]interface{}{
		"request_id": "req_abc123",
		"user_id":    456,
	})

	// Usar logger desde contexto
	logging.FromContext(ctx).Info("Processing request")

	// Simular paso por diferentes funciones
	processUser(ctx)
	processPayment(ctx)
}

func processUser(ctx context.Context) {
	// Agregar campos específicos de esta función
	ctx = logging.WithFieldsContext(ctx, map[string]interface{}{
		"function": "processUser",
		"step":     "validation",
	})

	logging.FromContext(ctx).Info("Validating user credentials")
	logging.FromContext(ctx).Debug("User validation completed")
}

func processPayment(ctx context.Context) {
	// Agregar campos específicos de esta función
	ctx = logging.WithFieldsContext(ctx, map[string]interface{}{
		"function": "processPayment",
		"step":     "authorization",
		"amount":   "99.99",
		"currency": "USD",
	})

	logging.FromContext(ctx).Info("Processing payment authorization")
	logging.FromContext(ctx).Error("Payment authorization failed", "error", "insufficient_funds")
}

func demoHooks() {
	// Crear logger con hook personalizado
	baseLogger := logging.New(logging.Config{
		Level:     logging.INFO,
		Output:    os.Stdout,
		Formatter: logging.NewSmartFormatter(),
	})

	hookLogger := logging.NewHookedLogger(baseLogger)

	// Hook para detectar errores
	hookLogger.AddHook(logging.HookFunc(func(entry *logging.LogEntry) {
		if entry.Level == logging.ERROR {
			// Simular envío de alerta
			println("   🚨 [ALERT HOOK] Error detectado - enviando notificación!")
		}
	}))

	// Hook para métricas
	hookLogger.AddHook(logging.HookFunc(func(entry *logging.LogEntry) {
		if entry.Level >= logging.WARN {
			// Simular incremento de métrica
			println("   📊 [METRICS HOOK] Incrementando contador de warnings/errors")
		}
	}))

	// Generar logs que activen los hooks
	hookLogger.Info("Aplicación iniciada - no activa hooks")
	hookLogger.Warn("Alto uso de CPU detectado - activa hook de métricas")
	hookLogger.Error("Fallo en conexión a BD - activa ambos hooks")
}

func demoFileRotation() {
	// Crear directorio de logs
	os.MkdirAll("./logs", 0755)

	// FileWriter con rotación diaria
	fileWriter, err := logging.NewFileWriter("./logs", "demo-logging")
	if err != nil {
		println("   ❌ Error creando FileWriter:", err.Error())
		return
	}
	defer fileWriter.Close()

	// Logger que escribe a archivo
	fileLogger := logging.New(logging.Config{
		Level:     logging.INFO,
		Output:    fileWriter,
		Formatter: logging.NewSmartFormatter(),
	})

	// MultiWriter para escribir a consola Y archivo
	multiWriter := logging.NewMultiWriter(os.Stdout, fileWriter)
	multiLogger := logging.New(logging.Config{
		Level:     logging.INFO,
		Output:    multiWriter,
		Formatter: logging.NewSmartFormatter(),
	})

	println("   📁 Escribiendo logs a archivo ./logs/demo-logging-YYYY-MM-DD.log")

	fileLogger.Info("Este log va SOLO al archivo")

	println("\n   📁📺 Escribiendo logs a archivo Y consola:")
	multiLogger.WithFields(map[string]interface{}{
		"destination": "file_and_console",
		"rotation":    "daily",
	}).Info("Este log va al archivo Y a la consola")

	println("\n   ✅ Logs guardados en ./logs/ con rotación automática diaria")
}
