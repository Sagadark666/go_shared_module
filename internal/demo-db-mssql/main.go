package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"time"

	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/db/mssql"
	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/logging"
)

func main() {
	fmt.Println("🚀 MSSQL Package Demo - Complete Feature Showcase")
	fmt.Println("================================================================================")

	// ========== PASO 1: Configurar Logging ==========
	fmt.Println("\n📝 PASO 1: Configurando sistema de logging...")
	logger := setupLogging()

	// ========== PASO 2: Configuraciones con Dependency Injection ==========
	fmt.Println("\n🔧 PASO 2: Configurando DBManager con dependency injection...")

	// Configuración del manager con logger personalizado
	managerConfig := &mssql.ManagerConfig{
		Logger:        logger,
		ServiceName:   "mssql-demo-service",
		ComponentName: "database-manager",
	}

	dbManager := mssql.NewDBManagerWithConfig(managerConfig)
	logger.Info("DBManager creado con configuración personalizada")

	// ========== PASO 3: Configuraciones de Base de Datos ==========
	fmt.Println("\n🗄️ PASO 3: Configurando conexiones con logging habilitado...")

	// Configuración principal con logging completo
	primaryConfig := createPrimaryConfig(logger)
	dbManager.AddConfig("primary", primaryConfig)

	// Configuración secundaria (opcional) sin logger específico
	if secondaryHost := os.Getenv("DB_HOST_SECONDARY"); secondaryHost != "" {
		secondaryConfig := createSecondaryConfig()
		dbManager.AddConfig("secondary", secondaryConfig)
	}

	// ========== PASO 4: Demostrar Conexiones con Circuit Breaker ==========
	fmt.Println("\n� PASO 4: Conectando con protección de Circuit Breaker...")
	ctx := context.Background()

	if err := demonstrateConnections(ctx, dbManager, logger); err != nil {
		logger.Fatal("Error en demostración de conexiones: %v", err)
	}

	// ========== PASO 5: Operaciones con Logging Detallado ==========
	fmt.Println("\n⚡ PASO 5: Ejecutando operaciones con logging detallado...")
	if err := demonstrateOperationsWithLogging(ctx, dbManager, logger); err != nil {
		logger.Error("Error en operaciones: %v", err)
	}

	// ========== PASO 6: Simular Fallas y Recovery ==========
	fmt.Println("\n🛠️ PASO 6: Simulando fallas y recovery automático...")
	demonstrateCircuitBreakerFailures(ctx, dbManager, logger)

	// ========== PASO 7: Transacciones con Logging ==========
	fmt.Println("\n💼 PASO 7: Demostrando transacciones con logging...")
	demonstrateTransactions(ctx, dbManager, logger)

	// ========== PASO 8: Métricas y Estado Final ==========
	fmt.Println("\n📊 PASO 8: Métricas finales y cleanup...")
	showFinalMetrics(dbManager, logger)

	fmt.Println("\n✅ Demo completado exitosamente!")
	fmt.Println("================================================================================")
}

// ========== FUNCIONES DE CONFIGURACIÓN ==========

// setupLogging configura el sistema de logging para el demo
func setupLogging() *logging.Logger {
	fmt.Println("  🔧 Configurando logger con formato JSON...")

	// Crear logger personalizado con JSON formatter
	logger := logging.New(logging.Config{
		Level:       logging.DEBUG,
		Output:      os.Stdout,
		Formatter:   &logging.JSONFormatter{},
		CallerDepth: 3,
	})

	logger.WithFields(map[string]interface{}{
		"demo_version": "1.0",
		"component":    "mssql-demo",
		"stage":        "setup",
	}).Info("Sistema de logging configurado correctamente")

	return logger
}

// createPrimaryConfig crea la configuración principal con logging completo
func createPrimaryConfig(logger *logging.Logger) *mssql.DBConfig {
	fmt.Println("  📋 Creando configuración principal con logging habilitado...")

	config := &mssql.DBConfig{
		Host:     getEnv("DB_HOST_PRIMARY", "localhost"),
		Database: getEnv("DB_DATABASE_PRIMARY", "master"),
		User:     getEnv("DB_USER_PRIMARY", "sa"),
		Password: getEnv("DB_PASSWORD_PRIMARY", "yourStrongPassword"),
		Port:     getEnvInt("DB_PORT_PRIMARY", 1433),

		// ✅ Configuración de logging completa
		Logger:                 logger,
		ServiceName:            "mssql-demo-service",
		ComponentName:          "primary-database",
		EnableQueryLogging:     true,
		EnableSlowQueryLogging: true,
		SlowQueryThreshold:     500 * time.Millisecond, // Umbral más bajo para demo
	}

	logger.WithFields(map[string]interface{}{
		"host":                    config.Host,
		"database":                config.Database,
		"port":                    config.Port,
		"query_logging_enabled":   config.EnableQueryLogging,
		"slow_query_logging":      config.EnableSlowQueryLogging,
		"slow_query_threshold_ms": config.SlowQueryThreshold.Milliseconds(),
	}).Info("Configuración principal creada con logging habilitado")

	return config
}

// createSecondaryConfig crea una configuración secundaria sin logger específico
func createSecondaryConfig() *mssql.DBConfig {
	fmt.Println("  📋 Creando configuración secundaria (usa logger por defecto)...")

	config := &mssql.DBConfig{
		Host:     getEnv("DB_HOST_SECONDARY", "localhost"),
		Database: getEnv("DB_DATABASE_SECONDARY", "secondary_db"),
		User:     getEnv("DB_USER_SECONDARY", "sa"),
		Password: getEnv("DB_PASSWORD_SECONDARY", "yourStrongPassword"),
		Port:     getEnvInt("DB_PORT_SECONDARY", 1434),

		// ✅ Sin logger específico - usará el DefaultLogger
		ServiceName:            "mssql-demo-service",
		ComponentName:          "secondary-database",
		EnableQueryLogging:     false, // Logging deshabilitado para contrastar
		EnableSlowQueryLogging: true,
		SlowQueryThreshold:     2 * time.Second,
	}

	fmt.Printf("  ✓ Configuración secundaria: %s:%d/%s\n",
		config.Host, config.Port, config.Database)

	return config
}

// ========== FUNCIONES DE DEMOSTRACIÓN ==========

// demonstrateConnections demuestra el proceso de conexión con circuit breaker
func demonstrateConnections(ctx context.Context, dbManager *mssql.DBManager, logger *logging.Logger) error {
	fmt.Println("  🔌 Conectando a base de datos principal...")

	// Simular timeout en contexto para demostrar manejo de errores
	connectCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	startTime := time.Now()
	err := dbManager.Connect(connectCtx, "primary")
	duration := time.Since(startTime)

	if err != nil {
		logger.WithFields(map[string]interface{}{
			"connection_name": "primary",
			"duration_ms":     duration.Milliseconds(),
			"error":           err.Error(),
		}).Error("Fallo en conexión primaria")
		return fmt.Errorf("conexión primaria falló: %w", err)
	}

	logger.WithFields(map[string]interface{}{
		"connection_name": "primary",
		"duration_ms":     duration.Milliseconds(),
		"status":          "connected",
	}).Info("Conexión primaria establecida exitosamente")

	// Intentar conexión secundaria si está configurada
	if _, err := dbManager.GetDB("secondary"); err == nil {
		fmt.Println("  🔌 Conectando a base de datos secundaria...")

		startTime = time.Now()
		err = dbManager.Connect(connectCtx, "secondary")
		duration = time.Since(startTime)

		if err != nil {
			logger.WithFields(map[string]interface{}{
				"connection_name": "secondary",
				"duration_ms":     duration.Milliseconds(),
				"error":           err.Error(),
			}).Warn("Conexión secundaria falló - continuando solo con primaria")
		} else {
			logger.WithFields(map[string]interface{}{
				"connection_name": "secondary",
				"duration_ms":     duration.Milliseconds(),
				"status":          "connected",
			}).Info("Conexión secundaria establecida exitosamente")
		}
	}

	fmt.Println("  ✓ Conexiones establecidas con circuit breaker protection")
	return nil
}

// demonstrateOperationsWithLogging demuestra operaciones con logging detallado
func demonstrateOperationsWithLogging(ctx context.Context, dbManager *mssql.DBManager, logger *logging.Logger) error {
	fmt.Println("  ⚡ Ejecutando queries con logging detallado...")

	// 1. Query simple con logging
	fmt.Println("    📊 Query simple: SELECT 1+1")
	rows, err := dbManager.QueryContext(ctx, "primary", "SELECT 1+1 as result")
	if err != nil {
		return fmt.Errorf("query simple falló: %w", err)
	}
	defer rows.Close()

	var result int
	if rows.Next() {
		rows.Scan(&result)
		logger.WithFields(map[string]interface{}{
			"query_result": result,
			"query_type":   "simple_math",
		}).Info("Query simple ejecutada exitosamente")
	}

	// 2. Query con argumentos
	fmt.Println("    📊 Query con parámetros: información del servidor")
	rows, err = dbManager.QueryContext(ctx, "primary", "SELECT @@VERSION as version, @@SERVERNAME as server_name")
	if err != nil {
		return fmt.Errorf("query de información falló: %w", err)
	}
	defer rows.Close()

	if rows.Next() {
		var version, serverName string
		rows.Scan(&version, &serverName)
		logger.WithFields(map[string]interface{}{
			"server_name":  serverName,
			"version_info": version[:50] + "...", // Truncar para logging
			"query_type":   "server_info",
		}).Info("Información del servidor obtenida")
	}

	// 3. Query lenta simulada (para demostrar slow query logging)
	fmt.Println("    ⏱️  Query lenta simulada...")
	rows, err = dbManager.QueryContext(ctx, "primary", "WAITFOR DELAY '00:00:01'; SELECT 'slow_query' as type")
	if err != nil {
		return fmt.Errorf("query lenta falló: %w", err)
	}
	defer rows.Close()

	if rows.Next() {
		var queryType string
		rows.Scan(&queryType)
		logger.WithFields(map[string]interface{}{
			"query_type":  queryType,
			"intentional": true,
		}).Info("Query lenta completada (detectada automáticamente)")
	}

	// 4. Operación EXEC
	fmt.Println("    🔧 Ejecutando statement (CREATE/DROP temporal)")
	_, err = dbManager.ExecContext(ctx, "primary", "IF OBJECT_ID('tempdb..#demo_table') IS NOT NULL DROP TABLE #demo_table")
	if err != nil {
		logger.WithFields(map[string]interface{}{
			"operation": "drop_temp_table",
			"error":     err.Error(),
		}).Warn("Error eliminando tabla temporal (puede no existir)")
	}

	_, err = dbManager.ExecContext(ctx, "primary", "CREATE TABLE #demo_table (id INT, name VARCHAR(50))")
	if err != nil {
		return fmt.Errorf("crear tabla temporal falló: %w", err)
	}

	logger.WithFields(map[string]interface{}{
		"operation":  "create_temp_table",
		"table_name": "#demo_table",
	}).Info("Tabla temporal creada exitosamente")

	fmt.Println("  ✓ Operaciones con logging completadas")
	return nil
}

// demonstrateCircuitBreakerFailures simula fallas para probar circuit breaker
func demonstrateCircuitBreakerFailures(ctx context.Context, dbManager *mssql.DBManager, logger *logging.Logger) {
	fmt.Println("  🛠️ Simulando fallas para activar circuit breaker...")

	// Simular queries que fallan
	for i := 0; i < 3; i++ {
		fmt.Printf("    ❌ Simulando falla %d/3...\n", i+1)

		_, err := dbManager.QueryContext(ctx, "primary", "SELECT * FROM tabla_que_no_existe")
		if err != nil {
			logger.WithFields(map[string]interface{}{
				"failure_attempt": i + 1,
				"error":           err.Error(),
				"test_type":       "circuit_breaker_simulation",
			}).Warn("Falla simulada registrada")
		}

		time.Sleep(100 * time.Millisecond)
	}

	// Volver a operaciones normales
	fmt.Println("    ✅ Retornando a operaciones normales...")
	time.Sleep(1 * time.Second)

	_, err := dbManager.QueryContext(ctx, "primary", "SELECT 'recovery_test' as status")
	if err != nil {
		logger.WithFields(map[string]interface{}{
			"test_type": "recovery_attempt",
			"error":     err.Error(),
		}).Error("Falló intento de recuperación")
	} else {
		logger.WithFields(map[string]interface{}{
			"test_type": "recovery_attempt",
			"status":    "successful",
		}).Info("Circuit breaker se recuperó exitosamente")
	}

	fmt.Println("  ✓ Simulación de circuit breaker completada")
}

// demonstrateTransactions demuestra transacciones con logging
func demonstrateTransactions(ctx context.Context, dbManager *mssql.DBManager, logger *logging.Logger) {
	fmt.Println("  💼 Ejecutando transacciones con logging...")

	err := dbManager.WithTx(ctx, "primary", func(tx *sql.Tx) error {
		logger.WithFields(map[string]interface{}{
			"operation": "transaction_start",
			"tx_type":   "demo_transaction",
		}).Info("Transacción iniciada")

		// Operaciones dentro de la transacción
		_, err := tx.ExecContext(ctx, "IF OBJECT_ID('tempdb..#tx_demo') IS NOT NULL DROP TABLE #tx_demo")
		if err != nil {
			logger.WithFields(map[string]interface{}{
				"operation": "tx_drop_table",
				"error":     err.Error(),
			}).Debug("Error en DROP (esperado si tabla no existe)")
		}

		_, err = tx.ExecContext(ctx, "CREATE TABLE #tx_demo (id INT, data VARCHAR(100))")
		if err != nil {
			return fmt.Errorf("error creando tabla en transacción: %w", err)
		}

		_, err = tx.ExecContext(ctx, "INSERT INTO #tx_demo VALUES (1, 'test_data'), (2, 'more_data')")
		if err != nil {
			return fmt.Errorf("error insertando datos en transacción: %w", err)
		}

		logger.WithFields(map[string]interface{}{
			"operation":      "transaction_operations",
			"tables_created": 1,
			"rows_inserted":  2,
		}).Info("Operaciones de transacción completadas")

		return nil
	})

	if err != nil {
		logger.WithFields(map[string]interface{}{
			"operation": "transaction_complete",
			"status":    "rolled_back",
			"error":     err.Error(),
		}).Error("Transacción falló y fue revertida")
	} else {
		logger.WithFields(map[string]interface{}{
			"operation": "transaction_complete",
			"status":    "committed",
		}).Info("Transacción completada exitosamente")
	}

	fmt.Println("  ✓ Demostración de transacciones completada")
}

// showFinalMetrics muestra métricas finales y hace cleanup
func showFinalMetrics(dbManager *mssql.DBManager, logger *logging.Logger) {
	fmt.Println("  📊 Mostrando métricas finales...")

	// Log de métricas finales
	logger.WithFields(map[string]interface{}{
		"demo_phase":        "completion",
		"total_connections": 1, // Podríamos implementar un contador
		"demo_successful":   true,
	}).Info("Demo completado - métricas finales")

	// Cleanup
	fmt.Println("  🧹 Realizando cleanup...")
	dbManager.Close()

	logger.WithFields(map[string]interface{}{
		"operation": "cleanup",
		"status":    "completed",
	}).Info("Cleanup de conexiones completado")

	fmt.Println("  ✓ Métricas y cleanup completados")
}

// Funciones auxiliares para obtener variables de entorno
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
