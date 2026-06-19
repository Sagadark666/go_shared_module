package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/httpclient"
	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/logging"
	"time"
)

func main() {
	fmt.Println("🌐 HTTP Client with Transparent Logging Demo")
	fmt.Println("============================================")

	// Configurar logger personalizado para el demo
	demoLogger := logging.New(logging.Config{
		Level:     logging.DEBUG,
		Output:    os.Stdout,
		Formatter: logging.NewSmartFormatter(),
	})

	// Demo 1: Backward compatibility - Cliente básico
	fmt.Println("\n📋 Demo 1: Backward Compatibility (sin cambios en código)")
	fmt.Println("--------------------------------------------------------")
	basicDemo()

	// Demo 2: Cliente con logger personalizado
	fmt.Println("\n📋 Demo 2: Cliente con Logger Personalizado")
	fmt.Println("-------------------------------------------")
	customLoggerDemo(demoLogger)

	// Demo 3: Control granular de logging
	fmt.Println("\n📋 Demo 3: Control Granular de Logging")
	fmt.Println("--------------------------------------")
	granularLoggingDemo(demoLogger)

	// Demo 4: Simulación de errores y reintentos
	fmt.Println("\n📋 Demo 4: Simulación de Errores y Reintentos")
	fmt.Println("----------------------------------------------")
	errorRetryDemo(demoLogger)

	// Demo 5: Variables de entorno
	fmt.Println("\n📋 Demo 5: Control por Variables de Entorno")
	fmt.Println("-------------------------------------------")
	environmentDemo()

	fmt.Println("\n✅ Demo completado exitosamente!")
}

// Demo 1: Backward compatibility - funciona sin cambios
func basicDemo() {
	// Cliente básico - misma API de siempre
	client := httpclient.New(nil)
	ctx := context.Background()

	// Request simple - logs automáticos solo para errores
	resp, err := client.Get(ctx, "https://httpbin.org/json", nil)
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}

	fmt.Printf("✅ Status: %d, Response size: %d bytes\n", resp.StatusCode, len(resp.Body))
	fmt.Println("📝 Nota: Solo se logean errores críticos por defecto")
}

// Demo 2: Cliente con logger personalizado
func customLoggerDemo(logger *logging.Logger) {
	config := &httpclient.Config{
		Timeout:                  10 * time.Second,
		RetryCount:               2,
		Logger:                   logger,
		ServiceName:              "demo-service",
		ComponentName:            "external-api-client",
		EnableRequestLogging:     true, // Log requests exitosos
		EnableErrorLogging:       true,
		EnableRetryLogging:       true,
		EnableSlowRequestLogging: true,
		SlowRequestThreshold:     500 * time.Millisecond,
	}

	client := httpclient.New(config)
	ctx := context.Background()

	// Request con logging completo
	fmt.Println("🔄 Realizando request con logging completo...")
	resp, err := client.Get(ctx, "https://httpbin.org/delay/1", map[string]string{
		"User-Agent": "demo-http-client/1.0",
	})

	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		return
	}

	fmt.Printf("✅ Request exitoso: %d\n", resp.StatusCode)
}

// Demo 3: Control granular de logging
func granularLoggingDemo(logger *logging.Logger) {
	config := &httpclient.Config{
		Logger: logger.WithFields(map[string]interface{}{
			"api_endpoint": "httpbin-test",
			"demo_type":    "granular-logging",
		}),
		ServiceName:                 "demo-service",
		ComponentName:               "granular-client",
		EnableRequestLogging:        false,                  // No log requests normales
		EnableErrorLogging:          true,                   // Sí log errores
		EnableRetryLogging:          true,                   // Sí log reintentos
		EnableCircuitBreakerLogging: true,                   // Sí log circuit breaker
		EnableSlowRequestLogging:    true,                   // Sí log requests lentos
		SlowRequestThreshold:        200 * time.Millisecond, // Umbral bajo para demo
	}

	client := httpclient.New(config)
	ctx := context.Background()

	// Request rápido (no se debería logear)
	fmt.Println("⚡ Request rápido (no se logea como info)...")
	_, err := client.Get(ctx, "https://httpbin.org/json", nil)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	// Request lento (se debería logear como warning)
	fmt.Println("🐌 Request lento (se logea como warning)...")
	_, err = client.Get(ctx, "https://httpbin.org/delay/1", nil)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println("✅ Demo de control granular completado")
}

// Demo 4: Simulación de errores y reintentos
func errorRetryDemo(logger *logging.Logger) {
	config := &httpclient.Config{
		Timeout:      3 * time.Second,
		RetryCount:   2, // Solo 2 reintentos para demo rápido
		RetryWaitMin: 100 * time.Millisecond,
		RetryWaitMax: 500 * time.Millisecond,
		Logger: logger.WithFields(map[string]interface{}{
			"demo_type": "error-retry",
		}),
		ServiceName:          "demo-service",
		ComponentName:        "retry-client",
		EnableErrorLogging:   true,
		EnableRetryLogging:   true,
		EnableRequestLogging: false,
	}

	client := httpclient.New(config)
	ctx := context.Background()

	// Simular timeout (causará reintentos)
	fmt.Println("⏱️ Simulando timeout con reintentos...")
	_, err := client.Get(ctx, "https://httpbin.org/delay/5", nil) // 5 segundos, timeout 3s
	if err != nil {
		fmt.Printf("❌ Request falló después de reintentos: %v\n", err)
	}

	// Simular error 500 (retryable)
	fmt.Println("🔄 Simulando error 500 (retryable)...")
	_, err = client.Get(ctx, "https://httpbin.org/status/500", nil)
	if err != nil {
		fmt.Printf("❌ Error 500 después de reintentos: %v\n", err)
	}

	// Error 404 (no retryable)
	fmt.Println("❌ Simulando error 404 (no retryable)...")
	_, err = client.Get(ctx, "https://httpbin.org/status/404", nil)
	if err != nil {
		fmt.Printf("❌ Error 404 sin reintentos: %v\n", err)
	}
}

// Demo 5: Control por variables de entorno
func environmentDemo() {
	// Establecer variables de entorno para esta demo
	os.Setenv("SERVICE_NAME", "env-controlled-service")
	os.Setenv("HTTP_ENABLE_REQUEST_LOGGING", "true")
	os.Setenv("HTTP_ENABLE_RETRY_LOGGING", "false")
	os.Setenv("HTTP_SLOW_REQUEST_THRESHOLD", "100ms")

	// Cliente con configuración por defecto (lee env vars)
	client := httpclient.New(httpclient.DefaultConfig())
	ctx := context.Background()

	fmt.Println("🔧 Cliente configurado por variables de entorno:")
	fmt.Println("   SERVICE_NAME=env-controlled-service")
	fmt.Println("   HTTP_ENABLE_REQUEST_LOGGING=true")
	fmt.Println("   HTTP_ENABLE_RETRY_LOGGING=false")
	fmt.Println("   HTTP_SLOW_REQUEST_THRESHOLD=100ms")

	// Request que será considerado lento
	fmt.Println("🐌 Request que será considerado lento (>100ms)...")
	_, err := client.Get(ctx, "https://httpbin.org/delay/0.2", nil)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println("✅ Demo de variables de entorno completado")

	// Limpiar env vars
	os.Unsetenv("SERVICE_NAME")
	os.Unsetenv("HTTP_ENABLE_REQUEST_LOGGING")
	os.Unsetenv("HTTP_ENABLE_RETRY_LOGGING")
	os.Unsetenv("HTTP_SLOW_REQUEST_THRESHOLD")
}
