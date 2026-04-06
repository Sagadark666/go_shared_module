package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/db/redis"
	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/logging"
)

// Estructuras de prueba
type User struct {
	ID       int                    `json:"id"`
	Name     string                 `json:"name"`
	Email    string                 `json:"email"`
	Created  time.Time              `json:"created"`
	Active   bool                   `json:"active"`
	Metadata map[string]interface{} `json:"metadata"`
}

type ValidationResult struct {
	JobID     int       `json:"job_id"`
	Service   string    `json:"service"`
	Status    string    `json:"status"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

func main() {
	// ✅ ===== PASO 1: CONFIGURACIÓN DE LOGGING =====
	printStep(1, "Configuración de Logging Avanzado")

	// Crear logger personalizado con archivo y consola
	fileWriter, err := logging.NewFileWriter("../../logs", "demo-redis")
	if err != nil {
		fmt.Printf("❌ Error creating file writer: %v\n", err)
		os.Exit(1)
	}
	defer fileWriter.Close()

	multiWriter := logging.NewMultiWriter(os.Stdout, fileWriter)

	customLogger := logging.New(logging.Config{
		Level:     logging.DEBUG,
		Output:    multiWriter,
		Formatter: logging.NewSmartFormatter(), // ✅ Usar SmartFormatter en lugar de JSONFormatter
	})

	customLogger.Info("🚀 Starting Redis Demo with Advanced Logging")

	// ✅ ===== PASO 2: INICIALIZACIÓN BÁSICA (BACKWARD COMPATIBILITY) =====
	printStep(2, "Inicialización Básica - Backward Compatibility")

	// Configurar variables de entorno
	setupEnvironment()

	ctx := context.Background()

	// Inicialización tradicional (sin logging personalizado)
	if err := redis.Init(); err != nil {
		customLogger.WithFields(map[string]interface{}{
			"error": err.Error(),
		}).Fatal("Failed to initialize Redis with basic configuration")
	}
	defer redis.Close()

	customLogger.Info("✅ Redis initialized successfully with basic configuration")

	// ✅ ===== PASO 3: OPERACIONES BÁSICAS SIN LOGGING =====
	printStep(3, "Operaciones Básicas sin Logging Personalizado")

	if err := demoBasicOperations(ctx); err != nil {
		customLogger.WithFields(map[string]interface{}{
			"error": err.Error(),
		}).Error("Basic operations failed")
	}

	// ✅ ===== PASO 4: INICIALIZACIÓN AVANZADA CON LOGGING =====
	printStep(4, "Inicialización Avanzada con Logging Personalizado")

	advancedConfig := &redis.Config{
		Address:                    getEnv("REDIS_ADDRESS", "localhost:6379"),
		Password:                   os.Getenv("REDIS_PASSWORD"),
		DB:                         0,
		Logger:                     customLogger,
		ServiceName:                "redis-advanced-demo",
		ComponentName:              "redis-cache",
		EnableOperationLogging:     true,
		EnableSlowOperationLogging: true,
		SlowOperationThreshold:     50 * time.Millisecond, // Umbral bajo para demostrar
	}

	if err := redis.InitWithConfig(advancedConfig); err != nil {
		customLogger.WithFields(map[string]interface{}{
			"error": err.Error(),
		}).Fatal("Failed to initialize Redis with advanced configuration")
	}

	customLogger.Info("✅ Redis re-initialized with advanced logging configuration")

	// ✅ ===== PASO 5: OPERACIONES CON LOGGING DETALLADO =====
	printStep(5, "Operaciones con Logging Detallado")

	if err := demoAdvancedOperations(ctx, customLogger); err != nil {
		customLogger.WithFields(map[string]interface{}{
			"error": err.Error(),
		}).Error("Advanced operations failed")
	}

	// ✅ ===== PASO 6: DEPENDENCY INJECTION CON CACHE SERVICE =====
	printStep(6, "Dependency Injection con CacheService")

	if err := demoCacheService(ctx, customLogger); err != nil {
		customLogger.WithFields(map[string]interface{}{
			"error": err.Error(),
		}).Error("CacheService demo failed")
	}

	// ✅ ===== PASO 7: OPERACIONES ESPECÍFICAS DE VALIDACIÓN =====
	printStep(7, "Operaciones Específicas de Validación")

	if err := demoValidationOperations(ctx, customLogger); err != nil {
		customLogger.WithFields(map[string]interface{}{
			"error": err.Error(),
		}).Error("Validation operations failed")
	}

	// ✅ ===== PASO 8: CIRCUIT BREAKER Y MANEJO DE ERRORES =====
	printStep(8, "Circuit Breaker y Manejo de Errores")

	if err := demoCircuitBreaker(ctx, customLogger); err != nil {
		customLogger.WithFields(map[string]interface{}{
			"error": err.Error(),
		}).Error("Circuit breaker demo failed")
	}

	// ✅ ===== PASO 9: MODO INTERACTIVO =====
	if os.Getenv("DEMO_INTERACTIVE") == "true" {
		printStep(9, "Modo Interactivo - Monitoreo Continuo")
		runInteractiveMode(ctx, customLogger)
	}

	customLogger.WithFields(map[string]interface{}{
		"total_steps": 8,
		"demo_type":   "comprehensive",
	}).Info("✅ Redis demo completed successfully")
}

// ✅ ===== FUNCIONES DE DEMOSTRACIÓN =====

func printStep(step int, description string) {
	fmt.Printf("\n🔄 PASO %d: %s\n", step, description)
	fmt.Println("═══════════════════════════════════════════════")
}

func setupEnvironment() {
	setEnvDefault("REDIS_ADDRESS", "localhost:6379")
	setEnvDefault("REDIS_PASSWORD", "")
	setEnvDefault("REDIS_DB", "0")
	setEnvDefault("SERVICE_NAME", "redis-demo")
	setEnvDefault("REDIS_ENABLE_OPERATION_LOGGING", "false")
	setEnvDefault("REDIS_ENABLE_SLOW_OPERATION_LOGGING", "true")
	setEnvDefault("REDIS_SLOW_OPERATION_THRESHOLD", "100ms")
}

func demoBasicOperations(ctx context.Context) error {
	fmt.Println("📝 Probando operaciones básicas...")

	// String operations
	if err := redis.Set(ctx, "demo:string", "Hello Redis!", 5*time.Minute); err != nil {
		return fmt.Errorf("failed to set string: %w", err)
	}

	value, err := redis.Get(ctx, "demo:string")
	if err != nil {
		return fmt.Errorf("failed to get string: %w", err)
	}
	fmt.Printf("✅ String value: %s\n", value)

	// JSON operations
	user := User{
		ID:      1,
		Name:    "John Doe",
		Email:   "john@example.com",
		Created: time.Now(),
		Active:  true,
		Metadata: map[string]interface{}{
			"department": "Engineering",
			"role":       "Senior Developer",
		},
	}

	if err := redis.SetJSON(ctx, "demo:user:1", user, 10*time.Minute); err != nil {
		return fmt.Errorf("failed to set JSON: %w", err)
	}

	var retrievedUser User
	if err := redis.GetJSON(ctx, "demo:user:1", &retrievedUser); err != nil {
		return fmt.Errorf("failed to get JSON: %w", err)
	}
	fmt.Printf("✅ Retrieved user: %+v\n", retrievedUser)

	return nil
}

func demoAdvancedOperations(ctx context.Context, logger *logging.Logger) error {
	fmt.Println("🚀 Probando operaciones con logging avanzado...")

	// Operaciones que generarán logs detallados
	operations := []struct {
		name string
		fn   func() error
	}{
		{"Fast SET operation", func() error {
			return redis.Set(ctx, "demo:fast", "quick value", time.Minute)
		}},
		{"Slow JSON operation", func() error {
			// Simular operación lenta con datos complejos
			complexData := make(map[string]interface{})
			for i := 0; i < 1000; i++ {
				complexData[fmt.Sprintf("key_%d", i)] = fmt.Sprintf("value_%d", i)
			}
			time.Sleep(60 * time.Millisecond) // Forzar que sea "lenta"
			return redis.SetJSON(ctx, "demo:complex", complexData, time.Minute)
		}},
		{"Batch delete operation", func() error {
			return redis.Delete(ctx, "demo:fast", "demo:complex", "demo:string")
		}},
	}

	for _, op := range operations {
		fmt.Printf("  🔄 Executing: %s\n", op.name)
		if err := op.fn(); err != nil {
			logger.WithFields(map[string]interface{}{
				"operation": op.name,
				"error":     err.Error(),
			}).Error("Operation failed")
			return err
		}
		time.Sleep(100 * time.Millisecond) // Pausa para observar logs
	}

	return nil
}

func demoCacheService(ctx context.Context, logger *logging.Logger) error {
	fmt.Println("🏗️ Probando CacheService con dependency injection...")

	// Crear servicio de cache con configuración específica
	cacheConfig := &redis.CacheConfig{
		Logger:                     logger,
		ServiceName:                "user-cache-service",
		ComponentName:              "user-cache",
		EnableOperationLogging:     true,
		EnableSlowOperationLogging: true,
		SlowOperationThreshold:     30 * time.Millisecond,
	}

	cacheService := redis.NewCacheService(cacheConfig)

	// Operaciones con el servicio
	users := []User{
		{ID: 101, Name: "Alice Smith", Email: "alice@example.com", Created: time.Now(), Active: true},
		{ID: 102, Name: "Bob Johnson", Email: "bob@example.com", Created: time.Now(), Active: false},
		{ID: 103, Name: "Carol Davis", Email: "carol@example.com", Created: time.Now(), Active: true},
	}

	// Guardar usuarios
	for _, user := range users {
		key := fmt.Sprintf("cache:user:%d", user.ID)
		if err := cacheService.SetJSON(ctx, key, user, 15*time.Minute); err != nil {
			return fmt.Errorf("failed to cache user %d: %w", user.ID, err)
		}
		fmt.Printf("✅ Cached user %d\n", user.ID)
	}

	// Recuperar usuarios
	for _, user := range users {
		key := fmt.Sprintf("cache:user:%d", user.ID)
		var cachedUser User
		if err := cacheService.GetJSON(ctx, key, &cachedUser); err != nil {
			return fmt.Errorf("failed to retrieve user %d: %w", user.ID, err)
		}
		fmt.Printf("✅ Retrieved cached user: %s\n", cachedUser.Name)
	}

	// Limpiar cache
	keys := []string{"cache:user:101", "cache:user:102", "cache:user:103"}
	if err := cacheService.Delete(ctx, keys...); err != nil {
		return fmt.Errorf("failed to delete cache keys: %w", err)
	}
	fmt.Printf("✅ Cleaned up %d cache entries\n", len(keys))

	return nil
}

func demoValidationOperations(ctx context.Context, logger *logging.Logger) error {
	fmt.Println("🔍 Probando operaciones específicas de validación...")

	logger.Info("Starting validation operations demo")

	// Crear resultados de validación
	validationResults := []ValidationResult{
		{JobID: 1001, Service: "user-service", Status: "success", Message: "User validation passed", Timestamp: time.Now()},
		{JobID: 1002, Service: "order-service", Status: "failed", Message: "Invalid order data", Timestamp: time.Now()},
		{JobID: 1003, Service: "payment-service", Status: "pending", Message: "Awaiting payment confirmation", Timestamp: time.Now()},
	}

	// Guardar resultados de validación
	for _, result := range validationResults {
		if err := redis.SetValidationCache(ctx, result.Service, result.JobID, result, 30*time.Minute); err != nil {
			return fmt.Errorf("failed to set validation cache for job %d: %w", result.JobID, err)
		}
		fmt.Printf("✅ Stored validation result for job %d (%s)\n", result.JobID, result.Status)
	}

	// Recuperar resultados de validación
	for _, expected := range validationResults {
		var retrieved ValidationResult
		if err := redis.GetValidationCache(ctx, expected.Service, expected.JobID, &retrieved); err != nil {
			return fmt.Errorf("failed to get validation cache for job %d: %w", expected.JobID, err)
		}
		fmt.Printf("✅ Retrieved validation: Job %d - %s (%s)\n",
			retrieved.JobID, retrieved.Status, retrieved.Message)
	}

	// Limpiar resultados específicos
	for _, result := range validationResults {
		if err := redis.DeleteValidationCache(ctx, result.Service, result.JobID); err != nil {
			return fmt.Errorf("failed to delete validation cache for job %d: %w", result.JobID, err)
		}
	}
	fmt.Printf("✅ Cleaned up %d validation cache entries\n", len(validationResults))

	return nil
}

func demoCircuitBreaker(ctx context.Context, logger *logging.Logger) error {
	fmt.Println("⚡ Probando Circuit Breaker y manejo de errores...")

	// Operación normal que debería funcionar
	if err := redis.Set(ctx, "cb:test", "circuit breaker test", time.Minute); err != nil {
		logger.WithFields(map[string]interface{}{
			"operation": "circuit_breaker_test",
			"error":     err.Error(),
		}).Error("Circuit breaker test failed")
		return err
	}
	fmt.Println("✅ Circuit breaker allows normal operations")

	// Intentar operación con clave inexistente (para demostrar logging de errores)
	_, err := redis.Get(ctx, "nonexistent:key")
	if err != nil {
		fmt.Printf("⚠️ Expected error for nonexistent key: %v\n", err)
	}

	// Limpiar
	if err := redis.Delete(ctx, "cb:test"); err != nil {
		return fmt.Errorf("failed to cleanup circuit breaker test: %w", err)
	}

	return nil
}

func runInteractiveMode(ctx context.Context, logger *logging.Logger) {
	fmt.Println("🖥️ Entrando en modo interactivo...")
	fmt.Println("   El sistema continuará ejecutando operaciones de monitoreo.")
	fmt.Println("   Presiona Ctrl+C para salir.")

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	counter := 1
	for range ticker.C {
		// Operación de monitoreo periódica
		key := fmt.Sprintf("monitoring:heartbeat:%d", counter)
		heartbeat := map[string]interface{}{
			"counter":   counter,
			"timestamp": time.Now().Format(time.RFC3339),
			"status":    "active",
		}

		if err := redis.SetJSON(ctx, key, heartbeat, time.Minute); err != nil {
			logger.WithFields(map[string]interface{}{
				"counter": counter,
				"error":   err.Error(),
			}).Error("Heartbeat operation failed")
		} else {
			fmt.Printf("💓 Heartbeat %d sent successfully\n", counter)
		}

		counter++

		// Limpiar heartbeats antiguos cada 10 iteraciones
		if counter%10 == 0 {
			oldKey := fmt.Sprintf("monitoring:heartbeat:%d", counter-10)
			redis.Delete(ctx, oldKey)
		}
	}
}

// ✅ ===== UTILIDADES =====

// setEnvDefault asigna un valor por defecto si la variable no existe
func setEnvDefault(key, defaultValue string) {
	if os.Getenv(key) == "" {
		os.Setenv(key, defaultValue)
	}
}

// getEnv obtiene una variable de entorno con fallback
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
