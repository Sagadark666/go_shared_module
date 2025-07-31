package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"shared-module/pkg/circuitbreaker"
	"shared-module/pkg/logging"
	"time"

	"github.com/redis/go-redis/v9"
)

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

// ✅ ===== CACHE SERVICE (PARA DEPENDENCY INJECTION) =====

// CacheService para uso con dependency injection
type CacheService struct {
	client         *redis.Client
	circuitBreaker *circuitbreaker.Breaker
	logger         *logging.Logger
	config         *CacheConfig
}

type CacheConfig struct {
	Logger                     *logging.Logger `optional:"true"`
	ServiceName                string          `default:"unknown"`
	ComponentName              string          `default:"redis-cache"`
	EnableOperationLogging     bool            `default:"false"`
	EnableSlowOperationLogging bool            `default:"true"`
	SlowOperationThreshold     time.Duration   `default:"100ms"`
}

// NewCacheService crea un nuevo servicio de cache con configuración específica
func NewCacheService(cfg *CacheConfig) *CacheService {
	if cfg == nil {
		cfg = &CacheConfig{
			ServiceName:                "unknown",
			ComponentName:              "redis-cache",
			EnableOperationLogging:     false,
			EnableSlowOperationLogging: true,
			SlowOperationThreshold:     100 * time.Millisecond,
		}
	}

	serviceLogger := resolveServiceLogger(cfg)

	return &CacheService{
		client:         Client,         // Usar cliente global
		circuitBreaker: circuitBreaker, // Usar CB global
		logger:         serviceLogger,
		config:         cfg,
	}
}

func resolveServiceLogger(cfg *CacheConfig) *logging.Logger {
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

// Métodos del CacheService
func (c *CacheService) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return c.executeServiceOperation(ctx, "SET", key, func() error {
		if c.circuitBreaker == nil {
			return c.client.Set(ctx, key, value, expiration).Err()
		}

		_, err := c.circuitBreaker.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
			return nil, c.client.Set(ctx, key, value, expiration).Err()
		})
		return err
	})
}

func (c *CacheService) Get(ctx context.Context, key string) (string, error) {
	var result string
	err := c.executeServiceOperation(ctx, "GET", key, func() error {
		var operationError error
		if c.circuitBreaker == nil {
			result, operationError = c.client.Get(ctx, key).Result()
			return operationError
		}

		res, operationError := c.circuitBreaker.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
			return c.client.Get(ctx, key).Result()
		})

		if operationError != nil {
			return operationError
		}

		result = res.(string)
		return nil
	})

	return result, err
}

func (c *CacheService) SetJSON(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return c.executeServiceOperation(ctx, "SET_JSON", key, func() error {
		jsonData, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("error marshaling JSON: %w", err)
		}
		return c.Set(ctx, key, jsonData, expiration)
	})
}

func (c *CacheService) GetJSON(ctx context.Context, key string, dest interface{}) error {
	return c.executeServiceOperation(ctx, "GET_JSON", key, func() error {
		jsonData, err := c.Get(ctx, key)
		if err != nil {
			return fmt.Errorf("error getting key: %w", err)
		}
		return json.Unmarshal([]byte(jsonData), dest)
	})
}

func (c *CacheService) Delete(ctx context.Context, keys ...string) error {
	keyStr := fmt.Sprintf("%v", keys)
	if len(keys) == 1 {
		keyStr = keys[0]
	}

	return c.executeServiceOperation(ctx, "DELETE", keyStr, func() error {
		if c.circuitBreaker == nil {
			return c.client.Del(ctx, keys...).Err()
		}

		_, err := c.circuitBreaker.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
			return nil, c.client.Del(ctx, keys...).Err()
		})
		return err
	})
}

// ✅ ===== HELPERS PARA LOGGING =====

// executeRedisOperation ejecuta una operación Redis con logging (funciones globales)
func executeRedisOperation(ctx context.Context, operation, key string, fn func() error) error {
	if logger == nil {
		// Fallback: ejecutar sin logging si no hay logger inicializado
		return fn()
	}

	start := time.Now()

	// Log de inicio (si está habilitado en la configuración global)
	if config != nil && config.EnableOperationLogging {
		logger.WithFields(map[string]interface{}{
			"operation": operation,
			"key":       key,
		}).Debug("Executing Redis operation")
	}

	err := fn()
	duration := time.Since(start)

	// Log del resultado
	if err != nil {
		if circuitbreaker.IsCircuitOpenError(err) {
			logger.WithFields(map[string]interface{}{
				"operation": operation,
				"key":       key,
				"duration":  duration.String(),
				"error":     err.Error(),
			}).Warn("Redis operation failed - circuit breaker open")
		} else {
			logger.WithFields(map[string]interface{}{
				"operation": operation,
				"key":       key,
				"duration":  duration.String(),
				"error":     err.Error(),
			}).Error("Redis operation failed")
		}
		return err
	}

	// Log de éxito con detección de operaciones lentas
	logLevel := "debug"
	if config != nil && config.EnableSlowOperationLogging && duration > config.SlowOperationThreshold {
		logLevel = "warn"
	}

	logFields := map[string]interface{}{
		"operation":   operation,
		"key":         key,
		"duration":    duration.String(),
		"duration_ms": duration.Milliseconds(),
	}

	switch logLevel {
	case "warn":
		logger.WithFields(logFields).Warn("Slow Redis operation detected")
	default:
		if config != nil && config.EnableOperationLogging {
			logger.WithFields(logFields).Debug("Redis operation completed successfully")
		}
	}

	return nil
}

// executeServiceOperation ejecuta una operación Redis con logging (CacheService)
func (c *CacheService) executeServiceOperation(ctx context.Context, operation, key string, fn func() error) error {
	start := time.Now()

	// Log de inicio (si está habilitado)
	if c.config.EnableOperationLogging {
		c.logger.WithFields(map[string]interface{}{
			"operation": operation,
			"key":       key,
		}).Debug("Executing Redis operation")
	}

	err := fn()
	duration := time.Since(start)

	// Log del resultado
	if err != nil {
		if circuitbreaker.IsCircuitOpenError(err) {
			c.logger.WithFields(map[string]interface{}{
				"operation": operation,
				"key":       key,
				"duration":  duration.String(),
				"error":     err.Error(),
			}).Warn("Redis operation failed - circuit breaker open")
		} else {
			c.logger.WithFields(map[string]interface{}{
				"operation": operation,
				"key":       key,
				"duration":  duration.String(),
				"error":     err.Error(),
			}).Error("Redis operation failed")
		}
		return err
	}

	// Log de éxito con detección de operaciones lentas
	logLevel := "debug"
	if c.config.EnableSlowOperationLogging && duration > c.config.SlowOperationThreshold {
		logLevel = "warn"
	}

	logFields := map[string]interface{}{
		"operation":   operation,
		"key":         key,
		"duration":    duration.String(),
		"duration_ms": duration.Milliseconds(),
	}

	switch logLevel {
	case "warn":
		c.logger.WithFields(logFields).Warn("Slow Redis operation detected")
	default:
		if c.config.EnableOperationLogging {
			c.logger.WithFields(logFields).Debug("Redis operation completed successfully")
		}
	}

	return nil
}
