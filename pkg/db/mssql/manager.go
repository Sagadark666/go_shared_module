package mssql

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/circuitbreaker"
	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/logging"
	"sync"
	"time"
)

var (
	instance *DBManager
	once     sync.Once
)

// GetConfigFromEnv obtiene la configuración de variables de entorno
func GetConfigFromEnv() *DBConfig {
	return &DBConfig{
		Host:                   os.Getenv("DB_HOST"),
		Database:               os.Getenv("DB_DATABASE"),
		User:                   os.Getenv("DB_USER"),
		Password:               os.Getenv("DB_PASSWORD"),
		Port:                   1433, // Valor por defecto
		ServiceName:            os.Getenv("SERVICE_NAME"),
		ComponentName:          "mssql-db",
		EnableQueryLogging:     os.Getenv("DB_ENABLE_QUERY_LOGGING") == "true",
		EnableSlowQueryLogging: os.Getenv("DB_ENABLE_SLOW_QUERY_LOGGING") == "true",
		SlowQueryThreshold:     2 * time.Second, // Default threshold
	}
}

// NewDBManager crea una nueva instancia de DBManager
func NewDBManager() *DBManager {
	once.Do(func() {
		instance = &DBManager{
			connections:     make(map[string]*sql.DB),
			configs:         make(map[string]*DBConfig),
			circuitBreakers: make(map[string]*circuitbreaker.Breaker),
			loggers:         make(map[string]*logging.Logger),
			logger:          logging.DefaultLogger, // Logger global por defecto
		}
	})
	return instance
}

// NewDBManagerWithConfig crea una nueva instancia de DBManager con configuración
func NewDBManagerWithConfig(config *ManagerConfig) *DBManager {
	once.Do(func() {
		logger := logging.DefaultLogger
		if config != nil && config.Logger != nil {
			logger = config.Logger
		}

		instance = &DBManager{
			connections:     make(map[string]*sql.DB),
			configs:         make(map[string]*DBConfig),
			circuitBreakers: make(map[string]*circuitbreaker.Breaker),
			loggers:         make(map[string]*logging.Logger),
			logger:          logger,
		}
	})
	return instance
}

// AddConfig añade una configuración para una conexión específica
func (m *DBManager) AddConfig(connectionName string, conf *DBConfig) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.configs[connectionName] = conf

	// ✅ Resolver logger para esta conexión
	logger := m.resolveLogger(conf)
	m.loggers[connectionName] = logger

	// ✅ Log de configuración añadida
	logger.WithFields(map[string]interface{}{
		"connection_name": connectionName,
		"database":        conf.Database,
		"host":            conf.Host,
		"port":            conf.Port,
		"service_name":    conf.ServiceName,
		"component":       conf.ComponentName,
	}).Info("Database configuration added")
}

// resolveLogger resuelve qué logger usar para una configuración
func (m *DBManager) resolveLogger(config *DBConfig) *logging.Logger {
	// 1. Si la configuración tiene un logger específico, usarlo
	if config.Logger != nil {
		return config.Logger
	}

	// 2. Si no, usar el logger global del manager
	if m.logger != nil {
		return m.logger
	}

	// 3. Como último recurso, usar el DefaultLogger
	return logging.DefaultLogger
}

// getLogger obtiene el logger para una conexión específica
func (m *DBManager) getLogger(connectionName string) *logging.Logger {
	if logger, exists := m.loggers[connectionName]; exists {
		return logger
	}

	// Fallback al logger global del manager
	if m.logger != nil {
		return m.logger
	}

	// Último recurso
	return logging.DefaultLogger
}

// GetDB devuelve la conexión para un nombre específico
func (m *DBManager) GetDB(connectionName string) (*sql.DB, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	db, exists := m.connections[connectionName]
	if !exists {
		return nil, fmt.Errorf("connection '%s' not found", connectionName)
	}
	return db, nil
}

// getOrCreateCircuitBreaker obtiene o crea un circuit breaker para la conexión
func (m *DBManager) getOrCreateCircuitBreaker(connectionName string) *circuitbreaker.Breaker {
	// Check if already exists (read lock)
	m.mu.RLock()
	if cb, exists := m.circuitBreakers[connectionName]; exists {
		m.mu.RUnlock()
		return cb
	}
	m.mu.RUnlock()

	// Create new circuit breaker (write lock)
	m.mu.Lock()
	defer m.mu.Unlock()

	// Double-check after acquiring write lock
	if cb, exists := m.circuitBreakers[connectionName]; exists {
		return cb
	}

	// ✅ Get logger for this connection
	logger := m.getLogger(connectionName)

	// Create circuit breaker with database-specific configuration
	config := circuitbreaker.DatabaseConfig(fmt.Sprintf("mssql_%s", connectionName))
	cb := circuitbreaker.New(config)
	m.circuitBreakers[connectionName] = cb

	// ✅ Log circuit breaker creation
	logger.WithFields(map[string]interface{}{
		"connection_name":      connectionName,
		"circuit_breaker_name": fmt.Sprintf("mssql_%s", connectionName),
		"failure_threshold":    config.MaxFailures,
		"recovery_timeout":     config.ResetTimeout,
	}).Info("Circuit breaker created for database connection")

	return cb
}

// QueryContext executes a query with circuit breaker protection
func (m *DBManager) QueryContext(ctx context.Context, connectionName, query string, args ...interface{}) (*sql.Rows, error) {
	logger := m.getLogger(connectionName)
	startTime := time.Now()

	// ✅ Check if query logging is enabled
	config := m.configs[connectionName]
	logQuery := config != nil && config.EnableQueryLogging

	if logQuery {
		logger.WithFields(map[string]interface{}{
			"connection_name": connectionName,
			"query":           query,
			"args_count":      len(args),
			"operation":       "query",
		}).Debug("Executing database query")
	}

	cb := m.getOrCreateCircuitBreaker(connectionName)

	result, err := cb.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
		db, err := m.GetDB(connectionName)
		if err != nil {
			return nil, err
		}
		// return db.QueryContext(ctx, query, args...)
		return db.Query(query, args...)
	})

	duration := time.Since(startTime)

	// ✅ Log execution result
	logFields := map[string]interface{}{
		"connection_name": connectionName,
		"duration_ms":     duration.Milliseconds(),
		"operation":       "query",
		"success":         err == nil,
	}

	if config != nil && config.EnableSlowQueryLogging && duration > config.SlowQueryThreshold {
		logFields["slow_query"] = true
		if logQuery {
			logFields["query"] = query
		}
		logger.WithFields(logFields).Warn("Slow database query detected")
	} else if logQuery {
		logger.WithFields(logFields).Debug("Database query completed")
	}

	if err != nil {
		logger.WithFields(map[string]interface{}{
			"connection_name": connectionName,
			"duration_ms":     duration.Milliseconds(),
			"operation":       "query",
			"error":           err.Error(),
		}).Error("Database query failed")
		return nil, err
	}

	return result.(*sql.Rows), nil
}

// ExecContext executes a statement with circuit breaker protection
func (m *DBManager) ExecContext(ctx context.Context, connectionName, query string, args ...interface{}) (sql.Result, error) {
	logger := m.getLogger(connectionName)
	startTime := time.Now()

	// ✅ Check if query logging is enabled
	config := m.configs[connectionName]
	logQuery := config != nil && config.EnableQueryLogging

	if logQuery {
		logger.WithFields(map[string]interface{}{
			"connection_name": connectionName,
			"query":           query,
			"args_count":      len(args),
			"operation":       "exec",
		}).Debug("Executing database statement")
	}

	cb := m.getOrCreateCircuitBreaker(connectionName)

	result, err := cb.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
		db, err := m.GetDB(connectionName)
		if err != nil {
			return nil, err
		}
		return db.ExecContext(ctx, query, args...)
	})

	duration := time.Since(startTime)

	// ✅ Log execution result
	logFields := map[string]interface{}{
		"connection_name": connectionName,
		"duration_ms":     duration.Milliseconds(),
		"operation":       "exec",
		"success":         err == nil,
	}

	if config != nil && config.EnableSlowQueryLogging && duration > config.SlowQueryThreshold {
		logFields["slow_query"] = true
		if logQuery {
			logFields["query"] = query
		}
		logger.WithFields(logFields).Warn("Slow database statement detected")
	} else if logQuery {
		logger.WithFields(logFields).Debug("Database statement completed")
	}

	if err != nil {
		logger.WithFields(map[string]interface{}{
			"connection_name": connectionName,
			"duration_ms":     duration.Milliseconds(),
			"operation":       "exec",
			"error":           err.Error(),
		}).Error("Database statement failed")
		return nil, err
	}

	return result.(sql.Result), nil
}

// PrepareContext prepares a statement with circuit breaker protection
func (m *DBManager) PrepareContext(ctx context.Context, connectionName, query string) (*sql.Stmt, error) {
	logger := m.getLogger(connectionName)
	startTime := time.Now()

	// ✅ Check if query logging is enabled
	config := m.configs[connectionName]
	logQuery := config != nil && config.EnableQueryLogging

	if logQuery {
		logger.WithFields(map[string]interface{}{
			"connection_name": connectionName,
			"query":           query,
			"operation":       "prepare",
		}).Debug("Preparing database statement")
	}

	cb := m.getOrCreateCircuitBreaker(connectionName)

	result, err := cb.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
		db, err := m.GetDB(connectionName)
		if err != nil {
			return nil, err
		}
		return db.PrepareContext(ctx, query)
	})

	duration := time.Since(startTime)

	// ✅ Log execution result
	logFields := map[string]interface{}{
		"connection_name": connectionName,
		"duration_ms":     duration.Milliseconds(),
		"operation":       "prepare",
		"success":         err == nil,
	}

	if logQuery {
		logger.WithFields(logFields).Debug("Database statement preparation completed")
	}

	if err != nil {
		logger.WithFields(map[string]interface{}{
			"connection_name": connectionName,
			"duration_ms":     duration.Milliseconds(),
			"operation":       "prepare",
			"error":           err.Error(),
		}).Error("Database statement preparation failed")
		return nil, err
	}

	return result.(*sql.Stmt), nil
}

// ✅ Agregar estas funciones públicas al manager.go

// GetLogger devuelve el logger global del DBManager
func (m *DBManager) GetLogger(connectionName ...string) *logging.Logger {
	if len(connectionName) == 0 {
		return m.logger
	}
	name := connectionName[0]
	return m.getLogger(name)
}

// GetConnectionLogger devuelve el logger específico para una conexión
func (m *DBManager) GetConnectionLogger(connectionName string) *logging.Logger {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if logger, exists := m.loggers[connectionName]; exists {
		return logger
	}

	// Si no existe logger específico para la conexión, retornar nil
	// El código que llama decidirá qué hacer (usar logger global o default)
	return nil
}
