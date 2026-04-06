// Package redis proporciona una interfaz global para operaciones básicas y avanzadas con Redis,
// incluyendo integración con circuit breaker y logging estructurado.
//
// ⚠️ Nota: Para nuevos desarrollos, se recomienda utilizar el "cache service" para manejar la inyección de dependencias
// y evitar el uso de variables globales. Este paquete se mantiene principalmente para compatibilidad retroactiva.
//
// Funcionalidades principales:
//   - Inicialización configurable de la conexión Redis.
//   - Circuit breaker integrado para resiliencia.
//   - Logging detallado de operaciones y errores.
//   - Operaciones genéricas: Set, Get, Delete, SetJSON, GetJSON.
//   - Operaciones específicas para caché de validaciones.
//
// Uso recomendado: Migrar a un servicio de caché desacoplado para facilitar pruebas, escalabilidad y mantenimiento.
package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/circuitbreaker"
	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/logging"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	Client         *redis.Client
	circuitBreaker *circuitbreaker.Breaker
	logger         *logging.Logger // ✅ Logger global
	config         *Config         // ✅ Configuración global
	ctx            = context.Background()
)

// ✅ Config para inicialización personalizada
type Config struct {
	Address                    string          `default:"localhost:6379"`
	Password                   string          `default:""`
	DB                         int             `default:"0"`
	Logger                     *logging.Logger `optional:"true"`
	ServiceName                string          `default:"unknown"`
	ComponentName              string          `default:"redis"`
	EnableOperationLogging     bool            `default:"false"`
	EnableSlowOperationLogging bool            `default:"true"`
	SlowOperationThreshold     time.Duration   `default:"100ms"`
}

// ✅ ===== GLOBAL SERVICE  =====

// ✅ Init mantenido para backward compatibility
func Init() error {
	redisDB, _ := strconv.Atoi(os.Getenv("REDIS_DB"))

	defaultConfig := &Config{
		Address:                    getEnv("REDIS_ADDRESS", "localhost:6379"),
		Password:                   os.Getenv("REDIS_PASSWORD"),
		DB:                         redisDB,
		ServiceName:                getEnv("SERVICE_NAME", "unknown"),
		ComponentName:              "redis",
		EnableOperationLogging:     getEnv("REDIS_ENABLE_OPERATION_LOGGING", "false") == "true",
		EnableSlowOperationLogging: getEnv("REDIS_ENABLE_SLOW_OPERATION_LOGGING", "true") == "true",
		SlowOperationThreshold:     getDuration("REDIS_SLOW_OPERATION_THRESHOLD", 100*time.Millisecond),
	}

	return InitWithConfig(defaultConfig)
}

// ✅ InitWithConfig nueva función con configuración completa
func InitWithConfig(cfg *Config) error {
	config = cfg

	// ✅ Resolver logger con fallback
	logger = resolveLogger(cfg)

	logger.WithFields(map[string]interface{}{
		"address":   cfg.Address,
		"database":  cfg.DB,
		"service":   cfg.ServiceName,
		"component": cfg.ComponentName,
	}).Info("Initializing Redis connection")

	// Crear cliente Redis
	start := time.Now()
	Client = redis.NewClient(&redis.Options{
		Addr:     cfg.Address,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	// ✅ Inicializar circuit breaker con logging
	initCircuitBreaker()

	// Test de conectividad
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if _, err := Client.Ping(pingCtx).Result(); err != nil {
		connectionDuration := time.Since(start)
		logger.WithFields(map[string]interface{}{
			"address":             cfg.Address,
			"database":            cfg.DB,
			"error":               err.Error(),
			"connection_duration": connectionDuration.String(),
		}).Error("Failed to connect to Redis")
		return err
	}

	connectionDuration := time.Since(start)
	logger.WithFields(map[string]interface{}{
		"address":             cfg.Address,
		"database":            cfg.DB,
		"connection_duration": connectionDuration.String(),
	}).Info("Connected to Redis successfully")

	return nil
}

// ✅ Resolver logger con fallback inteligente
func resolveLogger(cfg *Config) *logging.Logger {
	if cfg.Logger != nil {
		return cfg.Logger.WithFields(map[string]interface{}{
			"component": cfg.ComponentName,
			"service":   cfg.ServiceName,
		})
	}

	return logging.DefaultLogger.WithFields(map[string]interface{}{
		"component": cfg.ComponentName,
		"service":   cfg.ServiceName,
		"source":    "shared-module",
	})
}

// ✅ Inicializar circuit breaker con logging
func initCircuitBreaker() {
	circuitBreaker = circuitbreaker.Get(circuitbreaker.ForRedis("general"))

	logger.WithFields(map[string]interface{}{
		"circuit_breaker_name": "redis_general",
	}).Info("Circuit breaker initialized for Redis")
}

// ✅ Close con logging detallado
func Close() {
	if Client != nil {
		if logger != nil {
			logger.Info("Closing Redis connection")
		}

		if err := Client.Close(); err != nil {
			if logger != nil {
				logger.WithFields(map[string]interface{}{
					"error": err.Error(),
				}).Error("Error closing Redis connection")
			}
		} else {
			if logger != nil {
				logger.Info("Redis connection closed successfully")
			}
		}
	}
}

// ✅ Helper functions
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

// ✅ GetConfig devuelve la configuración actual (útil para testing)
func GetConfig() *Config {
	return config
}

// ✅ GetLogger devuelve el logger actual (útil para testing)
func GetLogger() *logging.Logger {
	return logger
}

// ✅ ===== FUNCIONES GLOBALES (BACKWARD COMPATIBILITY) =====

// Set guarda cualquier valor con expiración automática
func Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return executeRedisOperation(ctx, "SET", key, func() error {
		if circuitBreaker == nil {
			return Client.Set(ctx, key, value, expiration).Err()
		}

		_, err := circuitBreaker.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
			return nil, Client.Set(ctx, key, value, expiration).Err()
		})
		return err
	})
}

// Get obtiene un valor como string
func Get(ctx context.Context, key string) (string, error) {
	var result string
	err := executeRedisOperation(ctx, "GET", key, func() error {
		var operationError error
		if circuitBreaker == nil {
			result, operationError = Client.Get(ctx, key).Result()
			return operationError
		}

		res, operationError := circuitBreaker.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
			return Client.Get(ctx, key).Result()
		})

		if operationError != nil {
			return operationError
		}

		result = res.(string)
		return nil
	})

	return result, err
}

// SetJSON guarda cualquier estructura como JSON
func SetJSON(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return executeRedisOperation(ctx, "SET_JSON", key, func() error {
		jsonData, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("error marshaling JSON: %w", err)
		}
		return Set(ctx, key, jsonData, expiration)
	})
}

// GetJSON obtiene y decodifica JSON a una estructura
func GetJSON(ctx context.Context, key string, dest interface{}) error {
	return executeRedisOperation(ctx, "GET_JSON", key, func() error {
		jsonData, err := Get(ctx, key)
		if err != nil {
			return fmt.Errorf("error getting key: %w", err)
		}
		return json.Unmarshal([]byte(jsonData), dest)
	})
}

// Delete elimina una o más claves
func Delete(ctx context.Context, keys ...string) error {
	keyStr := fmt.Sprintf("%v", keys)
	if len(keys) == 1 {
		keyStr = keys[0]
	}

	return executeRedisOperation(ctx, "DELETE", keyStr, func() error {
		if circuitBreaker == nil {
			return Client.Del(ctx, keys...).Err()
		}

		_, err := circuitBreaker.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
			return nil, Client.Del(ctx, keys...).Err()
		})
		return err
	})
}

// ✅ ===== OPERACIONES ESPECÍFICAS =====

// GetValidationCache - Operación específica para tu caso de uso
func GetValidationCache(ctx context.Context, service string, jobID int, dest interface{}) error {
	key := fmt.Sprintf("%s_cache_id_%d", service, jobID)
	return executeRedisOperation(ctx, "GET_VALIDATION_CACHE", key, func() error {
		return GetJSON(ctx, key, dest)
	})
}

// SetValidationCache - Operación específica para tu caso de uso
func SetValidationCache(ctx context.Context, service string, jobID int, value interface{}, expiration time.Duration) error {
	key := fmt.Sprintf("%s_cache_id_%d", service, jobID)
	return executeRedisOperation(ctx, "SET_VALIDATION_CACHE", key, func() error {
		return SetJSON(ctx, key, value, expiration)
	})
}

// DeleteValidationCache - Operación específica para tu caso de uso
func DeleteValidationCache(ctx context.Context, service string, jobID int) error {
	key := fmt.Sprintf("%s_cache_id_%d", service, jobID)
	return executeRedisOperation(ctx, "DELETE_VALIDATION_CACHE", key, func() error {
		return Delete(ctx, key)
	})
}
