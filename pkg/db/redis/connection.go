package redis

import (
	"context"
	"os"
	"shared-module/pkg/circuitbreaker"
	"shared-module/pkg/logging"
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
