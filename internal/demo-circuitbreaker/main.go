package main

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"sync"
	"time"

	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/circuitbreaker"
	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/httpclient"
)

func main() {
	fmt.Println("🎯 Demo: Circuit Breaker Package")
	fmt.Println("=================================")

	// 1. Demo básico: Circuit Breaker simple
	demoBasicCircuitBreaker()

	// 2. Demo con HTTP Client integrado
	demoHTTPCircuitBreaker()

	// 3. Demo de múltiples circuit breakers con Manager
	demoMultipleCircuitBreakers()

	// 4. Demo de configuración por environment variables
	demoEnvironmentConfig()

	// 5. Demo de métricas y observabilidad
	demoMetricsAndObservability()

	// 6. Demo de helpers para diferentes servicios
	demoHelpers()

	// 7. Demo específico de recuperación automática
	demoServiceRecovery()

	fmt.Println("\n✅ Circuit Breaker demo completed!")
}

// 1. Demo básico: Circuit Breaker simple
func demoBasicCircuitBreaker() {
	fmt.Println("\n📋 1. Basic Circuit Breaker Demo")
	fmt.Println("================================")

	// Crear circuit breaker con configuración personalizada
	config := &circuitbreaker.Config{
		Name:            "demo-service",
		MaxFailures:     3,
		Timeout:         2 * time.Second,
		ResetTimeout:    5 * time.Second,
		MaxTestRequests: 2,
		OnStateChange: func(name string, from, to circuitbreaker.State) {
			fmt.Printf("🔄 [%s] State changed: %s -> %s\n", name, from, to)
		},
	}

	cb := circuitbreaker.New(config)

	// Simular llamadas que fallan y tienen éxito
	simulateServiceCalls(cb, "Basic Demo")
}

// 2. Demo con HTTP Client integrado
func demoHTTPCircuitBreaker() {
	fmt.Println("\n🌐 2. HTTP Circuit Breaker Demo")
	fmt.Println("===============================")

	ctx := context.Background()
	client := httpclient.New(&httpclient.Config{
		Timeout:                   5 * time.Second,
		CircuitBreakerEnabled:     true,
		CircuitBreakerMaxFailures: 2,
		CircuitBreakerTimeout:     3 * time.Second,
	})

	urls := []string{
		"https://httpbin.org/status/200",         // Éxito
		"https://httpbin.org/status/500",         // Error
		"https://httpbin.org/delay/10",           // Timeout
		"https://invalid-url-that-will-fail.com", // DNS error
	}

	fmt.Println("🔗 Testing HTTP requests with circuit breaker...")
	for i := 0; i < 10; i++ {
		url := urls[rand.Intn(len(urls))]

		fmt.Printf("\n📤 Request %d to: %s\n", i+1, url)

		resp, err := client.Get(ctx, url, nil)
		if err != nil {
			if circuitbreaker.IsCircuitOpenError(err) {
				fmt.Printf("🔴 Circuit breaker OPEN: %v\n", err)
			} else {
				fmt.Printf("❌ Request failed: %v\n", err)
			}
		} else {
			fmt.Printf("✅ Request succeeded: Status %d\n", resp.StatusCode)
		}

		time.Sleep(500 * time.Millisecond)
	}
}

// 3. Demo de múltiples circuit breakers con Manager
func demoMultipleCircuitBreakers() {
	fmt.Println("\n🏢 3. Multiple Circuit Breakers Demo")
	fmt.Println("====================================")

	manager := circuitbreaker.GetManager()

	// Crear varios circuit breakers para diferentes servicios
	services := []string{
		"payment-service",
		"notification-service",
		"inventory-service",
		"user-service",
	}

	// Simular carga concurrente en múltiples servicios
	var wg sync.WaitGroup

	for _, service := range services {
		wg.Add(1)
		go func(serviceName string) {
			defer wg.Done()

			cb := manager.GetBreaker(serviceName)
			fmt.Printf("🚀 Starting load test for %s\n", serviceName)

			for i := 0; i < 8; i++ {
				result, err := cb.Execute(func() (interface{}, error) {
					return simulateServiceCall(serviceName, i)
				})

				if err != nil {
					if circuitbreaker.IsCircuitOpenError(err) {
						fmt.Printf("🔴 [%s] Circuit OPEN\n", serviceName)
					} else {
						fmt.Printf("❌ [%s] Call failed: %v\n", serviceName, err)
					}
				} else {
					fmt.Printf("✅ [%s] Call succeeded: %v\n", serviceName, result)
				}

				time.Sleep(300 * time.Millisecond)
			}
		}(service)
	}

	wg.Wait()

	// Mostrar métricas finales
	fmt.Println("\n📊 Final metrics for all services:")
	metrics := manager.GetAllMetrics()
	for name, metric := range metrics {
		fmt.Printf("  📈 %s: State=%s, Failures=%d, Successes=%d\n",
			name, metric.State, metric.FailureCount, metric.SuccessCount)
	}
}

// 4. Demo de configuración por environment variables
func demoEnvironmentConfig() {
	fmt.Println("\n⚙️  4. Environment Configuration Demo")
	fmt.Println("=====================================")

	// Configurar variables de entorno para el demo
	setEnvDefaults()

	// Mostrar configuración actual
	fmt.Println("🔧 Current environment configuration:")
	fmt.Printf("  CIRCUIT_BREAKER_ENABLED: %s\n", getEnv("CIRCUIT_BREAKER_ENABLED", "true"))
	fmt.Printf("  CIRCUIT_BREAKER_MAX_FAILURES: %s\n", getEnv("CIRCUIT_BREAKER_MAX_FAILURES", "5"))
	fmt.Printf("  CIRCUIT_BREAKER_TIMEOUT: %s\n", getEnv("CIRCUIT_BREAKER_TIMEOUT", "10s"))
	fmt.Printf("  CIRCUIT_BREAKER_RESET_TIMEOUT: %s\n", getEnv("CIRCUIT_BREAKER_RESET_TIMEOUT", "30s"))

	// Crear circuit breaker con configuración de environment
	cb := circuitbreaker.Get("env-configured-service")

	fmt.Println("\n🧪 Testing with environment configuration...")
	simulateServiceCalls(cb, "Environment Config")
}

// 5. Demo de métricas y observabilidad
func demoMetricsAndObservability() {
	fmt.Println("\n📊 5. Metrics and Observability Demo")
	fmt.Println("====================================")

	cb := circuitbreaker.GetWithConfig("metrics-demo", &circuitbreaker.Config{
		Name:        "metrics-demo",
		MaxFailures: 3,
		Timeout:     1 * time.Second,
		OnStateChange: func(name string, from, to circuitbreaker.State) {
			timestamp := time.Now().Format("15:04:05")
			fmt.Printf("🕐 [%s] %s: %s -> %s\n", timestamp, name, from, to)
		},
	})

	// Monitorear métricas en tiempo real
	done := make(chan bool)

	// Gorrutina para monitoreo continuo
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				metrics := cb.GetMetrics()
				fmt.Printf("📈 Metrics: State=%s, Failures=%d, Successes=%d\n",
					metrics.State, metrics.FailureCount, metrics.SuccessCount)
			case <-done:
				return
			}
		}
	}()

	// Simular carga de trabajo
	fmt.Println("🔄 Starting workload simulation...")
	for i := 0; i < 15; i++ {
		_, err := cb.Execute(func() (interface{}, error) {
			// Simular fallo en los primeros calls
			if i < 5 {
				return nil, fmt.Errorf("simulated failure %d", i)
			}
			// Después simular éxito
			return fmt.Sprintf("success %d", i), nil
		})

		if err != nil && !circuitbreaker.IsCircuitOpenError(err) {
			fmt.Printf("❌ Call %d failed: %v\n", i, err)
		} else if err == nil {
			fmt.Printf("✅ Call %d succeeded\n", i)
		}

		time.Sleep(500 * time.Millisecond)
	}

	done <- true
	time.Sleep(100 * time.Millisecond) // Allow final metrics print
}

// 6. Demo de helpers para diferentes servicios
func demoHelpers() {
	fmt.Println("\n🛠️  6. Helper Functions Demo")
	fmt.Println("============================")

	ctx := context.Background()

	// Demo HTTP helper
	fmt.Println("🌐 HTTP Helper:")
	result, err := circuitbreaker.ExecuteHTTP(ctx, "GET", "https://httpbin.org/get", func(ctx context.Context) (interface{}, error) {
		return "HTTP call result", nil
	})
	fmt.Printf("  Result: %v, Error: %v\n", result, err)

	// Demo Database helper
	fmt.Println("🗄️  Database Helper:")
	result, err = circuitbreaker.ExecuteDatabase(ctx, "mssql", "primary", func(ctx context.Context) (interface{}, error) {
		// Simular query de base de datos
		time.Sleep(50 * time.Millisecond)
		return "Query result: 42 rows", nil
	})
	fmt.Printf("  Result: %v, Error: %v\n", result, err)

	// Demo Redis helper
	fmt.Println("📝 Redis Helper:")
	result, err = circuitbreaker.ExecuteRedis(ctx, "SET", func(ctx context.Context) (interface{}, error) {
		return "OK", nil
	})
	fmt.Printf("  Result: %v, Error: %v\n", result, err)

	// Demo Queue helper
	fmt.Println("📋 Queue Helper:")
	result, err = circuitbreaker.ExecuteQueue(ctx, "job-queue", "ENQUEUE", func(ctx context.Context) (interface{}, error) {
		return "Job enqueued", nil
	})
	fmt.Printf("  Result: %v, Error: %v\n", result, err)

	// Demo Service helper
	fmt.Println("🔧 Service Helper:")
	result, err = circuitbreaker.ExecuteService(ctx, "payment", "charge", func(ctx context.Context) (interface{}, error) {
		return "Payment processed", nil
	})
	fmt.Printf("  Result: %v, Error: %v\n", result, err)

	// Mostrar todos los circuit breakers creados por helpers
	fmt.Println("\n📊 All circuit breakers created by helpers:")
	allMetrics := circuitbreaker.GetAllMetrics()
	for name, metrics := range allMetrics {
		fmt.Printf("  📈 %s: %s\n", name, metrics.State)
	}
}

// Funciones auxiliares

func simulateServiceCalls(cb *circuitbreaker.Breaker, demoName string) {
	fmt.Printf("🧪 Testing %s circuit breaker...\n", demoName)

	for i := 0; i < 10; i++ {
		result, err := cb.Execute(func() (interface{}, error) {
			// Simular fallos en las primeras 4 llamadas
			if i < 4 {
				return nil, fmt.Errorf("simulated failure %d", i+1)
			}
			// Simular éxito después
			return fmt.Sprintf("success %d", i+1), nil
		})

		state := cb.GetState()
		if err != nil {
			if circuitbreaker.IsCircuitOpenError(err) {
				fmt.Printf("  🔴 Call %d: Circuit OPEN\n", i+1)
			} else {
				fmt.Printf("  ❌ Call %d: Failed (%s) - %v\n", i+1, state, err)
			}
		} else {
			fmt.Printf("  ✅ Call %d: Success (%s) - %v\n", i+1, state, result)
		}

		time.Sleep(300 * time.Millisecond)
	}
}

func simulateServiceCall(serviceName string, attempt int) (string, error) {
	// Simular latencia
	time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)

	// Simular fallos basados en el nombre del servicio y intento
	failureRate := map[string]float64{
		"payment-service":      0.4, // 40% fallo
		"notification-service": 0.6, // 60% fallo
		"inventory-service":    0.2, // 20% fallo
		"user-service":         0.3, // 30% fallo
	}

	rate, exists := failureRate[serviceName]
	if !exists {
		rate = 0.3 // Default 30%
	}

	if rand.Float64() < rate {
		return "", fmt.Errorf("service %s failed on attempt %d", serviceName, attempt)
	}

	return fmt.Sprintf("%s processed request %d", serviceName, attempt), nil
}

func setEnvDefaults() {
	envVars := map[string]string{
		"CIRCUIT_BREAKER_ENABLED":       "true",
		"CIRCUIT_BREAKER_MAX_FAILURES":  "3",
		"CIRCUIT_BREAKER_TIMEOUT":       "5s",
		"CIRCUIT_BREAKER_RESET_TIMEOUT": "10s",
		"CIRCUIT_BREAKER_LOGGING":       "true",
	}

	for key, value := range envVars {
		if os.Getenv(key) == "" {
			os.Setenv(key, value)
		}
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// 7. Demo específico de recuperación automática
func demoServiceRecovery() {
	fmt.Println("\n🔄 7. Service Auto-Recovery Demo")
	fmt.Println("================================")
	fmt.Println("🎬 Simulando un servicio que falla y luego se recupera automáticamente...")
	fmt.Println("   📅 Timeline:")
	fmt.Println("   • 0-12s: Servicio CAÍDO (simula base de datos caída)")
	fmt.Println("   • 12s+:  Servicio RECUPERADO")
	fmt.Println("   • Circuit breaker detecta automáticamente la recuperación")
	fmt.Println()

	// Estado del servicio simulado
	serviceDownTime := time.Now()
	serviceRecoveryTime := serviceDownTime.Add(12 * time.Second)

	// Configurar circuit breaker con tiempos cortos para el demo
	config := &circuitbreaker.Config{
		Name:            "database-service",
		MaxFailures:     3,
		Timeout:         4 * time.Second, // Prueba cada 4 segundos
		ResetTimeout:    8 * time.Second, // Resetea contadores cada 8s
		MaxTestRequests: 2,               // 2 requests exitosos = servicio recuperado
		OnStateChange: func(name string, from, to circuitbreaker.State) {
			timestamp := time.Now().Format("15:04:05")
			elapsed := time.Since(serviceDownTime).Round(time.Second)

			switch to {
			case circuitbreaker.StateClosed:
				fmt.Printf("🎉 [%s] (+%v) %s: ¡SERVICIO COMPLETAMENTE RECUPERADO! %s -> %s\n",
					timestamp, elapsed, name, from, to)
			case circuitbreaker.StateOpen:
				fmt.Printf("🚨 [%s] (+%v) %s: ¡SERVICIO CAÍDO DETECTADO! %s -> %s\n",
					timestamp, elapsed, name, from, to)
			case circuitbreaker.StateHalfOpen:
				fmt.Printf("🧪 [%s] (+%v) %s: Probando si servicio se recuperó... %s -> %s\n",
					timestamp, elapsed, name, from, to)
			}
		},
	}

	cb := circuitbreaker.New(config)

	// Simular requests continuos durante 25 segundos
	fmt.Printf("🚀 [%s] Iniciando simulación de tráfico...\n", time.Now().Format("15:04:05"))

	for i := 0; i < 50; i++ {
		timestamp := time.Now().Format("15:04:05")
		elapsed := time.Since(serviceDownTime).Round(time.Second)
		isServiceUp := time.Now().After(serviceRecoveryTime)

		result, err := cb.Execute(func() (interface{}, error) {
			// Simular latencia realista
			time.Sleep(time.Duration(rand.Intn(50)) * time.Millisecond)

			if !isServiceUp {
				// Servicio caído - diferentes tipos de error
				errorTypes := []string{
					"connection refused",
					"timeout connecting to database",
					"database server unavailable",
					"connection pool exhausted",
				}
				errorMsg := errorTypes[rand.Intn(len(errorTypes))]
				return nil, fmt.Errorf("database error: %s", errorMsg)
			}

			// Servicio recuperado - respuestas exitosas
			responses := []string{
				"query executed successfully",
				"transaction committed",
				"data retrieved from cache",
				"connection pool healthy",
			}
			response := responses[rand.Intn(len(responses))]
			return response, nil
		})

		state := cb.GetState()

		// Mostrar diferentes tipos de resultado
		if err != nil {
			if circuitbreaker.IsCircuitOpenError(err) {
				fmt.Printf("⚡ [%s] (+%v) Request %d: FAST FAIL - Circuit %s\n",
					timestamp, elapsed, i+1, state)
			} else {
				fmt.Printf("❌ [%s] (+%v) Request %d: FAILED (%s) - %v\n",
					timestamp, elapsed, i+1, state, err)
			}
		} else {
			fmt.Printf("✅ [%s] (+%v) Request %d: SUCCESS (%s) - %v\n",
				timestamp, elapsed, i+1, state, result)
		}

		// Pausa entre requests
		time.Sleep(500 * time.Millisecond)

		// Mostrar mensaje cuando el servicio se "recupera"
		if i == 24 && !isServiceUp { // Aproximadamente cuando se va a recuperar
			fmt.Printf("⚕️  [%s] (+%v) 💾 ¡Servicio backend se está recuperando!\n",
				time.Now().Format("15:04:05"), time.Since(serviceDownTime).Round(time.Second))
		}
	}

	// Mostrar resumen final
	metrics := cb.GetMetrics()
	totalRequests := metrics.SuccessCount + metrics.FailureCount
	successRate := float64(metrics.SuccessCount) / float64(totalRequests) * 100

	fmt.Printf("\n📊 Resumen de recuperación automática:\n")
	fmt.Printf("   🎯 Estado final: %s\n", metrics.State)
	fmt.Printf("   ✅ Requests exitosos: %d\n", metrics.SuccessCount)
	fmt.Printf("   ❌ Requests fallidos: %d\n", metrics.FailureCount)
	fmt.Printf("   📈 Tasa de éxito: %.1f%%\n", successRate)
	fmt.Printf("   ⏱️  Tiempo total de simulación: %v\n", time.Since(serviceDownTime).Round(time.Second))

	if metrics.State == circuitbreaker.StateClosed {
		fmt.Printf("   🎉 ¡El servicio se recuperó automáticamente sin intervención manual!\n")
	}
}
