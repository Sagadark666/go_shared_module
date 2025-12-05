package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/circuitbreaker"
	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/logging"
	"time"

	"github.com/redis/go-redis/v9"
)

// ✅ ===== CACHE SERVICE (PARA DEPENDENCY INJECTION) =====

// ✅ CacheService SIN variables globales
type CacheService struct {
	Client         *redis.Client           // ✅ Cliente específico por instancia
	circuitBreaker *circuitbreaker.Breaker // ✅ CB específico por instancia
	logger         *logging.Logger         // ✅ Logger inyectado
	config         *CacheConfig            // ✅ Config específica
}

// ✅ Configuración completa con dependencias
type CacheConfig struct {
	// ✅ Configuración Redis específica
	RedisAddr     string `default:"localhost:6379"`
	RedisPassword string `optional:"true"`
	RedisDB       int    `default:"0"`
	PoolSize      int    `default:"10"`

	// ✅ Circuit Breaker específico
	CircuitBreakerMaxFailures  int           `default:"5"`
	CircuitBreakerTimeout      time.Duration `default:"30s"`
	CircuitBreakerResetTimeout time.Duration `default:"1m"`
	MaxRequests                uint32        `default:"10"`
	Interval                   time.Duration `default:"10s"`
	Timeout                    time.Duration `default:"5s"`

	// ✅ Logging específico
	Logger                     *logging.Logger `optional:"true"`
	ServiceName                string          `default:"unknown"`
	ComponentName              string          `default:"redis-cache"`
	EnableOperationLogging     bool            `default:"false"`
	EnableSlowOperationLogging bool            `default:"true"`
	SlowOperationThreshold     time.Duration   `default:"100ms"`
}

// ✅ Constructor REAL con DI
func NewCacheService(cfg *CacheConfig) *CacheService {
	if cfg == nil {
		cfg = &CacheConfig{
			RedisAddr:                  "localhost:6379",
			RedisDB:                    0,
			PoolSize:                   10,
			MaxRequests:                10,
			Interval:                   10 * time.Second,
			Timeout:                    5 * time.Second,
			ServiceName:                "unknown",
			ComponentName:              "redis-cache",
			EnableOperationLogging:     false,
			EnableSlowOperationLogging: true,
			SlowOperationThreshold:     100 * time.Millisecond,
		}
	}

	// ✅ Crear cliente Redis específico para esta instancia
	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
		PoolSize: cfg.PoolSize,
	})

	// ✅ Crear circuit breaker específico para esta instancia
	cbConfig := &circuitbreaker.Config{
		Name:            "redis",
		MaxFailures:     cfg.CircuitBreakerMaxFailures,
		Timeout:         cfg.CircuitBreakerTimeout,
		ResetTimeout:    cfg.CircuitBreakerResetTimeout,
		MaxTestRequests: 3,
	}
	cb := circuitbreaker.New(cbConfig)

	// ✅ Resolver logger
	serviceLogger := resolveServiceLogger(cfg)

	return &CacheService{
		Client:         redisClient,   // ✅ Cliente específico
		circuitBreaker: cb,            // ✅ CB específico
		logger:         serviceLogger, // ✅ Logger inyectado
		config:         cfg,           // ✅ Config específica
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
			return c.Client.Set(ctx, key, value, expiration).Err()
		}

		_, err := c.circuitBreaker.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
			return nil, c.Client.Set(ctx, key, value, expiration).Err()
		})
		return err
	})
}

func (c *CacheService) Get(ctx context.Context, key string) (string, error) {
	var result string
	err := c.executeServiceOperation(ctx, "GET", key, func() error {
		var operationError error
		if c.circuitBreaker == nil {
			result, operationError = c.Client.Get(ctx, key).Result()
			return operationError
		}

		res, operationError := c.circuitBreaker.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
			return c.Client.Get(ctx, key).Result()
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
			return c.Client.Del(ctx, keys...).Err()
		}

		_, err := c.circuitBreaker.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
			return nil, c.Client.Del(ctx, keys...).Err()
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
